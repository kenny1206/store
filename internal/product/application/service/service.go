package service

import (
	"context"
	"github.com/opentrx/mysql"
	"go.uber.org/zap"
	"store/internal/order/domain/primitive"
	"store/internal/product/application/cqe"
	"store/internal/product/domain/entity"
	"store/internal/product/domain/repository"
	"store/internal/product/domain/service"
	"store/library/app/application/dto"
	"store/library/log"
)

type Service struct {
	l    *log.Logger
	repo repository.Repository
	ds   *service.Service
}

func New(opts ...OptionFunc) (*Service, error) {
	s := &Service{}
	for _, opt := range opts {
		if err := opt(s); err != nil {
			return nil, err
		}
	}

	ds, err := service.New(
		service.WithLogger(s.l),
		service.WithRepository(s.repo),
	)
	if err != nil {
		return nil, err
	}
	s.ds = ds

	return s, nil
}

func (s *Service) AllocateInventory(ctx context.Context, cmd *cqe.AllocateInventoryCommand) error {
	var fields []zap.Field
	if cmd.XID != "" {
		ctx = context.WithValue(ctx, mysql.XID, cmd.XID)
		fields = append(fields, zap.String("xid", cmd.XID))
	}
	fields = append(fields, zap.Any("variants", cmd.Inventories))
	s.l.Debug("allocate inventory", fields...)

	var ivs = make([]*primitive.Inventory, len(cmd.Inventories))
	if err := dto.JsonConverter(cmd.Inventories, &ivs); err != nil {
		return err
	}
	vs := entity.VariantsFromInventories(ivs)
	vs, err := s.repo.FindVariants(ctx, vs)
	if err != nil {
		return err
	}
	for i, v := range vs {
		if err = v.Allocate(cmd.Inventories[i].Quantity); err != nil {
			return err
		}
	}
	err = s.repo.SaveVariants(ctx, vs)

	return err
}
