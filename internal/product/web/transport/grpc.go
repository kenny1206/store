package transport

import (
	"context"
	"github.com/go-kit/kit/transport"
	"github.com/go-kit/kit/transport/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"store/internal/product/web/endpoint"
	"store/library/log"
	"store/protobuf/base"
	"store/protobuf/product"
)

type gRPCServer struct {
}

func (g gRPCServer) CreateProduct(ctx context.Context, command *product.CreateProductCommand) (*base.Response, error) {
	panic("implement me")
}

func (g gRPCServer) UpdateProduct(ctx context.Context, command *product.UpdateProductCommand) (*base.Response, error) {
	panic("implement me")
}

func (g gRPCServer) DeleteProduct(ctx context.Context, command *product.DeleteProductCommand) (*base.Response, error) {
	panic("implement me")
}

func (g gRPCServer) FindProduct(ctx context.Context, query *product.ProductQuery) (*base.PaginationResponse, error) {
	panic("implement me")
}

func (g gRPCServer) Ping(ctx context.Context, empty *emptypb.Empty) (*base.Response, error) {
	panic("implement me")
}

func NewGRPCServer(endpoints *endpoint.Endpoints, l *log.Logger) product.ProductServiceServer {
	options := []grpc.ServerOption{
		grpc.ServerErrorHandler(transport.NewLogErrorHandler(l)),
	}

	_ = options
	s := &gRPCServer{}
	return s
}
