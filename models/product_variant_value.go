package models

import (
	"time"

	"github.com/Hello256World/shop-api/repository"
	"gorm.io/gorm"
)

type ProductVariantValue struct {
	ID               uint64     `gorm:"primaryKey"`
	ProductVariantID uint64     `gorm:"not null"`
	VariantValueID   uint64     `gorm:"not null"`
	ModifiedAt       *time.Time `gorm:"type:timestamp with time zone"`
	CreatedAt        time.Time  `gorm:"type:timestamp with time zone;default:now()"`
}

func (ProductVariantValue) TableName() string {
	return "product_variant_value"
}

type ProductVariantValueService struct {
	repo repository.Repository[ProductVariantValue]
}

func NewProductVariantValueService(db *gorm.DB) *ProductVariantValueService {
	return &ProductVariantValueService{
		repo: repository.NewGenericRepository[ProductVariantValue](db),
	}
}

func (p *ProductVariantValueService) Create(productVariantValue *ProductVariantValue) error {
	return p.repo.Create(productVariantValue)
}

func (p *ProductVariantValueService) CreateRange(productVariantValues *[]ProductVariantValue) error {
	return p.repo.GetQuery().Create(productVariantValues).Error
}
