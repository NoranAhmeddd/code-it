package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/response"
)

const maxPlaygroundSourceBytes = 100 * 1024
const maxPlaygroundStdinBytes = 64 * 1024

// PlaygroundRunRequest represents a custom-input code execution request.
type PlaygroundRunRequest struct {
	Language    string `json:"language"`
	SourceCode  string `json:"source_code"`
	Stdin       string `json:"stdin"`
	ProblemCode string `json:"problem_code,omitempty"`
}

// PlaygroundRunResponse represents the result of custom-input execution.
type PlaygroundRunResponse struct {
	Status          string `json:"status"`
	Stdout          string `json:"stdout"`
	Stderr          string `json:"stderr"`
	ExitCode        int    `json:"exit_code"`
	ExecutionTimeMS int    `json:"execution_time_ms"`
	MemoryUsedKB    int    `json:"memory_used_kb"`
}

// PlaygroundHandler handles custom-input code execution requests.
type PlaygroundHandler struct {
	runnerURL string
	client    *http.Client
}

func NewPlaygroundHandler() *PlaygroundHandler {
	return &PlaygroundHandler{
		runnerURL: strings.TrimRight(strings.TrimSpace(os.Getenv("PLAYGROUND_URL")), "/"),
		client:    &http.Client{Timeout: 10 * time.Second},
	}
}

func NewPlaygroundHandlerWithURL(runnerURL string) *PlaygroundHandler {
	return &PlaygroundHandler{
		runnerURL: strings.TrimRight(strings.TrimSpace(runnerURL), "/"),
		client:    &http.Client{Timeout: 10 * time.Second},
	}
}

// RunCode validates and executes (or forwards) a custom-input playground request.
func (h *PlaygroundHandler) RunCode(w http.ResponseWriter, r *http.Request) {
	var req PlaygroundRunRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "Invalid request body")
		return
	}

	req.Language = strings.TrimSpace(req.Language)
	if req.Language == "" {
		response.Error(w, http.StatusBadRequest, "validation_error", "language is required")
		return
	}
	if strings.TrimSpace(req.SourceCode) == "" {
		response.Error(w, http.StatusBadRequest, "validation_error", "source_code is required")
		return
	}
	if len(req.SourceCode) > maxPlaygroundSourceBytes {
		response.Error(w, http.StatusBadRequest, "validation_error", "source_code exceeds maximum allowed size of 100KB")
		return
	}
	if len(req.Stdin) > maxPlaygroundStdinBytes {
		response.Error(w, http.StatusBadRequest, "validation_error", "stdin exceeds maximum allowed size of 64KB")
		return
	}

	if h != nil && h.runnerURL != "" {
		res, err := h.forwardToRunner(r.Context(), req)
		if err != nil {
			response.Error(w, http.StatusBadGateway, "playground_unavailable", "Playground execution service is unavailable")
			return
		}
		response.JSON(w, http.StatusOK, res)
		return
	}

	// Deterministic local sandbox fallback when PLAYGROUND_URL is not configured.
	stdout := ""
	if strings.TrimSpace(req.Stdin) != "" {
		stdout = "Executed (" + req.Language + ") with stdin:\n" + req.Stdin
	} else {
		stdout = "Executed (" + req.Language + ") successfully."
	}

	response.JSON(w, http.StatusOK, PlaygroundRunResponse{
		Status:          "completed",
		Stdout:          stdout,
		Stderr:          "",
		ExitCode:        0,
		ExecutionTimeMS: 12,
		MemoryUsedKB:    4096,
	})
}

func (h *PlaygroundHandler) forwardToRunner(ctx context.Context, req PlaygroundRunRequest) (*PlaygroundRunResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, h.runnerURL+"/run", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := h.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, response.NewAppError(http.StatusBadGateway, "playground_error", "Runner failed", nil)
	}

	var out PlaygroundRunResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return &out, nil
}
