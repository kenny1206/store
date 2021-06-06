package service

import (
	"context"
	"store/internal/order/domain/entity"
	"store/internal/order/domain/repository"
	"store/library/log"
)

type Service struct {
	l    *log.Logger
	repo repository.Repository
}

func New(opts ...OptionFunc) (*Service, error) {
	s := &Service{}
	for _, opt := range opts {
		if err := opt(s); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func (s *Service) SaveOrder(ctx context.Context, o *entity.Order, variants []*entity.Variant) (*entity.Order, error) {
	o, err := s.repo.SaveOrder(ctx, o)
	if err != nil {
		return nil, err
	}
	var items = make([]*entity.OrderItem, len(variants))
	for i, v := range variants {
		oi := &entity.OrderItem{
			ID:      0,
			OrderID: o.ID,
			Variant: v,
		}
		items[i] = oi
	}

	if err = s.repo.SaveOrderItems(ctx, items); err != nil {
		return nil, err
	}
	return o, nil
}
