package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mytheresa/go-hiring-challenge/app/category"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockService struct {
	mock.Mock
}

func (m *MockService) GetCategories(ctx context.Context) ([]category.CategoryDTO, error) {
	args := m.Called(ctx)
	// Handle nil return safely for slice
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]category.CategoryDTO), args.Error(1)
}

func (m *MockService) CreateCategory(ctx context.Context, req *category.CreateCategoryRequest) (*category.CategoryDTO, error) {
	args := m.Called(ctx, req)
	// Handle nil return safely for pointer
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*category.CategoryDTO), args.Error(1)
}

// Tests...

func TestCategoryHandler_HandleGet(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockSvc := new(MockService)
		h := NewCategoryHandler(mockSvc)

		now := time.Now()
		expectedResp := []category.CategoryDTO{
			{Code: "c1", Name: "Cat 1", CreatedAt: now},
		}

		mockSvc.On("GetCategories", mock.Anything).Return(expectedResp, nil)

		req := httptest.NewRequest(http.MethodGet, "/categories", nil)
		w := httptest.NewRecorder()

		h.HandleGet(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var res []category.CategoryDTO
		err := json.NewDecoder(w.Body).Decode(&res)
		assert.NoError(t, err)
		assert.Equal(t, "c1", res[0].Code)
	})

	t.Run("Service Error", func(t *testing.T) {
		mockSvc := new(MockService)
		h := NewCategoryHandler(mockSvc)

		mockSvc.On("GetCategories", mock.Anything).Return(nil, errors.New("db failed"))

		req := httptest.NewRequest(http.MethodGet, "/categories", nil)
		w := httptest.NewRecorder()

		h.HandleGet(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

func TestCategoryHandler_HandleCreateCategory(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockSvc := new(MockService)
		h := NewCategoryHandler(mockSvc)

		payload := map[string]string{"code": "new", "name": "New"}
		body, _ := json.Marshal(payload)

		expectedResp := &category.CategoryDTO{
			Code: "new",
			Name: "New",
		}

		mockSvc.On("CreateCategory", mock.Anything, mock.MatchedBy(func(req *category.CreateCategoryRequest) bool {
			return req != nil && req.Code == "new" && req.Name == "New"
		})).Return(expectedResp, nil)

		req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		h.HandleCreateCategory(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
	})

	t.Run("Validation Error (Missing Name)", func(t *testing.T) {
		mockSvc := new(MockService)
		h := NewCategoryHandler(mockSvc)

		payload := map[string]string{"code": "only_code"}
		body, _ := json.Marshal(payload)

		req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		h.HandleCreateCategory(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "CreateCategory")
	})

	t.Run("Malformed JSON", func(t *testing.T) {
		mockSvc := new(MockService)
		h := NewCategoryHandler(mockSvc)

		req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBufferString("{wrong-json"))
		w := httptest.NewRecorder()

		h.HandleCreateCategory(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		mockSvc.AssertNotCalled(t, "CreateCategory")
	})

	t.Run("Service Error", func(t *testing.T) {
		mockSvc := new(MockService)
		h := NewCategoryHandler(mockSvc)

		payload := map[string]string{"code": "shoes", "name": "Shoes"}
		body, _ := json.Marshal(payload)

		mockSvc.On("CreateCategory", mock.Anything, mock.Anything).Return(nil, errors.New("duplicate"))

		req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		h.HandleCreateCategory(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}
