output "service_account_email" {
  description = "The service account email used by the Vertex AI Handler function"
  value       = google_service_account.vertex_handler.email
}

output "function_url" {
  description = "The direct URL of the Cloud Function (requires authentication)"
  value       = try(google_cloudfunctions2_function.vertex_handler.service_config[0].uri, "")
}

output "gateway_url" {
  description = "The public API Gateway URL (use this for API key-authenticated requests)"
  value       = "https://${google_api_gateway_gateway.gw.default_hostname}"
}

output "api_key" {
  description = "The API key for accessing the Vertex AI Handler via API Gateway"
  value       = google_apikeys_key.vertex_key.key_string
  sensitive   = true # Terraform will hide this in logs unless you ask explicitly
}

output "health_check_url" {
  description = "Health check endpoint URL"
  value       = "https://${google_api_gateway_gateway.gw.default_hostname}/health"
}

output "call_endpoint_url" {
  description = "Main Vertex AI call endpoint URL"
  value       = "https://${google_api_gateway_gateway.gw.default_hostname}/call"
}