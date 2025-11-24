package models

import "time"

type Category struct {
	ID   uint   `gorm:"primaryKey"`
	Code string `gorm:"type:varchar(50);uniqueIndex;not null"`
	Name string `gorm:"type:varchar(255);not null"`

	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

func (p *Category) TableName() string {
	return "product_categories"
}
