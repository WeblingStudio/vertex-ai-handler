# Vertex AI Handler - Infrastructure

Terraform configuration for deploying the Vertex AI Handler to Google Cloud Platform with API Gateway and API Key authentication.

## Architecture

```
Client (with API Key)
    ↓
API Gateway (Public, HTTPS)
    ↓ (OIDC Auth)
Cloud Function (Private)
    ↓ (Service Account with aiplatform.user)
Vertex AI API
```

## What Gets Deployed

1. **Cloud Function (Gen 2)**: Runs the Go handler code
2. **API Gateway**: Public HTTPS endpoint with API key authentication
3. **Service Accounts**: Separate identities for function and gateway
4. **IAM Bindings**: Least-privilege permissions
5. **Storage Bucket**: Hosts function source code
6. **API Key**: For client authentication

## Prerequisites

1. Google Cloud Project with billing enabled
2. Terraform >= 1.0
3. `gcloud` CLI authenticated
4. Required APIs will be enabled automatically by Terraform

## Deployment Steps

### 1. Configure Variables

Copy the example terraform vars:
```bash
cd infra
cp terraform.tfvars.example terraform.tfvars
```

Edit `terraform.tfvars`:
```hcl
project_id      = "your-gcp-project-id"
region          = "us-central1"
vertex_location = "us-central1"
default_model   = "gemini-1.5-pro"
```

### 2. Initialize Terraform

```bash
terraform init
```

### 3. Review the Plan

```bash
terraform plan
```

This will show all resources that will be created.

### 4. Deploy

```bash
terraform apply
```

Type `yes` when prompted.

Deployment takes ~5-10 minutes for:
- Enabling APIs
- Creating service accounts
- Building and deploying the function
- Setting up API Gateway
- Generating API key

### 5. Get Outputs

```bash
terraform output
```

You'll see:
- `gateway_url` - Public API endpoint
- `api_key` - API key for authentication (sensitive)
- `health_check_url` - Health check endpoint
- `call_endpoint_url` - Main Vertex AI endpoint

To see the sensitive API key:
```bash
terraform output -raw api_key
```

## Testing the Deployment

### Health Check

```bash
GATEWAY_URL=$(terraform output -raw gateway_url)
API_KEY=$(terraform output -raw api_key)

curl -H "x-api-key: $API_KEY" \
  "$GATEWAY_URL/health"
```

Expected response:
```json
{"status":"healthy","service":"vertex-ai-handler"}
```

### Vertex AI Call

```bash
curl -X POST \
  -H "x-api-key: $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "prompt": "What is the capital of France?",
    "model": "mini",
    "temperature": 0.7
  }' \
  "$GATEWAY_URL/call"
```

## Infrastructure Components

### main.tf
- Provider configuration
- API enablement
- Service account creation
- IAM bindings
- Cloud Function deployment
- API Gateway configuration
- API key generation

### variables.tf
- `project_id` - GCP project ID (required)
- `region` - Cloud Function region (default: us-central1)
- `vertex_location` - Vertex AI API location (default: us-central1)
- `default_model` - Default model when not specified (default: gemini-1.5-pro)
- `gateway_region` - API Gateway region (default: us-central1)
- `invoker_members` - Direct function invokers (default: empty)

### outputs.tf
- `gateway_url` - Public API Gateway URL
- `api_key` - API key for authentication
- `function_url` - Direct function URL (requires auth)
- `service_account_email` - Function's service account
- `health_check_url` - Health endpoint
- `call_endpoint_url` - Main endpoint

### api_config.yaml
- OpenAPI specification for API Gateway
- Defines `/health` and `/call` endpoints
- Configures API key authentication
- Maps requests to Cloud Function

## Security Features

1. **API Key Authentication**: All requests require valid API key in `x-api-key` header
2. **Private Function**: Cloud Function is not publicly accessible
3. **OIDC Authentication**: API Gateway uses OIDC tokens to authenticate to function
4. **Least Privilege IAM**: Service accounts have minimal required permissions
5. **No Downloaded Keys**: All authentication uses workload identity

## Cost Optimization

- **Min Instances**: 0 (scales to zero when idle)
- **Max Instances**: 10 (prevents runaway costs)
- **Memory**: 512Mi (adequate for AI requests)
- **Timeout**: 300s (5 minutes for long AI responses)
- **Lifecycle**: Old source artifacts auto-delete after 30 days

## Updating the Function

After code changes:

```bash
terraform apply
```

Terraform detects code changes via MD5 hash and automatically:
1. Zips new code
2. Uploads to bucket with new name
3. Triggers function redeployment

## Cleanup

To delete all resources:

```bash
terraform destroy
```

Type `yes` when prompted.

**Warning**: This deletes everything including the API key. Save it if needed.

## Troubleshooting

### Function Build Fails

Check Cloud Build logs:
```bash
gcloud builds list --limit 5
gcloud builds log <BUILD_ID>
```

### Permission Errors

Ensure your gcloud user has these roles:
- `roles/owner` or
- `roles/editor` + `roles/iam.securityAdmin`

### API Gateway 404

Wait 2-3 minutes after deployment for API Gateway to fully propagate.

### Vertex AI Errors

Check function logs:
```bash
gcloud functions logs read vertex-ai-handler \
  --region us-central1 \
  --limit 50
```

Verify service account has `roles/aiplatform.user`:
```bash
gcloud projects get-iam-policy YOUR_PROJECT_ID \
  --flatten="bindings[].members" \
  --filter="bindings.role:roles/aiplatform.user"
```

## Region Considerations

- **API Gateway**: Limited regions (use us-central1, us-east1, europe-west1, asia-northeast1)
- **Cloud Functions**: Available in most regions
- **Vertex AI**: Use same region as function for lowest latency

For multi-region deployments, deploy separate stacks per region.

## Production Recommendations

1. **Enable Cloud Armor**: Add DDoS protection to API Gateway
2. **Set Up Monitoring**: Create alerts for errors, latency, costs
3. **API Key Rotation**: Rotate keys periodically
4. **IP Restrictions**: Add allowed IP ranges in API key restrictions
5. **VPC Connector**: Use VPC connector for private network access
6. **Secrets Manager**: Store sensitive config in Secret Manager instead of env vars
