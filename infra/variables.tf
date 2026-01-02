variable "project_id" {
  description = "The Google Cloud Project ID"
  type        = string
}

variable "region" {
  description = "GCP Region for Cloud Function deployment"
  type        = string
  default     = "us-central1"
}

variable "gateway_region" {
  description = "Region for API Gateway (must support API Gateway service)"
  type        = string
  default     = "us-central1"
}

variable "vertex_location" {
  description = "Vertex AI location for API calls"
  type        = string
  default     = "us-central1"
}

variable "default_model" {
  description = "Default Vertex AI model to use when not specified in request"
  type        = string
  default     = "gemini-1.5-pro"
}

variable "invoker_members" {
  description = "List of IAM members allowed to invoke the function directly (e.g., 'serviceAccount:...', 'group:...'). Note: API Gateway access is controlled separately via API keys."
  type        = list(string)
  default     = [] // empty by default for security - all access goes through API Gateway

  validation {
    condition     = alltrue([for m in var.invoker_members : can(regex("^(user|serviceAccount|group|domain):", m))])
    error_message = "Each member must start with a valid IAM prefix (e.g., 'user:', 'serviceAccount:', 'group:')."
  }
}
