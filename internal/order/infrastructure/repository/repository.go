package repository

import (
	"context"
	"store/internal/order/domain/entity"
	"store/internal/order/infrastructure/dao"

	"store/internal/order/domain/repository"
)

type Repository struct {
	d *dao.Dao
}

func (r Repository) SaveOrderItems(ctx context.Context, items []*entity.OrderItem) error {
	panic("implement me")
}

func (r Repository) SaveOrder(ctx context.Context, o *entity.Order) (*entity.Order, error) {
	panic("implement me")
}

func New(d *dao.Dao) (repository.Repository, error) {
	repo := &Repository{
		d: d,
	}
	return repo, nil
}
