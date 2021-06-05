package endpoint

import (
	"context"
	"store/internal/order/application/cqe"
	"store/internal/order/domain/entity"
)

type Service interface {
	// CreateOrder deduct the stock of variants
	CreateOrder(context.Context, *cqe.CreateOrderCommand) (*entity.Order, error)
}
