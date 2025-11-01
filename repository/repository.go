package repository

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

type Repository[T any] interface {
	GetQuery() *gorm.DB
	Create(entity *T) error
	GetAll() (*[]T, error)
	GetByID(id uint64) (*T, error)
	Update(entity *T) error
	UpdateFields(entity *T) error
	Delete(id uint64) error
}

type genericRepository[T any] struct {
	db *gorm.DB
}

func NewGenericRepository[T any](db *gorm.DB) *genericRepository[T] {
	return &genericRepository[T]{db: db}
}

func (r *genericRepository[T]) GetQuery() *gorm.DB {
	return r.db
}

func (r *genericRepository[T]) Create(entity *T) error {
	err := r.db.Create(entity).Error

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		if pgErr.Code == "23505" {
			return errors.New("دیتا تکراری است")
		}
		if pgErr.Code == "23503" {
			return errors.New("دیتای مرتبط یافت نشد")
		}
	}

	return err
}

func (r *genericRepository[T]) GetAll() (*[]T, error) {
	var entities []T
	result := r.db.Find(&entities)
	return &entities, result.Error
}

func (r *genericRepository[T]) GetByID(id uint64) (*T, error) {
	var entity T
	result := r.db.First(&entity, id)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, errors.New("دیتا یافت نشد")
	}
	return &entity, result.Error
}

func (r *genericRepository[T]) Update(entity *T) error {
	return r.db.Save(entity).Error
}

func (r *genericRepository[T]) UpdateFields(entity *T) error {
	return r.db.Updates(entity).Error
}

func (r *genericRepository[T]) Delete(id uint64) error {
	res := r.db.Delete(new(T), id)

	if res.RowsAffected == 0 {
		return errors.New("دیتا یافت نشد")
	}

	return res.Error
}
