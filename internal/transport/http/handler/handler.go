package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	internalerrors "github.com/OlegLaban/billAI-Category-service/internal/internal_errors"
	"github.com/OlegLaban/billAI-Category-service/internal/models"
	"github.com/OlegLaban/billAI-Category-service/internal/service"
	logger "github.com/clhupep/simple-logger"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

type Handler struct {
	service *service.CategoryService
	logger  *logger.Logger
}

func NewHandler(cs *service.CategoryService, l *logger.Logger) *Handler {
	return &Handler{
		service: cs,
		logger:  l,
	}
}

func (h *Handler) RegisterRoute(r chi.Router) {
	r.Get("/load", h.LoadBaseCategories)
}

func (h *Handler) LoadBaseCategories(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(r.Header.Get("X-UserID"))
	if err != nil {
		h.logger.Info("error to parse id: %v", err)
		writeJson(w, http.StatusBadRequest, ErrorResponse{Error: "Invalid user ID format in header"})
		return
	}
	categories, err := h.service.GetUserCategories(r.Context(), userID)
	if err != nil {
		if errors.Is(err, internalerrors.ErrorUserNotFound) {
			h.logger.Info("user not found")
			writeJson(w, http.StatusBadRequest, ErrorResponse{Error: "User not found"})
			return
		}
		h.logger.Error("error in service: %v", err)
		writeJson(w, http.StatusInternalServerError, ErrorResponse{Error: "Server error"})
		return
	}
	type response struct {
		Categories []models.Category `json:"categories"`
	}
	writeJson(w, http.StatusOK, response{Categories: categories})
}

func writeJson(w http.ResponseWriter, status int, response any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(response)
}
