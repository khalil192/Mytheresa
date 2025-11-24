package models

import (
	"context"
	"gorm.io/gorm"
)

type ProductsRepository struct {
	db *gorm.DB
}

func NewProductsRepository(db *gorm.DB) *ProductsRepository {
	return &ProductsRepository{
		db: db,
	}
}

func (r *ProductsRepository) GetProducts(ctx context.Context, filter *ProductFilter) ([]Product, int64, error) {
	var products []Product
	var total int64

	query := r.db.WithContext(ctx).Model(&Product{})

	if filter.Category != nil && *filter.Category != "" {
		sub := r.db.Model(&Category{}).
			Select("id").
			Where("code = ?", *filter.Category)

		query = query.Where("category_id IN (?)", sub)
	}

	if filter.PriceLessThan != nil {
		query = query.Where("price < ?", filter.PriceLessThan)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if filter.Limit != nil && *filter.Limit > 0 {
		query = query.Limit(*filter.Limit)
	}

	if filter.Offset != nil && *filter.Offset >= 0 {
		query = query.Offset(*filter.Offset)
	}

	if err := query.Preload("Category").Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

func (r *ProductsRepository) GetProductByCode(ctx context.Context, code string) (*Product, error) {
	var product Product
	err := r.db.WithContext(ctx).
		Model(&Product{}).
		Preload("Category").
		Preload("Variants").
		Where("code = ?", code).
		First(&product).Error

	if err != nil {
		return nil, err
	}
	return &product, nil
}
