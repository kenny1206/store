package repository

import (
	"context"
	"store/internal/product/domain/entity"
	"store/internal/product/infrastructure/dao"
	"store/internal/product/infrastructure/model"
	"store/library/app/infrastructure/data_mapper"

	"store/internal/product/domain/repository"
)

type Repository struct {
	d *dao.Dao
}

func (r Repository) FindVariants(ctx context.Context, variants []*entity.Variant) ([]*entity.Variant, error) {
	var result []*entity.Variant
	for _, v := range variants {
		mv := &model.Variant{}
		if err := data_mapper.AutoMap(v, mv); err != nil {
			return nil, err
		}
		mvs, err := r.d.GetVariants(ctx, mv)
		if err != nil {
			return nil, err
		}
		for _, val := range mvs {
			ev := &entity.Variant{}
			if err = data_mapper.AutoMap(val, ev); err != nil {
				return nil, err
			}
			result = append(result, ev)
		}
	}
	return result, nil
}

func (r Repository) SaveVariants(ctx context.Context, variants []*entity.Variant) error {
	for _, v := range variants {
		mv := &model.Variant{}
		if err := data_mapper.AutoMap(v, mv); err != nil {
			return err
		}
		if err := r.d.SaveVariant(ctx, mv); err != nil {
			return err
		}
	}
	return nil
}

func New(d *dao.Dao) (repository.Repository, error) {
	repo := &Repository{
		d: d,
	}
	return repo, nil
}
