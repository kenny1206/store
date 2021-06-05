package transport

import (
	"context"
	"github.com/go-kit/kit/transport"
	"github.com/go-kit/kit/transport/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"store/internal/order/application/cqe"
	"store/internal/order/web/endpoint"
	transport2 "store/library/app/web/transport"
	"store/library/log"
	"store/protobuf/base"
	"store/protobuf/order"
)

type gRPCServer struct {
	CreateOrderHandler grpc.Handler
}

func (g gRPCServer) Ping(ctx context.Context, empty *emptypb.Empty) (*base.Response, error) {
	panic("implement me")
}

func (g gRPCServer) CreateOrder(ctx context.Context, command *order.CreateOrderCommand) (*base.Response, error) {
	_, resp, err := g.CreateOrderHandler.ServeGRPC(ctx, command)
	return resp.(*base.Response), err
}

func (g gRPCServer) UpdateOrder(ctx context.Context, command *order.UpdateOrderCommand) (*base.Response, error) {
	panic("implement me")
}

func (g gRPCServer) DeleteOrder(ctx context.Context, command *order.DeleteOrderCommand) (*base.Response, error) {
	panic("implement me")
}

func (g gRPCServer) FindOrder(ctx context.Context, query *order.OrderQuery) (*base.PaginationResponse, error) {
	panic("implement me")
}

func (g gRPCServer) FindOrderItem(ctx context.Context, query *order.OrderItemQuery) (*base.PaginationResponse, error) {
	panic("implement me")
}

func NewGRPCServer(endpoints *endpoint.Endpoints, l *log.Logger) order.OrderServiceServer {
	options := []grpc.ServerOption{
		grpc.ServerErrorHandler(transport.NewLogErrorHandler(l)),
	}

	_ = options
	s := &gRPCServer{}
	s.CreateOrderHandler = grpc.NewServer(
		endpoints.CreateOrderHandlerEndpoint,
		transport2.DecodeGRPCRequest(&cqe.CreateOrderCommand{}),
		transport2.EncodeUnaryGRPCResponse(&order.Order{}),
		options...,
	)
	return s
}
