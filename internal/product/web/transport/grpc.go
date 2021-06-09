package transport

import (
	"context"
	"github.com/go-kit/kit/transport"
	"github.com/go-kit/kit/transport/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"net/http"
	"store/internal/product/application/cqe"
	"store/internal/product/web/endpoint"
	transport2 "store/library/app/web/transport"
	"store/library/log"
	"store/protobuf/base"
	"store/protobuf/product"
)

type gRPCServer struct {
	AllocateInventoryHandler grpc.Handler
}

func NewGRPCServer(endpoints *endpoint.Endpoints, l *log.Logger) product.ProductServiceServer {
	options := []grpc.ServerOption{
		grpc.ServerErrorHandler(transport.NewLogErrorHandler(l)),
	}

	s := &gRPCServer{}
	s.AllocateInventoryHandler = grpc.NewServer(
		endpoints.AllocateInventoryEndpoint,
		transport2.DecodeGRPCRequest(&cqe.AllocateInventoryCommand{}),
		transport2.EncodeGRPCResponse,
		options...,
	)
	return s
}

func (g *gRPCServer) AllocateInventory(ctx context.Context, command *product.InventoriesRequest) (*base.Response, error) {
	_, resp, err := g.AllocateInventoryHandler.ServeGRPC(ctx, command)
	if err != nil {
		return transport2.ErrorResponse(err), nil
	}
	return resp.(*base.Response), nil
}

func (g *gRPCServer) CreateProduct(ctx context.Context, command *product.CreateProductCommand) (*base.Response, error) {
	panic("implement me")
}

func (g *gRPCServer) UpdateProduct(ctx context.Context, command *product.UpdateProductCommand) (*base.Response, error) {
	panic("implement me")
}

func (g *gRPCServer) DeleteProduct(ctx context.Context, command *product.DeleteProductCommand) (*base.Response, error) {
	panic("implement me")
}

func (g *gRPCServer) FindProduct(ctx context.Context, query *product.ProductQuery) (*base.PaginationResponse, error) {
	panic("implement me")
}

func (g *gRPCServer) Ping(ctx context.Context, empty *emptypb.Empty) (*base.Response, error) {
	_ = ctx
	return &base.Response{
		Code: http.StatusOK,
		Msg:  "Pong",
	}, nil
}
