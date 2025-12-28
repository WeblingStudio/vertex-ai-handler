package types

import "cloud.google.com/go/vertexai/genai"

// Request represents a call to Vertex AI
type Request struct {
	// The prompt/message to send to the model
	Prompt string `json:"prompt"`

	// Model configuration
	Model       string  `json:"model,omitempty"`       // e.g., "gemini-1.5-pro", defaults to env var
	MaxTokens   int     `json:"maxTokens,omitempty"`   // Maximum tokens in response
	Temperature float32 `json:"temperature,omitempty"` // Temperature for randomness (0-1)
	TopP        float32 `json:"topP,omitempty"`        // Nucleus sampling parameter
	TopK        int32   `json:"topK,omitempty"`        // Top-K sampling parameter

	// System instruction for the model
	SystemInstruction string `json:"systemInstruction,omitempty"`

	// Function calling / Tools
	Tools []Tool `json:"tools,omitempty"` // Available tools for the model to call

	// Safety settings
	SafetySettings []SafetySetting `json:"safetySettings,omitempty"`

	// Conversation history for multi-turn conversations
	History []Message `json:"history,omitempty"`

	// Request metadata
	RequestID string            `json:"requestId,omitempty"` // Client-provided request ID
	Metadata  map[string]string `json:"metadata,omitempty"`  // Additional metadata
}

// Message represents a single message in a conversation
type Message struct {
	Role    string `json:"role"`    // "user" or "model"
	Content string `json:"content"` // The message content
}

// Tool represents a function/tool that the model can call
type Tool struct {
	FunctionDeclarations []FunctionDeclaration `json:"functionDeclarations"`
}

// FunctionDeclaration defines a function the model can call
type FunctionDeclaration struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters,omitempty"` // JSON Schema
}

// SafetySetting configures content safety filters
type SafetySetting struct {
	Category  genai.HarmCategory       `json:"category"`  // e.g., "HARM_CATEGORY_DANGEROUS_CONTENT"
	Threshold genai.HarmBlockThreshold `json:"threshold"` // e.g., "BLOCK_MEDIUM_AND_ABOVE"
}
