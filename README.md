# Vertex AI Handler

A Google Cloud Function that provides a simple HTTP interface to Google's Vertex AI Gemini models with generic model mapping, API Gateway, and API key authentication.

## Quick Links

- **[Production Deployment Guide](infra/README.md)** - Full Terraform infrastructure setup
- **[Local Development](#local-development)** - Run locally for testing
- **[Model Selection](#model-selection)** - Generic model keys (mini, light, default, deep)
- **[API Reference](#request-format)** - Request/response formats

## Architecture

### Production Architecture (Recommended)

```
Client (API Key)
    ↓
API Gateway (Public HTTPS)
    ↓ (OIDC Auth)
Cloud Function (Private)
    ↓ (Service Account)
Vertex AI Gemini Models
```

See [infra/README.md](infra/README.md) for complete infrastructure details.

### Development Architecture

```
Client --> Cloud Function --> Vertex AI
```

### Endpoints

- `GET /health` - Health check endpoint
- `POST /call` - Main endpoint for Vertex AI requests
- `POST /` - Alias for /call

## Features

- Text generation using Gemini models
- **Generic model keys** - Use semantic names like "mini", "light", "default", "deep" instead of specific model versions
- Function calling / tool use
- Multi-turn conversations
- Configurable model parameters (temperature, topP, topK)
- Safety settings
- Request/response logging
- Client reuse across warm starts for better performance

## Model Selection

The function supports both generic model keys and specific model names:

### Generic Model Keys

Use these semantic keys in your requests - the function maps them to actual Gemini 2.5 models:

| Key | Mapped Model | Use Case |
|-----|-------------|----------|
| `mini`, `lite` | gemini-2.5-flash-lite | Fastest, most cost-effective for simple tasks |
| `flash`, `light`, `default` | gemini-2.5-flash | Balanced speed and quality (recommended) |
| `pro` | gemini-2.5-pro | Best quality, advanced reasoning |
| `deep`, `advanced`, `latest` | gemini-2.5-pro | Most advanced capabilities |

### Direct Model Names

You can also specify exact model versions (all Gemini 2.5 - latest as of Jan 2026):
- `gemini-2.5-flash-lite` - Fastest, lightest
- `gemini-2.5-flash` - Balanced (default)
- `gemini-2.5-pro` - Best quality

**Example:**
```json
{
  "prompt": "Explain quantum computing",
  "model": "mini"
}
```

The function will resolve `"mini"` to `"gemini-1.5-flash-8b"` automatically.

## Project Structure

```
vertex-ai-handler/
├── function.go              # Main HTTP handler with routing
├── go.mod                   # Go dependencies
├── cmd/
│   └── main.go             # Local development entry point
├── pkg/
│   ├── constants/
│   │   ├── config.go       # Model mappings, env vars, defaults
│   │   └── headers.go      # HTTP constants
│   ├── types/
│   │   ├── request.go      # Request type definitions
│   │   └── response.go     # Response type definitions
│   └── vertexai/
│       └── client.go       # Vertex AI client implementation
├── infra/                   # Terraform infrastructure
│   ├── main.tf             # Main Terraform configuration
│   ├── variables.tf        # Input variables
│   ├── outputs.tf          # Output values
│   ├── api_config.yaml     # API Gateway OpenAPI spec
│   └── README.md           # Infrastructure deployment guide
└── README.md               # This file
```

## Setup

### Environment Variables

Required:
- `GCP_PROJECT_ID` - Your GCP project ID

Optional:
- `GCP_LOCATION` - Vertex AI location (default: us-central1)
- `DEFAULT_MODEL` - Default model name (default: gemini-1.5-pro)

### Local Development

1. Copy example.env to .env:
   ```bash
   cp example.env .env
   ```

2. Update .env with your GCP project ID

3. Install dependencies:
   ```bash
   go mod tidy
   ```

4. Run locally:
   ```bash
   go run cmd/main.go
   ```

5. Test the endpoint:
   ```bash
   curl -X POST http://localhost:8080/call \
     -H "Content-Type: application/json" \
     -d '{
       "prompt": "What is the capital of France?",
       "model": "mini",
       "temperature": 0.7
     }'
   ```

## Request Format

```json
{
  "prompt": "Your prompt here",
  "model": "default",
  "temperature": 0.7,
  "maxTokens": 1024,
  "systemInstruction": "You are a helpful assistant",
  "tools": [
    {
      "functionDeclarations": [
        {
          "name": "get_weather",
          "description": "Get weather for a location",
          "parameters": {
            "type": "object",
            "properties": {
              "location": {
                "type": "string",
                "description": "City name"
              }
            },
            "required": ["location"]
          }
        }
      ]
    }
  ],
  "history": [
    {
      "role": "user",
      "content": "Hello"
    },
    {
      "role": "model",
      "content": "Hi there!"
    }
  ],
  "requestId": "optional-request-id",
  "metadata": {
    "key": "value"
  }
}
```

## Response Format

```json
{
  "text": "Paris is the capital of France.",
  "functionCalls": [],
  "finishReason": "STOP",
  "safetyRatings": [
    {
      "category": "HARM_CATEGORY_HATE_SPEECH",
      "probability": "NEGLIGIBLE",
      "blocked": false
    }
  ],
  "usage": {
    "promptTokenCount": 10,
    "candidatesTokenCount": 8,
    "totalTokenCount": 18
  },
  "requestId": "optional-request-id",
  "metadata": {
    "key": "value"
  }
}
```

## Deployment

### Production Deployment (Recommended)

For production use with API Gateway, API keys, and proper security:

**Prerequisites:**
```bash
# 1. Authenticate and set project
gcloud auth login
gcloud config set project YOUR_PROJECT_ID

# 2. Enable Cloud Resource Manager API (required for Terraform)
gcloud services enable cloudresourcemanager.googleapis.com
```

**Deploy:**
```bash
cd infra
cp terraform.tfvars.example terraform.tfvars
# Edit terraform.tfvars with your project_id

terraform init
terraform apply
```

This deploys:
- Cloud Function (private, authenticated)
- API Gateway (public HTTPS endpoint)
- API Key authentication
- Service accounts with least-privilege IAM
- Storage bucket for source code

**Complete guide:** See [infra/README.md](infra/README.md)

**Get credentials after deployment:**
```bash
GATEWAY_URL=$(terraform output -raw gateway_url)
API_KEY=$(terraform output -raw api_key)

# Test
curl -H "x-api-key: $API_KEY" "$GATEWAY_URL/health"
```

### Development Deployment (Simple)

For quick testing without API Gateway:

```bash
gcloud functions deploy vertex-ai-handler \
  --gen2 \
  --runtime=go123 \
  --region=us-central1 \
  --source=. \
  --entry-point=HandleVertexAI \
  --trigger-http \
  --allow-unauthenticated \
  --set-env-vars GCP_PROJECT_ID=your-project-id,GCP_LOCATION=us-central1,DEFAULT_MODEL=gemini-1.5-pro
```

**Note:** This creates a public, unauthenticated endpoint. Use only for development.

#### Manual IAM Setup

If not using Terraform, grant the function's service account:

```bash
gcloud projects add-iam-policy-binding YOUR_PROJECT_ID \
  --member="serviceAccount:YOUR_FUNCTION_SA@YOUR_PROJECT_ID.iam.gserviceaccount.com" \
  --role="roles/aiplatform.user"
```

## Safety and Limits

- **Maximum prompt length**: 1,000,000 characters
- **Synchronous responses**: Function waits for Vertex AI before responding
- **Timeout**: 300 seconds (5 minutes) for Cloud Functions Gen 2
- **Concurrency**: Thread-safe - handles simultaneous requests with different models
- **Scaling**: Auto-scales from 0 to 10 instances (configurable in Terraform)

### Concurrency Safety

The handler is thread-safe and supports concurrent requests:
- Each request gets its own model instance
- Different models can be requested simultaneously (e.g., "mini" and "deep")
- No shared state between requests
- Client connection is reused across warm starts for performance

## Model Availability

**Important:** Vertex AI models are region-specific. This project uses Gemini 2.5 models available in `us-central1`:

- ✅ `gemini-2.5-flash-lite` - Fastest, most cost-effective
- ✅ `gemini-2.5-flash` - Balanced performance (default)
- ✅ `gemini-2.5-pro` - Best quality, advanced reasoning

**Model Selection:** Always verify model availability in your region:
```bash
gcloud ai models list --region=us-central1
```

If deploying to a different region, update the model mappings in `pkg/constants/config.go`.

## Common Issues & Solutions

### Model Not Found Error
```
rpc error: code = NotFound desc = Publisher Model ... not found
```

**Solution:** Update model mappings to use region-available models. See [Model Availability](#model-availability).

### Terraform State Issues
If you encounter "already exists" errors:
```bash
# Import existing resource
terraform import RESOURCE_TYPE.RESOURCE_NAME RESOURCE_ID

# Or delete and recreate
terraform destroy
terraform apply
```

### API Gateway Propagation
API Gateway requires 60-90 seconds to fully propagate. If you get 404 errors immediately after deployment, wait 2 minutes and retry.

## Lessons Learned (Deployment Best Practices)

1. **Enable Cloud Resource Manager API first** - Required before Terraform can manage GCP resources
2. **Wait for API Gateway deployment** - Managed service doesn't exist until gateway is fully deployed
3. **Use region-specific models** - Verify Vertex AI model availability in your target region
4. **Import existing resources** - Don't delete and recreate production resources unnecessarily
5. **Monitor deployment order** - Function → API Config → Gateway → Managed Service → API Key
6. **Test with latest models** - Gemini 2.5 models offer better performance than 1.5

## License

Apache 2.0
