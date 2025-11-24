package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/app/category"
	"net/http"
)

type Service interface {
	GetCategories(ctx context.Context) ([]category.CategoryDTO, error)
	CreateCategory(ctx context.Context, req *category.CreateCategoryRequest) (*category.CategoryDTO, error)
}

type CategoryHandler struct {
	service Service
}

func NewCategoryHandler(s Service) *CategoryHandler {
	return &CategoryHandler{
		service: s,
	}
}

func (h *CategoryHandler) HandleCreateCategory(w http.ResponseWriter, r *http.Request) {
	var req category.CreateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Code == "" || req.Name == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "Code and Name are required")
		return
	}

	resp, err := h.service.CreateCategory(r.Context(), &category.CreateCategoryRequest{
		Code: req.Code,
		Name: req.Name,
	})
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, fmt.Sprintf("Failed to create category, error: %s", err.Error()))
		return
	}

	api.OkCreatedResponse(w, resp)
}

func (h *CategoryHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	categories, err := h.service.GetCategories(r.Context())
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, fmt.Sprintf("Failed to create category, error: %s", err.Error()))
		return
	}

	api.OKResponse(w, categories)
}
