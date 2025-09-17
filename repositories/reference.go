package repositories

import (
	"chat-app-webrtc/dtos"
	"chat-app-webrtc/repositories/db"
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ReferenceRepository[T db.GenericModel] interface {
	Save(ctx context.Context, entity *T) error
	SaveTx(tx *gorm.DB, entity *T) error
	SaveAll(ctx context.Context, entities []T) error
	SaveAllTx(tx *gorm.DB, entities []T) error
	Update(ctx context.Context, id uint, entity *map[string]interface{}) error
	UpdateTx(tx *gorm.DB, id uint, entity *map[string]interface{}) error
	Delete(ctx context.Context, entity *T) error
	DeleteTx(tx *gorm.DB, entity *T) error

	BulkDelete(ctx context.Context, ids []uint) error

	FindAll(ctx context.Context, pr *dtos.PaginationRequest) (*dtos.DataResponse[T], error)
	FindOneByID(ctx context.Context, id uint, preload bool) (*T, error)
	Paginate(ctx context.Context, tx *gorm.DB, pr *dtos.PaginationRequest) (*dtos.DataResponse[T], error)
	Query(ctx context.Context, query interface{}, pr *dtos.PaginationRequest) (*dtos.DataResponse[T], error)
	Search(ctx context.Context, sr dtos.SearchRequest) (*dtos.DataResponse[T], error)
}

type ReferenceRepositoryImpl[T db.GenericModel] struct {
	DB *gorm.DB
}

func (r *ReferenceRepositoryImpl[T]) FindAll(ctx context.Context, pr *dtos.PaginationRequest) (*dtos.DataResponse[T], error) {
	tx := r.DB.WithContext(ctx).Order("id DESC").Preload(clause.Associations)
	return r.Paginate(ctx, tx, pr)
}

func (r *ReferenceRepositoryImpl[T]) FindOneByID(ctx context.Context, id uint, preload bool) (*T, error) {
	var entity T
	tx := r.DB.WithContext(ctx)
	if preload {
		tx = tx.Preload(clause.Associations)
	}
	res := tx.First(&entity, id)
	if res.Error != nil {
		return nil, res.Error
	}
	return &entity, nil
}

func (r *ReferenceRepositoryImpl[T]) Save(ctx context.Context, entity *T) error {
	return r.SaveTx(r.DB.WithContext(ctx), entity)
}

func (r *ReferenceRepositoryImpl[T]) SaveTx(tx *gorm.DB, entity *T) error {
	res := tx.Save(entity)
	return res.Error
}

func (r *ReferenceRepositoryImpl[T]) Update(ctx context.Context, id uint, request *map[string]interface{}) error {
	return r.UpdateTx(r.DB.WithContext(ctx), id, request)
}

func (r *ReferenceRepositoryImpl[T]) UpdateTx(tx *gorm.DB, id uint, request *map[string]interface{}) error {
	var entity T
	res := tx.First(&entity, id)
	if res.Error != nil {
		return res.Error
	}
	updateTx := tx.Model(&entity).Updates(request)
	return updateTx.Error
}

func (r *ReferenceRepositoryImpl[T]) SaveAll(ctx context.Context, entities []T) error {
	return r.SaveAllTx(r.DB.WithContext(ctx), entities)
}

func (r *ReferenceRepositoryImpl[T]) SaveAllTx(tx *gorm.DB, entities []T) error {
	res := tx.Save(&entities)
	return res.Error
}

func (r *ReferenceRepositoryImpl[T]) Delete(ctx context.Context, entity *T) error {
	return r.DeleteTx(r.DB.WithContext(ctx), entity)
}

func (r *ReferenceRepositoryImpl[T]) DeleteTx(tx *gorm.DB, entity *T) error {
	res := tx.Delete(entity)
	return res.Error
}

func (r *ReferenceRepositoryImpl[T]) Paginate(ctx context.Context, tx *gorm.DB, pr *dtos.PaginationRequest) (*dtos.DataResponse[T], error) {
	if pr == nil || pr.Page < 1 || pr.PageSize < 1 {
		pr = &dtos.PaginationRequest{
			Page:     1,
			PageSize: 10,
		}
	}
	var entities []T
	var total int64

	res := tx.WithContext(ctx).Limit(pr.PageSize).Offset((pr.Page - 1) * pr.PageSize).Find(&entities)
	if res.Error != nil {
		return nil, res.Error
	}

	var entity T
	tx.WithContext(ctx).Model(&entity).Limit(-1).Offset(-1).Count(&total)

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

func (r *ReferenceRepositoryImpl[T]) Query(ctx context.Context, query interface{}, pr *dtos.PaginationRequest) (*dtos.DataResponse[T], error) {
	tx := r.DB.WithContext(ctx).Where(query)
	return r.Paginate(ctx, tx, pr)
}

func (r *ReferenceRepositoryImpl[T]) Search(ctx context.Context, sr dtos.SearchRequest) (*dtos.DataResponse[T], error) {
	tx := r.DB.WithContext(ctx)

	// since T is model type, get allowed fields from model
	entity := newInstance[T]()
	allowedFields := entity.GetFields()

	if sr.Filter != nil {
		whereClause, args := sr.Filter.BuildWhereClause(allowedFields)
		if whereClause != "" {
			tx = tx.Where(whereClause, args...)
		}
	}

	if sr.Sort != nil {
		orderClause := sr.Sort.BuildOrderClause(allowedFields)
		if orderClause != "" {
			tx = tx.Order(orderClause)
		}
	}

	if len(sr.Include) > 0 {
		tx = tx.Preload(clause.Associations)
	}

	return r.Paginate(ctx, tx, &sr.PaginationRequest)
}

func (r *ReferenceRepositoryImpl[T]) BulkDelete(ctx context.Context, ids []uint) error {
	if len(ids) == 0 {
		return nil // Nothing to delete
	}

	var model T
	result := r.DB.WithContext(ctx).Where("id IN ?", ids).Delete(&model)

	if result.Error != nil {
		return result.Error
	}

	return nil
}

func newInstance[T any]() T {
	var t T
	return t
}
