package repository

import (
	"context"
	"store/internal/product/domain/entity"
)

type Repository interface {
	FindVariants(ctx context.Context, variants []*entity.Variant) ([]*entity.Variant, error)
	SaveVariants(ctx context.Context, variants []*entity.Variant) error
}
