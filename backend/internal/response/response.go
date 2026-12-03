package response

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	mssql "github.com/microsoft/go-mssqldb"
)

// ErrorBody defines the standard API error envelope.
type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ErrorEnvelope struct {
	Error ErrorBody `json:"error"`
}

// AppError represents a structured domain or HTTP error with a status code.
type AppError struct {
	Status  int
	Code    string
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func NewAppError(status int, code, message string, err error) *AppError {
	return &AppError{Status: status, Code: code, Message: message, Err: err}
}

// JSON writes a JSON payload with the given HTTP status code.
func JSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("failed to encode JSON response: %v", err)
	}
}

// Error writes a consistent JSON error response.
func Error(w http.ResponseWriter, status int, code, message string) {
	JSON(w, status, ErrorEnvelope{
		Error: ErrorBody{
			Code:    code,
			Message: message,
		},
	})
}

// DecodeJSON parses a JSON request body into dst.
func DecodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

// FromError maps AppError, context errors, sql.ErrNoRows, and SQL Server
// driver errors into consistent HTTP responses without leaking internals.
func FromError(w http.ResponseWriter, action string, err error) {
	if err == nil {
		return
	}

	var appErr *AppError
	if errors.As(err, &appErr) {
		if appErr.Status >= 500 {
			log.Printf("Error (%s): %v", action, err)
		}
		Error(w, appErr.Status, appErr.Code, appErr.Message)
		return
	}

	if errors.Is(err, sql.ErrNoRows) {
		Error(w, http.StatusNotFound, "not_found", action+" not found")
		return
	}

	if errors.Is(err, context.DeadlineExceeded) {
		log.Printf("Timeout (%s): %v", action, err)
		Error(w, http.StatusGatewayTimeout, "timeout", "Request timed out")
		return
	}

	var sqlErr mssql.Error
	if errors.As(err, &sqlErr) {
		switch sqlErr.Number {
		case 2627, 2601: // Unique constraint / duplicate key
			Error(w, http.StatusConflict, "conflict", "Resource already exists")
			return
		case 547: // Foreign key or check constraint violation
			Error(w, http.StatusBadRequest, "constraint_violation", "Invalid reference or constraint check failed")
			return
		}
	}

	log.Printf("Error (%s): %v", action, err)
	Error(w, http.StatusInternalServerError, "internal_error", "Failed to "+action)
}
