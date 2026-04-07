package vertexai

import (
	"context"
	"fmt"

	"cloud.google.com/go/vertexai/genai"
	"github.com/vinm0/vertex-ai-handler/pkg/types"
)

// Client wraps the Vertex AI generative model client
type Client struct {
	client       *genai.Client
	projectID    string
	location     string
	defaultModel string
}

// NewClient creates a new Vertex AI client
func NewClient(ctx context.Context, projectID, location, defaultModel string) (*Client, error) {
	client, err := genai.NewClient(ctx, projectID, location)
	if err != nil {
		return nil, fmt.Errorf("failed to create vertex ai client: %w", err)
	}

	return &Client{
		client:       client,
		projectID:    projectID,
		location:     location,
		defaultModel: defaultModel,
	}, nil
}

// Close closes the Vertex AI client
func (c *Client) Close() error {
	return c.client.Close()
}

// GenerateContent sends a request to Vertex AI and returns the response
func (c *Client) GenerateContent(ctx context.Context, req types.Request) (*types.Response, error) {
	// Determine which model to use - use request model if provided, otherwise default
	modelName := req.Model
	if modelName == "" {
		modelName = c.defaultModel
	}

	// Get the model for this request
	model := c.client.GenerativeModel(modelName)

	// Configure model parameters
	if req.Temperature != 0 {
		model.SetTemperature(req.Temperature)
	}
	if req.TopP != 0 {
		model.SetTopP(req.TopP)
	}
	if req.TopK != 0 {
		model.SetTopK(req.TopK)
	}
	if req.MaxTokens != 0 {
		model.SetMaxOutputTokens(int32(req.MaxTokens))
	}

	// Set system instruction if provided
	if req.SystemInstruction != "" {
		model.SystemInstruction = &genai.Content{
			Parts: []genai.Part{genai.Text(req.SystemInstruction)},
		}
	}

	// Configure tools/function calling if provided
	if len(req.Tools) > 0 {
		tools, err := convertTools(req.Tools)
		if err != nil {
			return nil, fmt.Errorf("failed to convert tools: %w", err)
		}
		model.Tools = tools
	}

	// Configure safety settings if provided
	if len(req.SafetySettings) > 0 {
		safetySettings, err := convertSafetySettings(req.SafetySettings)
		if err != nil {
			return nil, fmt.Errorf("failed to convert safety settings: %w", err)
		}
		model.SafetySettings = safetySettings
	}

	// Build the conversation
	var parts []genai.Part
	var history []*genai.Content

	// Add conversation history if provided
	if len(req.History) > 0 {
		for _, msg := range req.History {
			role := msg.Role
			if role == "user" {
				role = "user"
			} else {
				role = "model"
			}
			history = append(history, &genai.Content{
				Parts: []genai.Part{genai.Text(msg.Content)},
				Role:  role,
			})
		}
	}

	// Add the current prompt
	parts = append(parts, genai.Text(req.Prompt))

	// Generate content
	var resp *genai.GenerateContentResponse
	var err error

	if len(history) > 0 {
		// Use chat session for multi-turn conversations
		session := model.StartChat()
		session.History = history
		resp, err = session.SendMessage(ctx, parts...)
	} else {
		// Single-turn request
		resp, err = model.GenerateContent(ctx, parts...)
	}

	if err != nil {
		return nil, fmt.Errorf("vertex ai request failed: %w", err)
	}

	// Convert response
	return convertResponse(resp, req.RequestID, req.Metadata), nil
}

// convertTools converts our tool types to Vertex AI tool types
func convertTools(reqTools []types.Tool) ([]*genai.Tool, error) {
	var tools []*genai.Tool

	for _, reqTool := range reqTools {
		var funcDecls []*genai.FunctionDeclaration

		for _, fd := range reqTool.FunctionDeclarations {
			funcDecl := &genai.FunctionDeclaration{
				Name:        fd.Name,
				Description: fd.Description,
				Parameters:  &genai.Schema{},
			}

			// Convert parameters (JSON Schema) if provided
			if fd.Parameters != nil {
				// The parameters should be in JSON Schema format
				// We'll pass them through as-is since genai.Schema is flexible
				funcDecl.Parameters = convertJSONSchemaToGenAISchema(fd.Parameters)
			}

			funcDecls = append(funcDecls, funcDecl)
		}

		tools = append(tools, &genai.Tool{
			FunctionDeclarations: funcDecls,
		})
	}

	return tools, nil
}

