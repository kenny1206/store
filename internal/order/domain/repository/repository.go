package repository

import (
	"context"
	"store/internal/order/domain/entity"
)

type Repository interface {
	SaveOrder(ctx context.Context, o *entity.Order) (*entity.Order, error)
	SaveOrderItems(ctx context.Context, items []*entity.OrderItem) error
}
