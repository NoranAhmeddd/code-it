package response

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	mssql "github.com/microsoft/go-mssqldb"
)

func TestFromErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"not found", sql.ErrNoRows, http.StatusNotFound, "not_found"},
		{"timeout", context.DeadlineExceeded, http.StatusGatewayTimeout, "timeout"},
		{"unique violation", mssql.Error{Number: 2627}, http.StatusConflict, "conflict"},
		{"fk/check violation", mssql.Error{Number: 547}, http.StatusBadRequest, "constraint_violation"},
		{"app error", NewAppError(http.StatusBadRequest, "bad_input", "invalid id", nil), http.StatusBadRequest, "bad_input"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			FromError(rec, "load resource", tc.err)
			if rec.Code != tc.wantStatus {
				t.Fatalf("got status %d, want %d", rec.Code, tc.wantStatus)
			}
			var body ErrorEnvelope
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid json: %v", err)
			}
			if body.Error.Code != tc.wantCode {
				t.Fatalf("got code %q, want %q", body.Error.Code, tc.wantCode)
			}
		})
	}
}
