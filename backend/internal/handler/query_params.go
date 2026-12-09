package handler

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
)

func firstNonEmptyQuery(q url.Values, keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(q.Get(k)); v != "" {
			return v
		}
	}
	return ""
}

func parsePositiveIntParam(q url.Values, keys []string, defaultVal int) (int, error) {
	raw := firstNonEmptyQuery(q, keys...)
	if raw == "" {
		return defaultVal, nil
	}
	val, err := strconv.Atoi(raw)
	if err != nil || val < 1 {
		return 0, fmt.Errorf("parameter %q must be a positive integer", keys[0])
	}
	return val, nil
}

func parseOptionalIntParam(q url.Values, key string) (*int, error) {
	raw := strings.TrimSpace(q.Get(key))
	if raw == "" {
		return nil, nil
	}
	val, err := strconv.Atoi(raw)
	if err != nil || val < 0 {
		return nil, fmt.Errorf("parameter %q must be a non-negative integer", key)
	}
	return &val, nil
}

func parseOptionalBoolParam(q url.Values, key string) (bool, error) {
	raw := strings.TrimSpace(q.Get(key))
	if raw == "" {
		return false, nil
	}
	val, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("parameter %q must be a boolean", key)
	}
	return val, nil
}

func parseMultiValueParam(q url.Values, keys ...string) []string {
	var values []string
	seen := make(map[string]struct{})
	for _, k := range keys {
		for _, entry := range q[k] {
			for _, part := range strings.Split(entry, ",") {
				clean := strings.TrimSpace(part)
				if clean == "" {
					continue
				}
				lower := strings.ToLower(clean)
				if _, ok := seen[lower]; ok {
					continue
				}
				seen[lower] = struct{}{}
				values = append(values, clean)
			}
		}
	}
	return values
}

func handleRepoError(w http.ResponseWriter, action, notFoundMsg string, err error) {
	if errors.Is(err, repository.ErrNilDB) {
		response.FromError(w, action, response.NewAppError(
			http.StatusServiceUnavailable,
			"database_unavailable",
			"Database connection is not configured",
			err,
		))
		return
	}
	if errors.Is(err, repository.ErrNotFound) || errors.Is(err, sql.ErrNoRows) {
		response.Error(w, http.StatusNotFound, "not_found", notFoundMsg)
		return
	}
	response.FromError(w, action, err)
}
