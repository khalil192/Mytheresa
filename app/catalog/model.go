package catalog

import (
	"errors"
	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
	"time"
)

var (
	ErrProductNotFound = errors.New("product not found")
)

type GetProductsRequest struct {
	Limit         *int
	Offset        *int
	Category      *string
	PriceLessThan *decimal.Decimal
}

type GetProductsResponse struct {
	Products   []ProductDTO `json:"products"`
	Pagination Pagination   `json:"pagination"`
}

type ProductDTO struct {
	Code      string      `json:"code"`
	Price     float64     `json:"price"`
	Category  CategoryDTO `json:"category"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}

type CategoryDTO struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type VariantDTO struct {
	Name  string  `json:"name"`
	SKU   string  `json:"sku"`
	Price float64 `json:"price"`
}

type ProductDetails struct {
	Code      string       `json:"code"`
	Price     float64      `json:"price"`
	Category  CategoryDTO  `json:"category"`
	Variants  []VariantDTO `json:"variants"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}

type Pagination struct {
	Total  int64 `json:"total"`
	Count  int   `json:"count"`
	Limit  int   `json:"limit"`
	Offset int   `json:"offset"`
}

func (ProductDTO) FromRepoModels(products []models.Product) []ProductDTO {
	res := make([]ProductDTO, len(products))
	for i, p := range products {
		res[i] = ProductDTO{}.FromRepoModel(&p)
	}
	return res
}

func (ProductDTO) FromRepoModel(p *models.Product) ProductDTO {
	if p == nil {
		return ProductDTO{}
	}

	return ProductDTO{
		Code:      p.Code,
		Price:     p.Price.InexactFloat64(),
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
		Category: CategoryDTO{
			Code: p.Category.Code,
			Name: p.Category.Name,
		},
	}
}
