package dao

import (
	"context"
	"store/internal/product/infrastructure/model"
)

func (d *Dao) GetVariants(ctx context.Context, v *model.Variant) ([]*model.Variant, error) {
	return []*model.Variant{
		{
			ID:        1,
			ProductID: 1,
			Stock:     10,
		},
	}, nil
}

func (d *Dao) SaveVariants(ctx context.Context, vs *model.Variant) error {
	return nil
}
