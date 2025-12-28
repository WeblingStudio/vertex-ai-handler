# Vertex AI Handler

A Google Cloud Function that provides a simple HTTP interface to Google's Vertex AI Gemini models.

## Architecture

This function follows a synchronous request-response pattern:

```
Client --> /call --> Function --> Vertex AI --> Response --> Client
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

Use these semantic keys in your requests - the function maps them to actual models:

| Key | Mapped Model | Use Case |
|-----|-------------|----------|
| `mini` | gemini-1.5-flash-8b | Fastest, lightest model for simple tasks |
| `flash`, `light` | gemini-1.5-flash | Fast model for most tasks |
| `default`, `pro` | gemini-1.5-pro | Balanced performance and capability |
| `deep`, `advanced` | gemini-1.5-pro / gemini-2.0-flash-exp | Complex reasoning tasks |
| `experimental`, `latest` | gemini-2.0-flash-exp | Latest experimental features |

### Direct Model Names

You can also specify exact model versions:
- `gemini-1.5-flash-8b`
- `gemini-1.5-flash`
- `gemini-1.5-pro`
- `gemini-2.0-flash-exp`

**Example:**
```json
{
  "prompt": "Explain quantum computing",
  "model": "mini"
}
```

The function will resolve `"mini"` to `"gemini-1.5-flash-8b"` automatically.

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

### Deploy to Cloud Functions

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

### IAM Permissions

The function's service account needs:
- `roles/aiplatform.user` - To call Vertex AI APIs

```bash
gcloud projects add-iam-policy-binding YOUR_PROJECT_ID \
  --member="serviceAccount:YOUR_FUNCTION_SA@YOUR_PROJECT_ID.iam.gserviceaccount.com" \
  --role="roles/aiplatform.user"
```

## Safety and Limits

- Maximum prompt length: 1,000,000 characters
- The function waits synchronously for Vertex AI responses
- Cloud Functions timeout: 60s (1st gen) or 3600s (2nd gen)
- Consider using Cloud Run for longer-running requests

## License

Apache 2.0
