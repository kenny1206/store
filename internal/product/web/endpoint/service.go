package endpoint

import (
	"context"
	"store/internal/product/application/cqe"
)

type Service interface {
	// AllocateInventory deduct the stock of variants
	AllocateInventory(context.Context, *cqe.AllocateInventoryCommand) error
}
