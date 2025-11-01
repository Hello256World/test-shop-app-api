package models

import (
	"time"

	"github.com/Hello256World/shop-api/repository"
	"gorm.io/gorm"
)

type ProductVariant struct {
	ID             uint64     `gorm:"primaryKey"`
	ProductID      uint64     `gorm:"not null"`
	SKU            string     `gorm:"not null;unique"`
	Price          float64    `gorm:"not null"`
	StockQuantity  int        `gorm:"not null"`
	ShipmentWeight float64    `gorm:"not null"`
	ModifiedAt     *time.Time `gorm:"type:timestamp with time zone"`
	CreatedAt      time.Time  `gorm:"type:timestamp with time zone;default:now()"`

	//Relations
	ProductVariantValues []ProductVariantValue `gorm:"foreignKey:ProductVariantID;constraint:OnDelete:CASCADE;"`
	CartProducts         []CartProduct         `gorm:"foreignKey:ProductVariantID" json:"-"`
	OrderProducts        []OrderProduct        `gorm:"foreignKey:ProductVariantID" json:"-"`
}

func (ProductVariant) TableName() string {
	return "product_variant"
}

type ProductVariantService struct {
	repo repository.Repository[ProductVariant]
}

func NewProductVariantService(db *gorm.DB) *ProductVariantService {
	return &ProductVariantService{
		repo: repository.NewGenericRepository[ProductVariant](db),
	}
}

func (p *ProductVariantService) Create(productVariant *ProductVariant) error {
	return p.repo.Create(productVariant)
}

func (p *ProductVariantService) GetByProductID(productId uint64) (*[]ProductVariant, error) {
	var productVariants []ProductVariant

	err := p.repo.GetQuery().Where("product_id = ?", productId).Preload("ProductVariantValues").Find(&productVariants).Error

	return &productVariants, err
}

func (p *ProductVariantService) GetByID(id uint64) (*ProductVariant, error) {
	return p.repo.GetByID(id)
}

func (p *ProductVariantService) GetByIDWithValues(id uint64) (*ProductVariant, error) {
	var productVariant ProductVariant
	err := p.repo.GetQuery().Preload("ProductVariantValues").First(&productVariant, id).Error

	return &productVariant, err
}

func (p *ProductVariantService) GetAllByID(id ...uint64) (*[]ProductVariant, error) {
	var productVariants []ProductVariant
	err := p.repo.GetQuery().Where("id IN ?", id).Find(&productVariants).Error

	return &productVariants, err
}

func (p *ProductVariantService) Update(productVariant *ProductVariant) error {
	return p.repo.UpdateFields(productVariant)
}

func (p *ProductVariantService) Delete(id uint64) error {
	return p.repo.Delete(id)
}
