package service

import (
	"context"
	"errors"
	"github.com/mytheresa/go-hiring-challenge/app/catalog"
	"github.com/mytheresa/go-hiring-challenge/models"
	"gorm.io/gorm"
)

const (
	MaxLimitPerPage = 100
)

type ProductsRepository interface {
	GetProductByCode(ctx context.Context, code string) (*models.Product, error)
	GetProducts(ctx context.Context, filter *models.ProductFilter) ([]models.Product, int64, error)
}

type Service struct {
	repo ProductsRepository
}

func NewService(repo ProductsRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetProducts(ctx context.Context, req *catalog.GetProductsRequest) (*catalog.GetProductsResponse, error) {
	limit := 10
	if req.Limit != nil && *req.Limit > 0 {
		limit = min(*req.Limit, MaxLimitPerPage)
	}

	offset := 0
	if req.Offset != nil && *req.Offset >= 0 {
		offset = *req.Offset
	}

	filter := &models.ProductFilter{
		Limit:         &limit,
		Offset:        &offset,
		Category:      req.Category,
		PriceLessThan: req.PriceLessThan,
	}

	products, total, err := s.repo.GetProducts(ctx, filter)
	if err != nil {
		return nil, err
	}

	return &catalog.GetProductsResponse{
		Products: catalog.ProductDTO{}.FromRepoModels(products),
		Pagination: catalog.Pagination{
			Total:  total,
			Count:  len(products),
			Limit:  limit,
			Offset: offset,
		},
	}, nil
}

func (s *Service) GetProductDetails(ctx context.Context, code string) (*catalog.ProductDetails, error) {
	product, err := s.repo.GetProductByCode(ctx, code)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, catalog.ErrProductNotFound
		}
		return nil, err
	}

	variantDTOs := make([]catalog.VariantDTO, len(product.Variants))
	for i, v := range product.Variants {
		var finalPrice float64
		if v.Price != nil {
			finalPrice = v.Price.InexactFloat64()
		} else {
			finalPrice = product.Price.InexactFloat64()
		}

		variantDTOs[i] = catalog.VariantDTO{
			Name:  v.Name,
			SKU:   v.SKU,
			Price: finalPrice,
		}
	}

	return &catalog.ProductDetails{
		Code:  product.Code,
		Price: product.Price.InexactFloat64(),
		Category: catalog.CategoryDTO{
			Code: product.Category.Code,
			Name: product.Category.Name,
		},
		Variants:  variantDTOs,
		CreatedAt: product.CreatedAt,
		UpdatedAt: product.UpdatedAt,
	}, nil
}
