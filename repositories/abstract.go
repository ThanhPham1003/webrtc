package repositories

import (
	"chat-app-webrtc/dtos"

	"gorm.io/gorm"
)

type AbstractRepository[T any] interface {
	FindAll(pageableRequest *dtos.PaginationRequest) (*dtos.DataResponse[T], error)
	FindOneByID(id uint, preload bool) (*T, error)
	Save(entity *T) error
	SaveAll(entities []T) error
	Delete(entity *T) error
}

type AbstractRepositoryImpl[T any] struct {
	DB *gorm.DB
}

func (r *AbstractRepositoryImpl[T]) FindAll(pr *dtos.PaginationRequest) (*dtos.DataResponse[T], error) {
	return r.find(r.DB, pr)
}

func (r *AbstractRepositoryImpl[T]) FindOneByID(id uint, preload bool) (*T, error) {
	var entity T
	res := r.DB.First(&entity, id)
	if res.Error != nil {
		return nil, res.Error
	}
	return &entity, nil
}

func (r *AbstractRepositoryImpl[T]) Save(entity *T) error {
	res := r.DB.Save(entity)
	return res.Error
}

func (r *AbstractRepositoryImpl[T]) SaveAll(entities []T) error {
	res := r.DB.Save(&entities)
	return res.Error
}

func (r *AbstractRepositoryImpl[T]) Delete(entity *T) error {
	res := r.DB.Delete(entity)
	return res.Error
}

func (r *AbstractRepositoryImpl[T]) find(tx *gorm.DB, pr *dtos.PaginationRequest) (*dtos.DataResponse[T], error) {
	var entities []T
	var total int64
	res := tx.Limit(pr.PageSize).Offset((pr.Page - 1) * pr.PageSize).Find(&entities)
	if res.Error != nil {
		return nil, res.Error
	}

	var entity T
	tx.Model(&entity).Limit(-1).Offset(-1).Count(&total)

	pagination := &dtos.Pagination{
		Page:     pr.Page,
		PageSize: pr.PageSize,
		Total:    total,
	}

	return &dtos.DataResponse[T]{
		Data:       entities,
		Pagination: pagination,
	}, nil
}
