package constants

// Environment Variable Keys
const (
	EnvProjectID   = "GCP_PROJECT_ID"
	EnvLocation    = "GCP_LOCATION"         // e.g., "us-central1"
	EnvDefaultModel = "DEFAULT_MODEL"       // e.g., "gemini-1.5-pro"
)

// Default Values
const (
	DefaultLocation = "us-central1"
	DefaultModel    = "gemini-1.5-pro"
)

// API Limits
const (
	MaxPromptLength = 1000000 // ~1M characters for safety
)

// Model Key Mappings - allows clients to use generic model names
var ModelMapping = map[string]string{
	// Fast, lightweight models for simple tasks
	"mini":  "gemini-1.5-flash-8b",
	"flash": "gemini-1.5-flash",
	"light": "gemini-1.5-flash",

	// Default balanced model
	"default": "gemini-1.5-pro",
	"pro":     "gemini-1.5-pro",

	// Advanced models for complex reasoning
	"deep":     "gemini-1.5-pro",
	"advanced": "gemini-2.0-flash-exp",

	// Experimental/latest models
	"experimental": "gemini-2.0-flash-exp",
	"latest":       "gemini-2.0-flash-exp",
}

// ResolveModelName converts a generic model key to actual model name
// If the input is already a specific model name (contains "gemini-"), return as-is
// Otherwise, lookup in ModelMapping, fallback to DefaultModel if not found
func ResolveModelName(modelKey string) string {
	if modelKey == "" {
		return DefaultModel
	}

	// If it looks like a specific model name, use it directly
	if len(modelKey) > 7 && modelKey[:7] == "gemini-" {
		return modelKey
	}

	// Try to resolve from mapping
	if resolved, ok := ModelMapping[modelKey]; ok {
		return resolved
	}

	// If not found in mapping and not a direct model name, use default
	return DefaultModel
}
