package web

import (
	"context"
	"github.com/grpc-ecosystem/grpc-gateway/runtime"
	"google.golang.org/grpc"
	config2 "store/config"
	"store/internal/order/application/service"
	"store/internal/order/domain/repository"
	"store/library/app/web"
	"store/library/config"
	"store/library/log"
	"store/protobuf/order"
)

type server struct {
	c          config.App
	l          *log.Logger
	gRPCServer order.OrderServiceServer
}

func New(c *config2.Config, l *log.Logger) (*server, error) {
	return NewServer(c.App, c.DB, l)
}

func (s *server) Run() error {
	return web.Exec(func(ctx context.Context, mux *runtime.ServeMux, endpoint string, opts []grpc.DialOption) error {
		return order.RegisterOrderServiceHandlerFromEndpoint(ctx, mux, endpoint, opts)
	}, func(srv *grpc.Server) {
		order.RegisterOrderServiceServer(srv, s.gRPCServer)
	}, s.l, s.c)
}

func newServiceOpts(repo repository.Repository, l *log.Logger) []service.OptionFunc {
	return []service.OptionFunc{
		service.WithRepository(repo), service.WithLogger(l),
	}
}
