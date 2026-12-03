package handler

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
)

type HealthHandler struct {
	db *sql.DB
}

func NewHealthHandler(db *sql.DB) *HealthHandler {
	return &HealthHandler{db: db}
}

// Liveness reports that the API HTTP process is running.
func (h *HealthHandler) Liveness(w http.ResponseWriter, r *http.Request) {
	response.JSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"service": "code-it-api",
	})
}

// Readiness verifies that SQL Server is reachable and responsive.
func (h *HealthHandler) Readiness(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := repository.PingDB(ctx, h.db); err != nil {
		log.Printf("Readiness check failed: %v", err)
		response.Error(w, http.StatusServiceUnavailable, "database_unavailable", "SQL Server connection is unavailable")
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{
		"status":   "ok",
		"database": "connected",
	})
}
