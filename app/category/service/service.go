package service

import (
	"context"
	"github.com/mytheresa/go-hiring-challenge/app/category"
	"github.com/mytheresa/go-hiring-challenge/models"
)

type CategoryRepository interface {
	GetCategories(ctx context.Context) ([]models.Category, error)
	CreateCategory(ctx context.Context, category *models.Category) (*models.Category, error)
}

type Service struct {
	repo CategoryRepository
}

func NewService(repo CategoryRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetCategories(ctx context.Context) ([]category.CategoryDTO, error) {
	categories, err := s.repo.GetCategories(ctx)
	if err != nil {
		return nil, err
	}

	return category.CategoryDTO{}.FromRepoModels(categories), nil
}

func (s *Service) CreateCategory(ctx context.Context, req *category.CreateCategoryRequest) (*category.CategoryDTO, error) {
	createdCat, err := s.repo.CreateCategory(ctx, &models.Category{
		Code: req.Code,
		Name: req.Name,
	})
	if err != nil {
		return nil, err
	}

	return category.CategoryDTO{}.FromRepoModel(createdCat), nil
}
