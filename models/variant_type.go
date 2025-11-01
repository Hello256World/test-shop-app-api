package models

import (
	"time"

	"github.com/Hello256World/shop-api/repository"
	"gorm.io/gorm"
)

type VariantType struct {
	ID           uint64     `gorm:"primaryKey"`
	Name         string     `gorm:"not null;unique"`
	DisplayOrder uint       `gorm:"not null"`
	ModifiedAt   *time.Time `gorm:"type:timestamp with time zone"`
	CreatedAt    time.Time  `gorm:"type:timestamp with time zone;default:now()"`

	// Relations
	VariantValues []VariantValue `gorm:"foreignKey:VariantTypeID" json:"-"`
}

func (VariantType) TableName() string {
	return "variant_type"
}

type VariantTypeService struct {
	repo repository.Repository[VariantType]
}

func NewVariantTypeService(db *gorm.DB) *VariantTypeService {
	return &VariantTypeService{
		repo: repository.NewGenericRepository[VariantType](db),
	}
}

func (v *VariantTypeService) Create(variantType VariantType) error {
	return v.repo.Create(&variantType)
}

func (v *VariantTypeService) GetAll() (*[]VariantType, error) {
	return v.repo.GetAll()
}

func (v *VariantTypeService) GetByID(id uint64) (*VariantType, error) {
	return v.repo.GetByID(id)
}

func (v *VariantTypeService) Update(variantType VariantType) error {
	return v.repo.UpdateFields(&variantType)
}

func (v *VariantTypeService) Delete(id uint64) error {
	return v.repo.Delete(id)
}
