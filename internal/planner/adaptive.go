package planner

import (
	"context"
	"fmt"
	"sort"

	"github.com/timholm/frame-pilot/internal/api"
	"github.com/timholm/frame-pilot/internal/llm"
)

// PlannerConfig controls the adaptive planning loop.
type PlannerConfig struct {
	MaxFramesPerIteration int
	MaxIterations         int
	ConfidenceThreshold   float64
	ScorerCfg             ScorerConfig
}

// DefaultPlannerConfig returns sensible defaults.
func DefaultPlannerConfig() PlannerConfig {
	return PlannerConfig{
		MaxFramesPerIteration: 6,
		MaxIterations:         3,
		ConfidenceThreshold:   0.85,
		ScorerCfg:             DefaultScorerConfig(),
	}
}

// AdaptivePlanner implements the EVA-inspired SPAR
// (Summary → Plan → Action → Reflection) adaptive frame selection loop.
//
// Algorithm overview:
//  1. Score all input frames using motion, novelty, and query-keyword signals.
//  2. Select the top-K frames as the initial batch.
//  3. Send the batch to the LLM with the query; parse a ReflectionResult.
//  4. If confident, return the answer. Otherwise update the selection using
//     the LLM's focus time ranges / frame indices and repeat.
type AdaptivePlanner struct {
	provider llm.Provider
	scorer   *Scorer
	cfg      PlannerConfig
}

// NewAdaptivePlanner creates a planner with the given provider and config.
func NewAdaptivePlanner(provider llm.Provider, cfg PlannerConfig) *AdaptivePlanner {
	return &AdaptivePlanner{
		provider: provider,
		scorer:   NewScorer(cfg.ScorerCfg),
		cfg:      cfg,
	}
}

// PlanResult is the output of AdaptivePlanner.Plan.
type PlanResult struct {
	Answer         string
	Confidence     float64
	Iterations     int
	FramesUsed     []int    // indices into original frame slice
	Traces         []api.IterationTrace
	PromptTokens   int
	CompletionTokens int
}

// Plan runs the SPAR loop and returns the best answer for the query.
func (p *AdaptivePlanner) Plan(ctx context.Context, frames []Frame, query string) (*PlanResult, error) {
	if len(frames) == 0 {
		return nil, fmt.Errorf("no frames provided")
	}
	if query == "" {
		return nil, fmt.Errorf("query is required")
	}

	result := &PlanResult{}
	selectedSet := map[int]bool{}

	// Score all frames.
	sortedIndices := p.scorer.Score(frames, query)

	currentSummary := ""
	var latestReflection *ReflectionResult

	for iter := 0; iter < p.cfg.MaxIterations; iter++ {
		// Determine which frames to send this iteration.
		var batch []int
		if iter == 0 {
			// First iteration: top-K by composite score.
			batch = TopK(sortedIndices, p.cfg.MaxFramesPerIteration)
		} else if latestReflection != nil {
			// Subsequent iterations: honor LLM's focus request.
			batch = p.selectFocusFrames(frames, latestReflection, selectedSet, sortedIndices)
		}

		if len(batch) == 0 {
			break
		}

		// Mark as used.
		for _, idx := range batch {
			selectedSet[idx] = true
		}

		// Build the LLM request.
		chatReq, frameDescs := p.buildChatRequest(frames, batch, query, currentSummary, iter)

		resp, err := p.provider.Chat(ctx, chatReq)
		if err != nil {
			return nil, fmt.Errorf("llm call iteration %d: %w", iter, err)
		}

		result.PromptTokens += resp.PromptTokens
		result.CompletionTokens += resp.CompletionTokens

		// Parse reflection.
		reflection, err := ParseReflection(resp.Content)
		if err != nil {
			reflection = &ReflectionResult{
				Sufficient: false,
				Answer:     resp.Content,
				Confidence: 0.3,
				Summary:    resp.Content,
			}
		}
		latestReflection = reflection

		trace := api.IterationTrace{
			Iteration:       iter,
			FramesSelected:  batch,
			Summary:         reflection.Summary,
			PlanRationale:   reflection.PlanRationale,
			Reflection:      fmt.Sprintf("confidence=%.2f sufficient=%v", reflection.Confidence, reflection.Sufficient),
			Confident:       reflection.Sufficient,
			ConfidenceScore: reflection.Confidence,
		}
		_ = frameDescs
		result.Traces = append(result.Traces, trace)
		result.Iterations = iter + 1
		result.Answer = reflection.Answer
		result.Confidence = reflection.Confidence

		currentSummary = reflection.Summary

		// Termination: LLM is confident enough.
		if reflection.Sufficient && reflection.Confidence >= p.cfg.ConfidenceThreshold {
			break
		}
	}

	// Collect all used frame indices in order.
	result.FramesUsed = make([]int, 0, len(selectedSet))
	for idx := range selectedSet {
		result.FramesUsed = append(result.FramesUsed, idx)
	}
	sort.Ints(result.FramesUsed)

	return result, nil
}

