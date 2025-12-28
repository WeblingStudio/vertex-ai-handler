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
