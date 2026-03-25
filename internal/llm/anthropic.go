package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const anthropicBaseURL = "https://api.anthropic.com/v1"
const anthropicVersion = "2023-06-01"

// AnthropicProvider implements Provider using the Anthropic Messages API.
type AnthropicProvider struct {
	APIKey       string
	DefaultModel string
	BaseURL      string
	HTTPClient   *http.Client
}

func (p *AnthropicProvider) Name() string { return "anthropic" }

func (p *AnthropicProvider) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	model := req.Model
	if model == "" {
		model = p.DefaultModel
	}
	if model == "" {
		model = "claude-sonnet-4-6"
	}

	messages := buildAnthropicMessages(req.Messages)
	payload := map[string]any{
		"model":      model,
		"messages":   messages,
		"max_tokens": req.MaxTokens,
	}
	if req.SystemPrompt != "" {
		payload["system"] = req.SystemPrompt
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	baseURL := p.BaseURL
	if baseURL == "" {
		baseURL = anthropicBaseURL
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/messages", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", p.APIKey)
	httpReq.Header.Set("anthropic-version", anthropicVersion)

	client := p.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}

	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("anthropic request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("anthropic error %d: %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("anthropic parse: %w", err)
	}

	text := ""
	for _, c := range result.Content {
		if c.Type == "text" {
			text += c.Text
		}
	}

	return &ChatResponse{
		Content:          text,
		PromptTokens:     result.Usage.InputTokens,
		CompletionTokens: result.Usage.OutputTokens,
	}, nil
}

func buildAnthropicMessages(msgs []Message) []map[string]any {
	out := make([]map[string]any, 0, len(msgs))
	for _, m := range msgs {
		if m.Role == "system" {
			continue // system handled separately
		}
		if len(m.Content) == 1 && m.Content[0].Type == "text" {
			out = append(out, map[string]any{
				"role":    m.Role,
				"content": m.Content[0].Text,
			})
			continue
		}
		parts := make([]map[string]any, 0, len(m.Content))
		for _, p := range m.Content {
			switch p.Type {
			case "text":
				parts = append(parts, map[string]any{
					"type": "text",
					"text": p.Text,
				})
			case "image":
				mt := p.MediaType
				if mt == "" {
					mt = "image/jpeg"
				}
				parts = append(parts, map[string]any{
					"type": "image",
					"source": map[string]any{
						"type":       "base64",
						"media_type": mt,
						"data":       p.ImageData,
					},
				})
			}
		}
		out = append(out, map[string]any{
			"role":    m.Role,
			"content": parts,
		})
	}
	return out
}
