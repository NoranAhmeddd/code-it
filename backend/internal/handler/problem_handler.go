package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/response"
)

type ProblemHandler struct {
	repo *repository.ProblemRepository
}

func NewProblemHandler(repo *repository.ProblemRepository) *ProblemHandler {
	return &ProblemHandler{repo: repo}
}

func (h *ProblemHandler) GetAllProblems(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	problems, err := h.repo.GetAllProblems(ctx)
	if err != nil {
		response.FromError(w, "retrieve problems", err)
		return
	}

	response.JSON(w, http.StatusOK, problems)
}
