package service_test

import (
	"context"
	"errors"
	"github.com/mytheresa/go-hiring-challenge/app/category/service"
	"testing"
	"time"

	"github.com/mytheresa/go-hiring-challenge/app/category"
	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockRepo struct {
	mock.Mock
}

func (m *MockRepo) GetCategories(ctx context.Context) ([]models.Category, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.Category), args.Error(1)
}

func (m *MockRepo) CreateCategory(ctx context.Context, cat *models.Category) (*models.Category, error) {
	args := m.Called(ctx, cat)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Category), args.Error(1)
}

func TestService_GetAll(t *testing.T) {

	t.Run("Success", func(t *testing.T) {
		mockRepo := new(MockRepo)
		svc := service.NewService(mockRepo)

		now := time.Now()
		mockRepo.On("GetCategories", mock.Anything).Return([]models.Category{
			{Code: "c1", Name: "Cat 1", CreatedAt: now},
			{Code: "c2", Name: "Cat 2", CreatedAt: now},
		}, nil)

		resp, err := svc.GetCategories(context.Background())

		assert.NoError(t, err)
		assert.Len(t, resp, 2)
		assert.Equal(t, "c1", resp[0].Code)
		assert.Equal(t, now, resp[0].CreatedAt)
	})

	t.Run("Repo Failure", func(t *testing.T) {
		mockRepo := new(MockRepo)
		svc := service.NewService(mockRepo)

		mockRepo.On("GetCategories", mock.Anything).Return(nil, errors.New("db connection failed"))

		resp, err := svc.GetCategories(context.Background())

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Equal(t, "db connection failed", err.Error())
	})
}

func TestService_Create(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockRepo := new(MockRepo)
		svc := service.NewService(mockRepo)

		mockRepo.On("CreateCategory", mock.Anything, mock.Anything).Return(&models.Category{
			Code:      "new",
			Name:      "New",
			CreatedAt: time.Now(),
		}, nil)

		req := &category.CreateCategoryRequest{Code: "new", Name: "New"}

		resp, err := svc.CreateCategory(context.Background(), req)

		assert.NoError(t, err)
		assert.Equal(t, "new", resp.Code)
		assert.False(t, resp.CreatedAt.IsZero())
		mockRepo.AssertExpectations(t)
	})

	t.Run("Repo Failure (Duplicate)", func(t *testing.T) {
		mockRepo := new(MockRepo)
		svc := service.NewService(mockRepo)

		mockRepo.On("CreateCategory", mock.Anything, mock.Anything).Return(nil, errors.New("duplicate entry"))

		req := &category.CreateCategoryRequest{Code: "shoes", Name: "Shoes"}

		resp, err := svc.CreateCategory(context.Background(), req)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Equal(t, "duplicate entry", err.Error())
	})
}
