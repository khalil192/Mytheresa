package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/mytheresa/go-hiring-challenge/app/catalog"
	"github.com/mytheresa/go-hiring-challenge/app/catalog/handler"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockService struct {
	mock.Mock
}

func (m *MockService) GetProducts(ctx context.Context, req *catalog.GetProductsRequest) (*catalog.GetProductsResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*catalog.GetProductsResponse), args.Error(1)
}

func (m *MockService) GetProductDetails(ctx context.Context, code string) (*catalog.ProductDetails, error) {
	args := m.Called(ctx, code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*catalog.ProductDetails), args.Error(1)
}

// Tests ...

func TestCatalogHandler_HandleGet(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockSvc := new(MockService)
		h := handler.NewCatalogHandler(mockSvc)

		mockSvc.On("GetProducts", mock.Anything, mock.MatchedBy(func(req *catalog.GetProductsRequest) bool {
			return req.Limit != nil && *req.Limit == 10
		})).Return(&catalog.GetProductsResponse{
			Products: []catalog.ProductDTO{{Code: "P1"}},
		}, nil)

		req := httptest.NewRequest(http.MethodGet, "/catalog?limit=10", nil)
		w := httptest.NewRecorder()

		h.HandleGet(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp catalog.GetProductsResponse
		err := json.NewDecoder(w.Body).Decode(&resp)
		assert.NoError(t, err)
		assert.Equal(t, "P1", resp.Products[0].Code)
	})

	t.Run("Service Error", func(t *testing.T) {
		mockSvc := new(MockService)
		h := handler.NewCatalogHandler(mockSvc)

		mockSvc.On("GetProducts", mock.Anything, mock.Anything).Return(nil, errors.New("service fail"))

		req := httptest.NewRequest(http.MethodGet, "/catalog", nil)
		w := httptest.NewRecorder()

		h.HandleGet(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("Invalid Query Param", func(t *testing.T) {
		mockSvc := new(MockService)
		h := handler.NewCatalogHandler(mockSvc)

		req := httptest.NewRequest(http.MethodGet, "/catalog?price_less_than=abc", nil)
		w := httptest.NewRecorder()

		h.HandleGet(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "GetProducts")
	})
}

func TestCatalogHandler_HandleGetDetails(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockSvc := new(MockService)
		h := handler.NewCatalogHandler(mockSvc)

		mockSvc.On("GetProductDetails", mock.Anything, "P1").Return(&catalog.ProductDetails{Code: "P1"}, nil)

		req := httptest.NewRequest(http.MethodGet, "/catalog/P1", nil)
		req.SetPathValue("code", "P1")
		w := httptest.NewRecorder()

		h.HandleGetDetails(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("Not Found", func(t *testing.T) {
		mockSvc := new(MockService)
		h := handler.NewCatalogHandler(mockSvc)

		mockSvc.On("GetProductDetails", mock.Anything, "UNKNOWN").Return(nil, catalog.ErrProductNotFound)

		req := httptest.NewRequest(http.MethodGet, "/catalog/UNKNOWN", nil)
		req.SetPathValue("code", "UNKNOWN")
		w := httptest.NewRecorder()

		h.HandleGetDetails(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}
