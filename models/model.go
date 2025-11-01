package models

import (
	"github.com/Hello256World/shop-api/repository"
	"gorm.io/gorm"
)

type Model struct {}

type ModelService struct {
	repo repository.Repository[Model]
}

func NewModelSerivce(db *gorm.DB) *ModelService {
	return &ModelService{
		repo: repository.NewGenericRepository[Model](db),
	}
}

func (m *ModelService) BeginTransaction() *gorm.DB {
	return m.repo.GetQuery().Begin()
}
