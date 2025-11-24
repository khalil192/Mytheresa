package handler

import (
	"context"
	"errors"
	"fmt"
	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/app/catalog"
	"github.com/shopspring/decimal"
	"net/http"
	"net/url"
	"strconv"
)

type Service interface {
	GetProducts(ctx context.Context, req *catalog.GetProductsRequest) (*catalog.GetProductsResponse, error)
	GetProductDetails(ctx context.Context, code string) (*catalog.ProductDetails, error)
}

type CatalogHandler struct {
	service Service
}

func NewCatalogHandler(s Service) *CatalogHandler {
	return &CatalogHandler{
		service: s,
	}
}

func (h *CatalogHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	req, err := h.parseListRequest(r)
	if err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	resp, err := h.service.GetProducts(r.Context(), &req)
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, "Failed to fetch products")
		return
	}

	api.OKResponse(w, resp)
}

func (h *CatalogHandler) HandleGetDetails(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if code == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "Product code is required")
		return
	}

	resp, err := h.service.GetProductDetails(r.Context(), code)
	if err != nil {
		if errors.Is(err, catalog.ErrProductNotFound) {
			api.ErrorResponse(w, http.StatusNotFound, "Product not found")
		} else {
			api.ErrorResponse(w, http.StatusInternalServerError, "Failed to fetch product details")
		}
		return
	}

	api.OKResponse(w, resp)
}

func (h *CatalogHandler) parseListRequest(r *http.Request) (catalog.GetProductsRequest, error) {
	query := r.URL.Query()
	var req catalog.GetProductsRequest
	var err error

	req.Limit, err = getIntPtr(&query, "limit")
	if err != nil {
		return req, err
	}

	req.Offset, err = getIntPtr(&query, "offset")
	if err != nil {
		return req, err
	}

	if category := query.Get("category"); category != "" {
		req.Category = &category
	}

	if priceStr := query.Get("price_less_than"); priceStr != "" {
		p, err := decimal.NewFromString(priceStr)
		if err != nil {
			return req, fmt.Errorf("invalid value for price_less_than parameter")
		}
		req.PriceLessThan = &p
	}

	return req, nil
}

func getIntPtr(query *url.Values, key string) (*int, error) {
	valStr := query.Get(key)
	if valStr == "" {
		return nil, nil
	}
	val, err := strconv.Atoi(valStr)
	if err != nil {
		return nil, fmt.Errorf("invalid %s parameter", key)
	}
	return &val, nil
}
