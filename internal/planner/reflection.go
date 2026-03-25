package planner

import (
	"encoding/json"
	"strings"
)

// ReflectionResult is the structured output the LLM is asked to produce
// at each SPAR loop iteration.
type ReflectionResult struct {
	// Sufficient indicates whether the LLM can answer the query confidently.
	Sufficient bool `json:"sufficient"`

	// Answer is the LLM's best current answer. Always populated, even if not sufficient.
	Answer string `json:"answer"`

	// Confidence is the LLM's self-reported confidence in [0,1].
	Confidence float64 `json:"confidence"`

	// Summary describes what the LLM observed across the provided frames.
	Summary string `json:"summary"`

	// PlanRationale explains which additional frames the LLM wants and why.
	PlanRationale string `json:"plan_rationale"`

	// FocusTimeRanges are intervals [start_sec, end_sec] where the LLM
	// wants additional frames sampled.
	FocusTimeRanges [][2]float64 `json:"focus_time_ranges,omitempty"`

	// FocusFrameIndices are specific frame indices the LLM wants re-examined.
	FocusFrameIndices []int `json:"focus_frame_indices,omitempty"`
}

// ParseReflection extracts a ReflectionResult from raw LLM text output.
// The LLM is prompted to return JSON, but we apply liberal parsing to handle
// markdown code fences and minor formatting variations.
func ParseReflection(raw string) (*ReflectionResult, error) {
	raw = strings.TrimSpace(raw)

	// Strip markdown fences if present.
	if idx := strings.Index(raw, "```json"); idx != -1 {
		raw = raw[idx+7:]
		if end := strings.Index(raw, "```"); end != -1 {
			raw = raw[:end]
		}
	} else if idx := strings.Index(raw, "```"); idx != -1 {
		raw = raw[idx+3:]
		if end := strings.Index(raw, "```"); end != -1 {
			raw = raw[:end]
		}
	}

	// Find outermost JSON object.
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start == -1 || end == -1 || end <= start {
		// Fallback: treat entire text as the answer, mark insufficient.
		return &ReflectionResult{
			Sufficient: false,
			Answer:     raw,
			Confidence: 0.3,
			Summary:    raw,
		}, nil
	}
	raw = raw[start : end+1]

	var result ReflectionResult
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		// Fallback.
		return &ReflectionResult{
			Sufficient: false,
			Answer:     raw,
			Confidence: 0.3,
			Summary:    raw,
		}, nil
	}
	return &result, nil
}

// BuildReflectionPrompt constructs the system prompt that instructs the LLM
// to respond with a structured ReflectionResult.
func BuildReflectionPrompt() string {
	return `You are a video analysis assistant operating inside an adaptive frame selection loop.

You will receive a question about a video and a set of sampled frames.

Your task:
1. Analyze the provided frames carefully.
2. Attempt to answer the question.
3. Assess your confidence in the answer (0.0 = no idea, 1.0 = completely certain).
4. If you need more frames to be confident, specify EXACTLY which time ranges to sample next.

Respond ONLY with valid JSON matching this schema (no other text):
{
  "sufficient": <bool>,
  "answer": "<your best answer to the question>",
  "confidence": <float 0-1>,
  "summary": "<brief description of what you observed in these frames>",
  "plan_rationale": "<why you need more frames, or empty string if sufficient>",
  "focus_time_ranges": [[start_sec, end_sec], ...],
  "focus_frame_indices": [<frame_index>, ...]
}

Be specific about time ranges. If the video is 60 seconds and you want to see
what happens around the 30-second mark, request [[25, 35]].`
}

// BuildUserPrompt constructs the per-iteration user message showing the frames.
func BuildUserPrompt(query, summary string, iteration int, frameDescs []string) string {
	var sb strings.Builder

	if iteration == 0 {
		sb.WriteString("Question: ")
		sb.WriteString(query)
		sb.WriteString("\n\n")
		sb.WriteString("I have sampled the following frames from the video (shown below).\n")
	} else {
		sb.WriteString("Question: ")
		sb.WriteString(query)
		sb.WriteString("\n\n")
		sb.WriteString("Previous summary: ")
		sb.WriteString(summary)
		sb.WriteString("\n\n")
		sb.WriteString("Additional frames (iteration ")
		sb.WriteString(string(rune('0' + iteration)))
		sb.WriteString("):\n")
	}

	for i, desc := range frameDescs {
		sb.WriteString("Frame ")
		sb.WriteString(string(rune('0' + i)))
		if desc != "" {
			sb.WriteString(": ")
			sb.WriteString(desc)
		}
		sb.WriteString("\n")
	}

	sb.WriteString("\nBased on the frames above, answer the question and complete the JSON response.")
	return sb.String()
}
