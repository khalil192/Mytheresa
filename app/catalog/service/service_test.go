package service_test

import (
	"context"
	"errors"
	"github.com/mytheresa/go-hiring-challenge/app/catalog/service"
	"testing"
	"time"

	"github.com/mytheresa/go-hiring-challenge/app/catalog" // Importing DTOs from parent package
	appModels "github.com/mytheresa/go-hiring-challenge/app/catalog"
	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

type MockRepo struct {
	mock.Mock
}

func (m *MockRepo) GetProducts(ctx context.Context, filter *models.ProductFilter) ([]models.Product, int64, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]models.Product), args.Get(1).(int64), args.Error(2)
}

func (m *MockRepo) GetProductByCode(ctx context.Context, code string) (*models.Product, error) {
	args := m.Called(ctx, code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Product), args.Error(1)
}

// Tests ...

func TestService_GetProducts(t *testing.T) {
	t.Run("Apply default pagination", func(t *testing.T) {
		mockRepo := new(MockRepo)
		svc := service.NewService(mockRepo)

		mockRepo.On("GetProducts", mock.Anything, mock.MatchedBy(func(f *models.ProductFilter) bool {
			return f.Limit != nil && *f.Limit == 10 && f.Offset != nil && *f.Offset == 0
		})).Return([]models.Product{}, int64(0), nil)

		req := &catalog.GetProductsRequest{}
		_, err := svc.GetProducts(context.Background(), req)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Max limit on response size", func(t *testing.T) {
		mockRepo := new(MockRepo)
		svc := service.NewService(mockRepo)

		mockRepo.On("GetProducts", mock.Anything, mock.MatchedBy(func(f *models.ProductFilter) bool {
			return *f.Limit == 100
		})).Return([]models.Product{}, int64(0), nil)

		limit := 150
		req := &catalog.GetProductsRequest{Limit: &limit}
		_, err := svc.GetProducts(context.Background(), req)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Filters are passed correctly", func(t *testing.T) {
		mockRepo := new(MockRepo)
		svc := service.NewService(mockRepo)

		category := "shoes"
		price := decimal.NewFromFloat(50.00)

		mockRepo.On("GetProducts", mock.Anything, mock.MatchedBy(func(f *models.ProductFilter) bool {
			if f.Category == nil || f.PriceLessThan == nil {
				return false
			}
			return *f.Category == "shoes" && f.PriceLessThan.Equal(price)
		})).Return([]models.Product{}, int64(0), nil)

		req := &catalog.GetProductsRequest{
			Category:      &category,
			PriceLessThan: &price,
		}
		_, err := svc.GetProducts(context.Background(), req)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Success Data Mapping", func(t *testing.T) {
		mockRepo := new(MockRepo)
		svc := service.NewService(mockRepo)

		now := time.Date(2025, 11, 23, 14, 24, 22, 0, time.UTC)
		mockData := []models.Product{
			{
				Code:      "P1",
				Price:     decimal.NewFromFloat(10.00),
				CreatedAt: now,
				UpdatedAt: now,
				Category: models.Category{
					Code: "c1",
					Name: "C1",
				},
			},
		}

		mockRepo.On("GetProducts", mock.Anything, mock.Anything).Return(mockData, int64(1), nil)

		req := &catalog.GetProductsRequest{}
		resp, err := svc.GetProducts(context.Background(), req)

		assert.NoError(t, err)
		assert.Len(t, resp.Products, 1)

		p := resp.Products[0]
		assert.Equal(t, "P1", p.Code)
		assert.Equal(t, 10.00, p.Price)
		assert.Equal(t, "c1", p.Category.Code)
		assert.Equal(t, now, p.CreatedAt)
	})

	t.Run("Repo Failure", func(t *testing.T) {
		mockRepo := new(MockRepo)
		svc := service.NewService(mockRepo)

		mockRepo.On("GetProducts", mock.Anything, mock.Anything).Return(nil, int64(0), errors.New("db error"))

		req := &catalog.GetProductsRequest{}
		resp, err := svc.GetProducts(context.Background(), req)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Equal(t, "db error", err.Error())
	})
}

func TestService_GetProductDetails(t *testing.T) {
	t.Run("Price Inheritance Logic", func(t *testing.T) {
		mockRepo := new(MockRepo)
		svc := service.NewService(mockRepo)

		parentPrice := decimal.NewFromFloat(100.00)
		specificPrice := decimal.NewFromFloat(120.00)

		mockRepo.On("GetProductByCode", mock.Anything, "PROD1").Return(&models.Product{
			Code:     "PROD1",
			Price:    parentPrice,
			Category: models.Category{Code: "c", Name: "C"},
			Variants: []models.Variant{
				{Name: "nilPrice", Price: nil},
				{Name: "existingPrice", Price: &specificPrice},
			},
		}, nil)

		resp, err := svc.GetProductDetails(context.Background(), "PROD1")

		assert.NoError(t, err)
		assert.NotNil(t, resp)

		assert.Equal(t, 100.00, resp.Variants[0].Price, "parent price is inherited")
		assert.Equal(t, 120.00, resp.Variants[1].Price, "use existing variant price")
	})

	t.Run("Not Found Returns ErrProductNotFound", func(t *testing.T) {
		mockRepo := new(MockRepo)
		svc := service.NewService(mockRepo)

		mockRepo.On("GetProductByCode", mock.Anything, "dummy").Return(nil, gorm.ErrRecordNotFound)

		_, err := svc.GetProductDetails(context.Background(), "dummy")

		assert.ErrorIs(t, err, appModels.ErrProductNotFound)
	})
}
