package repository

import (
	"context"
	"store/internal/product/domain/entity"
	"store/internal/product/infrastructure/dao"

	"store/internal/product/domain/repository"
)

type Repository struct {
	d *dao.Dao
}

func (r Repository) FindVariants(ctx context.Context, variants []*entity.Variant) ([]*entity.Variant, error) {
	panic("implement me")
}

func (r Repository) SaveVariants(ctx context.Context, variants []*entity.Variant) error {
	panic("implement me")
}

func New(d *dao.Dao) (repository.Repository, error) {
	repo := &Repository{
		d: d,
	}
	return repo, nil
}
