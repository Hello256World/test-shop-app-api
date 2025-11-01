package models

import (
	"fmt"
	"time"

	"github.com/Hello256World/shop-api/repository"
	"gorm.io/gorm"
)

type VariantValue struct {
	ID            uint64     `gorm:"primaryKey"`
	VariantTypeID uint64     `gorm:"not null"`
	Value         string     `gorm:"not null"`
	DisplayOrder  uint       `gorm:"not null"`
	ModifiedAt    *time.Time `gorm:"type:timestamp with time zone"`
	CreatedAt     time.Time  `gorm:"type:timestamp with time zone;default:now()"`

	// Relations
	ProductVariantValues []ProductVariantValue `gorm:"foreignKey:VariantValueID" json:"-"`
	VariantType          VariantType           `gorm:"foreignKey:VariantTypeID"`
}

func (VariantValue) TableName() string {
	return "variant_value"
}

type VariantValueService struct {
	repo repository.Repository[VariantValue]
}

func NewVariantValueService(db *gorm.DB) *VariantValueService {
	return &VariantValueService{
		repo: repository.NewGenericRepository[VariantValue](db),
	}
}

func (v *VariantValueService) Create(variantValue VariantValue) error {
	return v.repo.Create(&variantValue)
}

func (v *VariantValueService) GetAll() (*[]VariantValue, error) {
	return v.repo.GetAll()
}

func (v *VariantValueService) GetByID(id uint64) (*VariantValue, error) {
	var variantValue VariantValue
	err := v.repo.GetQuery().Where("id = ?", id).Preload("VariantType").First(&variantValue).Error

	return &variantValue, err
}

func (v *VariantValueService) Update(variantValue *VariantValue) error {
	return v.repo.UpdateFields(variantValue)
}

func (v *VariantValueService) Delete(id uint64) error {
	return v.repo.Delete(id)
}

func (v *VariantValueService) GetByIDs(ids ...uint64) (*[]VariantValue, error) {
	var values []VariantValue
	err := v.repo.GetQuery().Where("id IN ?", ids).Find(&values).Error

	if err != nil {
		return nil, err
	}

	found := make(map[uint64]bool)
	for _, val := range values {
		found[val.ID] = true
	}

	missingIDs := make([]uint64, 0)
	for _, id := range ids {
		if !found[id] {
			missingIDs = append(missingIDs, id)
		}
	}

	if len(missingIDs) > 0 {
		return &values, fmt.Errorf("بعضی از مقدار مشخصات محصول موجود نمی‌باشد: %v", missingIDs)
	}

	return &values, err
}
