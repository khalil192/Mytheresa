package category

import (
	"github.com/mytheresa/go-hiring-challenge/models"
	"time"
)

type CreateCategoryRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type CategoryDTO struct {
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (CategoryDTO) FromRepoModel(category *models.Category) *CategoryDTO {
	if category == nil {
		return &CategoryDTO{}
	}

	return &CategoryDTO{
		Code:      category.Code,
		Name:      category.Name,
		CreatedAt: category.CreatedAt,
		UpdatedAt: category.UpdatedAt,
	}
}

func (CategoryDTO) FromRepoModels(categories []models.Category) []CategoryDTO {
	resp := make([]CategoryDTO, len(categories))
	for i, category := range categories {
		resp[i] = *CategoryDTO{}.FromRepoModel(&category)
	}

	return resp
}
