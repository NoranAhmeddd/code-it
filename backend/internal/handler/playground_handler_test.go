package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPlaygroundHandlerRunCode(t *testing.T) {
	t.Run("executes valid custom input request", func(t *testing.T) {
		h := NewPlaygroundHandler()
		req := httptest.NewRequest(
			http.MethodPost,
			"/api/playground/run",
			bytes.NewBufferString(`{"language":"Python","source_code":"print(input())","stdin":"42"}`),
		)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.RunCode(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("got status %d, want 200; body=%s", rec.Code, rec.Body.String())
		}
		var body PlaygroundRunResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if body.Status != "completed" || body.ExitCode != 0 {
			t.Fatalf("unexpected playground response: %+v", body)
		}
	})

	t.Run("rejects invalid playground request", func(t *testing.T) {
		h := NewPlaygroundHandler()
		req := httptest.NewRequest(
			http.MethodPost,
			"/api/playground/run",
			bytes.NewBufferString(`{"language":"","source_code":""}`),
		)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.RunCode(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("got status %d, want 400; body=%s", rec.Code, rec.Body.String())
		}
	})
}
