package transport

import (
	"context"
	"github.com/go-kit/kit/transport"
	"github.com/go-kit/kit/transport/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"net/http"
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

func (g gRPCServer) Ping(ctx context.Context, empty *emptypb.Empty) (*base.Response, error) {
	_ = ctx
	return &base.Response{
		Code: http.StatusOK,
		Msg:  "Pong",
	}, nil
}

func (g gRPCServer) CreateOrder(ctx context.Context, command *order.CreateOrderCommand) (*base.Response, error) {
	_, resp, err := g.CreateOrderHandler.ServeGRPC(ctx, command)
	if err != nil {
		return transport2.ErrorResponse(err), nil
	}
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
