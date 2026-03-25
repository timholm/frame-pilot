package llm

import (
	"context"
	"fmt"
)

// Message represents a single turn in a chat conversation.
type Message struct {
	Role    string        `json:"role"` // "user" | "assistant" | "system"
	Content []ContentPart `json:"content"`
}

// ContentPart is either text or an image.
type ContentPart struct {
	Type      string `json:"type"` // "text" | "image"
	Text      string `json:"text,omitempty"`
	ImageData string `json:"image_data,omitempty"` // base64-encoded
	MediaType string `json:"media_type,omitempty"` // image/jpeg | image/png
}

// ChatRequest is the input to Provider.Chat.
type ChatRequest struct {
	Messages    []Message
	Model       string
	MaxTokens   int
	Temperature float64
	SystemPrompt string
}

// ChatResponse is the output from Provider.Chat.
type ChatResponse struct {
	Content          string
	PromptTokens     int
	CompletionTokens int
}

// Provider is the interface implemented by each LLM backend.
type Provider interface {
	Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error)
	Name() string
}

// NewProvider constructs a Provider by name, using the given API key.
func NewProvider(name, model, apiKey string) (Provider, error) {
	switch name {
	case "openai", "":
		return &OpenAIProvider{APIKey: apiKey, DefaultModel: model}, nil
	case "anthropic":
		return &AnthropicProvider{APIKey: apiKey, DefaultModel: model}, nil
	case "gemini":
		return &GeminiProvider{APIKey: apiKey, DefaultModel: model}, nil
	default:
		return nil, fmt.Errorf("unknown provider: %q", name)
	}
}

// TextMessage is a convenience constructor for a text-only message.
func TextMessage(role, text string) Message {
	return Message{
		Role:    role,
		Content: []ContentPart{{Type: "text", Text: text}},
	}
}

// ImageMessage constructs a message containing both text and images.
func ImageMessage(role, text string, images []ContentPart) Message {
	parts := make([]ContentPart, 0, 1+len(images))
	parts = append(parts, ContentPart{Type: "text", Text: text})
	parts = append(parts, images...)
	return Message{Role: role, Content: parts}
}
