package function

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"sync"

	"github.com/GoogleCloudPlatform/functions-framework-go/functions"

	"github.com/vinm0/vertex-ai-handler/pkg/constants"
	"github.com/vinm0/vertex-ai-handler/pkg/types"
	"github.com/vinm0/vertex-ai-handler/pkg/vertexai"
)

func init() {
	functions.HTTP("HandleVertexAI", HandleVertexAI)
}

// Global client to reuse across warm starts
var (
	vertexClient *vertexai.Client
	clientMu     sync.Mutex
)

// initVertexClient initializes the Vertex AI client
func initVertexClient(ctx context.Context) error {
	clientMu.Lock()
	defer clientMu.Unlock()

	if vertexClient != nil {
		return nil
	}

	// Load configuration from environment
	projectID := os.Getenv(constants.EnvProjectID)
	location := os.Getenv(constants.EnvLocation)
	defaultModel := os.Getenv(constants.EnvDefaultModel)

	if projectID == "" {
		return fmt.Errorf("missing required env var: %s", constants.EnvProjectID)
	}

	// Use defaults if not specified
	if location == "" {
		location = constants.DefaultLocation
	}
	if defaultModel == "" {
		defaultModel = constants.DefaultModel
	}

	// Create client
	client, err := vertexai.NewClient(ctx, projectID, location, defaultModel)
	if err != nil {
		return err
	}

	vertexClient = client
	return nil
}

func HandleVertexAI(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// --- 0. Routing / Path Validation ---
	if r.URL.Path == "/health" {
		w.Header().Set(constants.HTTPContentType, constants.HTTPAppJSON)
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"healthy","service":"vertex-ai-handler"}`)
		return
	}

	if r.URL.Path != "/call" && r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	// --- 1. Parse Request ---
	var req types.Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Warn("invalid json payload", "error", err)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	// --- 2. Validate Request ---
	if req.Prompt == "" {
		logger.Warn("missing required field: prompt")
		http.Error(w, "Bad Request: prompt is required", http.StatusBadRequest)
		return
	}

	// Safety check: limit prompt length
	if len(req.Prompt) > constants.MaxPromptLength {
		logger.Warn("prompt too long", "length", len(req.Prompt))
		http.Error(w, "Bad Request: prompt exceeds maximum length", http.StatusBadRequest)
		return
	}

	// --- 3. Initialize Vertex AI Client ---
	if err := initVertexClient(ctx); err != nil {
		logger.Error("failed to init vertex ai client", "error", err)
		http.Error(w, "Service Configuration Error", http.StatusInternalServerError)
		return
	}

	// --- 3.5. Resolve Model Name ---
	// Convert generic model keys (mini, light, default, deep) to actual model names
	originalModel := req.Model
	req.Model = constants.ResolveModelName(req.Model)

	// --- 4. Log Request ---
	logger.Info("processing vertex ai request",
		"requestId", req.RequestID,
		"modelKey", originalModel,
		"modelResolved", req.Model,
		"promptLength", len(req.Prompt),
		"hasTools", len(req.Tools) > 0,
		"hasHistory", len(req.History) > 0,
	)

	// --- 5. Call Vertex AI ---
	resp, err := vertexClient.GenerateContent(ctx, req)
	if err != nil {
		logger.Error("vertex ai request failed",
			"requestId", req.RequestID,
			"error", err,
		)
		http.Error(w, fmt.Sprintf("Vertex AI Error: %v", err), http.StatusBadGateway)
		return
	}

	// --- 6. Log Response ---
	logger.Info("vertex ai request completed",
		"requestId", req.RequestID,
		"responseLength", len(resp.Text),
		"functionCalls", len(resp.FunctionCalls),
		"finishReason", resp.FinishReason,
		"totalTokens", resp.Usage.TotalTokenCount,
	)

	// --- 7. Return Response ---
	w.Header().Set(constants.HTTPContentType, constants.HTTPAppJSON)
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		logger.Error("failed to encode response", "error", err)
	}
}
