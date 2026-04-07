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
3. `gcloud` CLI authenticated and configured
   ```bash
   gcloud auth login
   gcloud config set project YOUR_PROJECT_ID
   ```
4. **Enable Cloud Resource Manager API** (required before Terraform can run):
   ```bash
   gcloud services enable cloudresourcemanager.googleapis.com
   ```

   Alternatively, visit: `https://console.developers.google.com/apis/api/cloudresourcemanager.googleapis.com/overview?project=YOUR_PROJECT_ID`

5. Other required APIs will be enabled automatically by Terraform

## Deployment Steps

### 1. Enable Required Bootstrap API

Before running Terraform, enable the Cloud Resource Manager API:

```bash
gcloud auth application-default login
gcloud services enable cloudresourcemanager.googleapis.com
```

This API is required for Terraform to manage project resources and enable other APIs.

### 2. Configure Variables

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

### 3. Initialize Terraform

```bash
terraform init
```

### 4. Review the Plan

```bash
terraform plan
```

This will show all resources that will be created.

### 5. Deploy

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

### 6. Get Outputs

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

## Deployment Best Practices (Lessons Learned)

Based on real-world deployment experience:

### 1. Always Enable Cloud Resource Manager API First
```bash
gcloud services enable cloudresourcemanager.googleapis.com
```
This is **required** before Terraform can manage any GCP resources. Failure to do this causes immediate errors.

### 2. API Gateway Deployment Sequence Matters
The managed service doesn't exist until the gateway is deployed:
```
✅ Correct Order:
1. Create API definition
2. Create API config
3. Deploy gateway
4. Wait 60s for propagation
5. Enable managed service
6. Create API key

❌ Wrong Order:
1. Create API definition
2. Try to enable managed service ← FAILS (doesn't exist yet)
```

### 3. Model Availability is Region-Specific
Not all Vertex AI models are available in all regions. Always verify:
```bash
gcloud ai models list --region=YOUR_REGION | grep gemini
```

Current mappings use **Gemini 2.5** models (latest as of Jan 2026):
- `gemini-2.5-flash-lite` (fastest)
- `gemini-2.5-flash` (balanced)
- `gemini-2.5-pro` (best quality)

### 4. Terraform State Management
When resources already exist, you have two options:

**Option A: Import (safer)**
```bash
terraform import google_service_account.vertex_handler \
  projects/PROJECT_ID/serviceAccounts/SA_EMAIL
```

**Option B: Delete and recreate (cleaner)**
```bash
gcloud iam service-accounts delete SA_EMAIL --quiet
terraform apply
```

### 5. Function Dependency Order
The API config needs the function URL, so ensure proper dependencies:
```hcl
resource "google_api_gateway_api_config" "vertex_cfg" {
  # ...
  depends_on = [google_cloudfunctions2_function.vertex_handler]
}
```

### 6. Time Delays for Propagation
GCP resources take time to propagate:
- API Gateway: 60-90 seconds
- Managed Services: 30-60 seconds
- IAM bindings: 15-30 seconds

The Terraform config includes automatic wait times.

## Troubleshooting

### Service Account Already Exists (Error 409)

**Error:**
```
Error creating service account: googleapi: Error 409: Service account vertex-handler-sa already exists
```

**Solution:**
Import the existing service account into Terraform state:
```bash
cd infra
terraform import google_service_account.vertex_handler \
  projects/YOUR_PROJECT_ID/serviceAccounts/vertex-handler-sa@YOUR_PROJECT_ID.iam.gserviceaccount.com
```

Replace `YOUR_PROJECT_ID` with your actual GCP project ID.

**Alternative:** Delete and recreate
```bash
# WARNING: This will delete the existing service account
gcloud iam service-accounts delete \
  vertex-handler-sa@YOUR_PROJECT_ID.iam.gserviceaccount.com
```

Then run `terraform apply` again.

### Cloud Function Already Exists (Error 409)

**Error:**
```
Error creating function: googleapi: Error 409: Resource 'projects/.../functions/vertex-ai-handler' already exists
```

**Solution:**
Import the existing function into Terraform state:
```bash
cd infra
terraform import google_cloudfunctions2_function.vertex_handler \
  projects/YOUR_PROJECT_ID/locations/us-central1/functions/vertex-ai-handler
```

**Alternative:** Delete and recreate
```bash
gcloud functions delete vertex-ai-handler --region=us-central1 --gen2 --quiet
```

Then run `terraform apply` again.

### Cloud Resource Manager API Error

**Error:**
```
Cloud Resource Manager API has not been used in project ... before or it is disabled
```

**Solution:**
Enable the API before running Terraform:
```bash
gcloud services enable cloudresourcemanager.googleapis.com
```

Or visit the console link provided in the error message.

**Why:** This API is required for Terraform to manage project resources and enable other APIs. It must be enabled manually before the first Terraform run.

### API Gateway Permission Error (Error 403)

**Error:**
```
googleapi: Error 403: Not found or permission denied for service(s): vertex-handler-api-*.apigateway.*.cloud.goog
```

**Cause:** The managed service created by API Gateway needs time to propagate through Google's systems.

**Solution:**
The Terraform configuration includes automatic wait times (90 seconds total). If you still see this error:

1. Wait 2-3 minutes and run again:
   ```bash
   terraform apply
   ```

2. If it persists, the managed service may not have been enabled properly:
   ```bash
   # Check if the managed service exists
   gcloud services list --enabled | grep apigateway

   # If needed, manually enable
   gcloud services enable SERVICE_NAME
   ```

   Replace `SERVICE_NAME` with the service from the error message.

**Prevention:** The updated configuration now includes longer wait times to prevent this issue.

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

### Vertex AI Model Not Found (Error NotFound)

**Error:**
```
rpc error: code = NotFound desc = Publisher Model 'projects/.../models/gemini-X.X-...' not found
```

**Cause:** Model not available in your region or model name is incorrect.

**Solution:**

1. Verify model availability in your region:
   ```bash
   gcloud ai models list --region=us-central1 | grep gemini
   ```

2. Update model mappings in `pkg/constants/config.go` to use available models

3. Current working models for `us-central1`:
   - ✅ `gemini-2.5-flash-lite`
   - ✅ `gemini-2.5-flash`
   - ✅ `gemini-2.5-pro`

4. Redeploy after updating:
   ```bash
   terraform apply
   ```

**Why it happened:** Older model variants like `gemini-1.5-flash-8b` and experimental models like `gemini-2.0-flash-exp` aren't available in all regions. Always use GA (Generally Available) models.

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
