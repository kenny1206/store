package service

import (
	"context"
	"github.com/opentrx/mysql"
	context2 "github.com/transaction-wg/seata-golang/pkg/client/context"
	"go.uber.org/zap"
	"google.golang.org/grpc/metadata"
	"net/http"
	"store/internal/order/application/cqe"
	"store/internal/order/domain/entity"
	primitive2 "store/internal/order/domain/primitive"
	"store/internal/order/domain/repository"
	"store/internal/order/domain/service"
	"store/library/app/application/dto"
	"store/library/app/domain/primitive"
	"store/library/log"
	"store/protobuf/product"
)

type Service struct {
	l    *log.Logger
	repo repository.Repository
	ds   *service.Service
	ps   product.ProductServiceClient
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

func (s *Service) TXCreateOrder(ctx context.Context, cmd *cqe.CreateOrderCommand) (*entity.Order, error) {
	rc, ok := ctx.(context2.RootContext)
	outCtx := ctx
	var fields []zap.Field
	if ok {
		// used for local branch
		ctx = context.WithValue(ctx, mysql.XID, rc.GetXID())
		// used for remote branch
		outCtx = metadata.AppendToOutgoingContext(ctx, mysql.XID, rc.GetXID())
		// add xid to log fields for tracing
		fields = append(fields, zap.String("xid", cmd.XID))
	}
	fields = append(fields, zap.Any("variants", cmd.Inventories))
	s.l.Debug("created order", fields...)

	// todo, do rpc with outCtx
	_ = outCtx
	var pvs []*product.InventoryRequest

	if err := dto.JsonConverter(cmd.Inventories, &pvs); err != nil {
		return nil, err
	}
	resp, err := s.ps.AllocateInventory(outCtx, &product.InventoriesRequest{Inventories: pvs})
	if err != nil {
		return nil, err
	}
	if resp.Code != http.StatusOK {
		return nil, primitive.NewOutgoingError(resp.Code, resp.Msg)
	}
	o := &entity.Order{}
	var ovs []*primitive2.Inventory
	if err = dto.JsonConverter(cmd.Inventories, &ovs); err != nil {
		return nil, err
	}
	o, err = s.ds.SaveOrder(ctx, o, ovs)
	return o, err
}
