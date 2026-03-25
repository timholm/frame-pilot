package api

// AnalyzeRequest is the request body for POST /v1/analyze.
type AnalyzeRequest struct {
	// VideoURL is an optional URL to a video file. If provided, frames are extracted server-side.
	VideoURL string `json:"video_url,omitempty"`

	// Frames are pre-extracted frames as base64-encoded JPEG/PNG data.
	// Either VideoURL or Frames must be provided.
	Frames []InputFrame `json:"frames,omitempty"`

	// Query is the natural language question to answer about the video.
	Query string `json:"query"`

	// Provider overrides the default LLM provider for this request.
	Provider string `json:"provider,omitempty"` // openai | anthropic | gemini

	// Model overrides the default model for this request.
	Model string `json:"model,omitempty"`

	// MaxFrames caps the number of frames sent to the LLM across all iterations.
	MaxFrames int `json:"max_frames,omitempty"`

	// MaxIterations caps the SPAR loop iterations.
	MaxIterations int `json:"max_iterations,omitempty"`

	// BudgetUSD is the maximum allowed spend for this request.
	BudgetUSD float64 `json:"budget_usd,omitempty"`
}

// InputFrame represents a single video frame provided by the caller.
type InputFrame struct {
	// Index is the frame number (0-based).
	Index int `json:"index"`

	// TimestampSec is the position in the video in seconds.
	TimestampSec float64 `json:"timestamp_sec"`

	// Data is the base64-encoded JPEG or PNG image bytes.
	Data string `json:"data"`

	// MediaType is "image/jpeg" or "image/png" (defaults to image/jpeg).
	MediaType string `json:"media_type,omitempty"`

	// Caption is optional OCR/ASR/caption text associated with this frame.
	Caption string `json:"caption,omitempty"`
}

// AnalyzeResponse is the response from POST /v1/analyze.
type AnalyzeResponse struct {
	// RequestID uniquely identifies this analysis request.
	RequestID string `json:"request_id"`

	// Answer is the LLM's response to the query.
	Answer string `json:"answer"`

	// Confidence is the planner's estimate of answer quality (0–1).
	Confidence float64 `json:"confidence"`

	// FramesTotal is the number of frames provided by the caller.
	FramesTotal int `json:"frames_total"`

	// FramesUsed is the number of frames actually sent to the LLM.
	FramesUsed int `json:"frames_used"`

	// Iterations is the number of SPAR loop iterations performed.
	Iterations int `json:"iterations"`

	// SavingsPercent is the estimated cost savings vs. uniform sampling of all frames.
	SavingsPercent float64 `json:"savings_percent"`

	// Reasoning is the planner's trace explaining why each frame was selected.
	Reasoning []IterationTrace `json:"reasoning,omitempty"`

	// Usage summarizes token consumption.
	Usage UsageStats `json:"usage"`
}

// IterationTrace records what happened in one SPAR loop iteration.
type IterationTrace struct {
	Iteration      int     `json:"iteration"`
	FramesSelected []int   `json:"frames_selected"` // indices into the input frames array
	Summary        string  `json:"summary"`
	PlanRationale  string  `json:"plan_rationale"`
	Reflection     string  `json:"reflection"`
	Confident      bool    `json:"confident"`
	ConfidenceScore float64 `json:"confidence_score"`
}

// UsageStats tracks token/cost usage for a request.
type UsageStats struct {
	PromptTokens     int     `json:"prompt_tokens"`
	CompletionTokens int     `json:"completion_tokens"`
	TotalTokens      int     `json:"total_tokens"`
	EstimatedCostUSD float64 `json:"estimated_cost_usd"`
}

// ErrorResponse is the standard error body.
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    string `json:"code,omitempty"`
	Details string `json:"details,omitempty"`
}

// HealthResponse is returned by GET /health.
type HealthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}