// convertJSONSchemaToGenAISchema converts a JSON schema map to genai.Schema
func convertJSONSchemaToGenAISchema(params map[string]interface{}) *genai.Schema {
	schema := &genai.Schema{}

	if schemaType, ok := params["type"].(string); ok {
		schema.Type = stringToGenAIType(schemaType)
	}

	if description, ok := params["description"].(string); ok {
		schema.Description = description
	}

	if properties, ok := params["properties"].(map[string]interface{}); ok {
		schema.Properties = make(map[string]*genai.Schema)
		for key, val := range properties {
			if propMap, ok := val.(map[string]interface{}); ok {
				schema.Properties[key] = convertJSONSchemaToGenAISchema(propMap)
			}
		}
	}

	if required, ok := params["required"].([]interface{}); ok {
		schema.Required = make([]string, len(required))
		for i, r := range required {
			if s, ok := r.(string); ok {
				schema.Required[i] = s
			}
		}
	}

	return schema
}

// stringToGenAIType converts a JSON Schema type string to genai.Type
func stringToGenAIType(typeStr string) genai.Type {
	switch typeStr {
	case "string":
		return genai.TypeString
	case "number":
		return genai.TypeNumber
	case "integer":
		return genai.TypeInteger
	case "boolean":
		return genai.TypeBoolean
	case "array":
		return genai.TypeArray
	case "object":
		return genai.TypeObject
	default:
		return genai.TypeUnspecified
	}
}

var harmCategoryMap = map[string]genai.HarmCategory{
	"HARM_CATEGORY_HATE_SPEECH":       genai.HarmCategoryHateSpeech,
	"HARM_CATEGORY_DANGEROUS_CONTENT": genai.HarmCategoryDangerousContent,
	"HARM_CATEGORY_HARASSMENT":        genai.HarmCategoryHarassment,
	"HARM_CATEGORY_SEXUALLY_EXPLICIT": genai.HarmCategorySexuallyExplicit,
}

var harmThresholdMap = map[string]genai.HarmBlockThreshold{
	"BLOCK_LOW_AND_ABOVE":    genai.HarmBlockLowAndAbove,
	"BLOCK_MEDIUM_AND_ABOVE": genai.HarmBlockMediumAndAbove,
	"BLOCK_ONLY_HIGH":        genai.HarmBlockOnlyHigh,
	"BLOCK_NONE":             genai.HarmBlockNone,
}

// convertSafetySettings converts our safety settings to Vertex AI safety settings
func convertSafetySettings(reqSettings []types.SafetySetting) ([]*genai.SafetySetting, error) {
	var settings []*genai.SafetySetting

	for _, s := range reqSettings {
		category, ok := harmCategoryMap[s.Category]
		if !ok {
			return nil, fmt.Errorf("unknown harm category: %q", s.Category)
		}
		threshold, ok := harmThresholdMap[s.Threshold]
		if !ok {
			return nil, fmt.Errorf("unknown harm block threshold: %q", s.Threshold)
		}
		settings = append(settings, &genai.SafetySetting{
			Category:  category,
			Threshold: threshold,
		})
	}

	return settings, nil
}

// convertResponse converts Vertex AI response to our response type
func convertResponse(resp *genai.GenerateContentResponse, requestID string, metadata map[string]string) *types.Response {
	response := &types.Response{
		RequestID: requestID,
		Metadata:  metadata,
	}

	if resp == nil {
		return response
	}

	// Extract candidates
	if len(resp.Candidates) > 0 {
		candidate := resp.Candidates[0]

		// Extract text content
		for _, part := range candidate.Content.Parts {
			if text, ok := part.(genai.Text); ok {
				response.Text += string(text)
			}

			// Extract function calls
			if fc, ok := part.(genai.FunctionCall); ok {
				response.FunctionCalls = append(response.FunctionCalls, types.FunctionCall{
					Name: fc.Name,
					Args: fc.Args,
				})
			}
		}

		// Extract finish reason
		if candidate.FinishReason != genai.FinishReasonUnspecified {
			response.FinishReason = string(candidate.FinishReason)
		}

		// Extract safety ratings
		for _, rating := range candidate.SafetyRatings {
			response.SafetyRatings = append(response.SafetyRatings, types.SafetyRating{
				Category:    string(rating.Category),
				Probability: string(rating.Probability),
				Blocked:     rating.Blocked,
			})
		}
	}

	// Extract usage metadata
	if resp.UsageMetadata != nil {
		response.Usage = types.UsageMetadata{
			PromptTokenCount:     int(resp.UsageMetadata.PromptTokenCount),
			CandidatesTokenCount: int(resp.UsageMetadata.CandidatesTokenCount),
			TotalTokenCount:      int(resp.UsageMetadata.TotalTokenCount),
		}
	}

	return response
}