// selectFocusFrames chooses frames for subsequent iterations based on the
// LLM's reflection output (time ranges and/or explicit indices).
func (p *AdaptivePlanner) selectFocusFrames(
	frames []Frame,
	reflection *ReflectionResult,
	used map[int]bool,
	sortedIndices []int,
) []int {
	k := p.cfg.MaxFramesPerIteration
	candidates := map[int]bool{}

	// Add explicitly requested indices.
	for _, idx := range reflection.FocusFrameIndices {
		if idx >= 0 && idx < len(frames) && !used[idx] {
			candidates[idx] = true
		}
	}

	// Add frames from requested time ranges.
	for _, tr := range reflection.FocusTimeRanges {
		lo, hi := tr[0], tr[1]
		for i, f := range frames {
			if !used[i] && f.TimestampSec >= lo && f.TimestampSec <= hi {
				candidates[i] = true
			}
		}
	}

	// If not enough candidates, fill from sorted indices not yet used.
	if len(candidates) < k {
		for _, idx := range sortedIndices {
			if !used[idx] && !candidates[idx] {
				candidates[idx] = true
				if len(candidates) >= k {
					break
				}
			}
		}
	}

	// Convert to sorted slice.
	result := make([]int, 0, k)
	for idx := range candidates {
		result = append(result, idx)
	}
	sort.Ints(result)
	if len(result) > k {
		result = result[:k]
	}
	return result
}

// buildChatRequest constructs the LLM chat request for one iteration.
func (p *AdaptivePlanner) buildChatRequest(
	frames []Frame,
	batch []int,
	query, summary string,
	iter int,
) (llm.ChatRequest, []string) {
	// Build content parts: text + images.
	frameDescs := make([]string, len(batch))
	imageParts := make([]llm.ContentPart, 0, len(batch))

	for i, idx := range batch {
		f := frames[idx]
		frameDescs[i] = fmt.Sprintf("frame #%d @ %.1fs", idx, f.TimestampSec)
		if f.Caption != "" {
			frameDescs[i] += fmt.Sprintf(" (%s)", f.Caption)
		}
		if len(f.Data) > 0 {
			mt := f.MediaType
			if mt == "" {
				mt = "image/jpeg"
			}
			imageParts = append(imageParts, llm.ContentPart{
				Type:      "image",
				ImageData: string(f.Data),
				MediaType: mt,
			})
		}
	}

	userText := BuildUserPrompt(query, summary, iter, frameDescs)
	userMsg := llm.ImageMessage("user", userText, imageParts)

	return llm.ChatRequest{
		SystemPrompt: BuildReflectionPrompt(),
		Messages:     []llm.Message{userMsg},
		MaxTokens:    2048,
		Temperature:  0.1,
	}, frameDescs
}
