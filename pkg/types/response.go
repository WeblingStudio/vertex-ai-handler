package types

// Response represents the response from Vertex AI
type Response struct {
	// The generated text response
	Text string `json:"text,omitempty"`

	// Function calls requested by the model
	FunctionCalls []FunctionCall `json:"functionCalls,omitempty"`

	// Finish reason
	FinishReason string `json:"finishReason,omitempty"` // e.g., "STOP", "MAX_TOKENS", "SAFETY"

	// Safety ratings
	SafetyRatings []SafetyRating `json:"safetyRatings,omitempty"`

	// Usage metadata
	Usage UsageMetadata `json:"usage,omitempty"`

	// Request metadata echoed back
	RequestID string            `json:"requestId,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`

	// Error information if request failed
	Error string `json:"error,omitempty"`
}

// FunctionCall represents a function call requested by the model
type FunctionCall struct {
	Name string                 `json:"name"`
	Args map[string]interface{} `json:"args"`
}

// SafetyRating represents a safety assessment
type SafetyRating struct {
	Category    string `json:"category"`
	Probability string `json:"probability"` // e.g., "NEGLIGIBLE", "LOW", "MEDIUM", "HIGH"
	Blocked     bool   `json:"blocked"`
}

// UsageMetadata contains token usage information
type UsageMetadata struct {
	PromptTokenCount     int `json:"promptTokenCount"`
	CandidatesTokenCount int `json:"candidatesTokenCount"`
	TotalTokenCount      int `json:"totalTokenCount"`
}
