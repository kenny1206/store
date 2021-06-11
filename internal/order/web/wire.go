//+build wireinject

package web

import (
	"github.com/google/wire"
	"store/internal/order/application/service"
	"store/internal/order/infrastructure/dao"
	repository2 "store/internal/order/infrastructure/repository"
	"store/internal/order/web/endpoint"
	"store/internal/order/web/transport"
	"store/library/app/infrastructure/sql"
	"store/library/config"
	"store/library/log"
)

func NewServer(c config.App, sc sql.Config, l *log.Logger, svr config.Server, enableTX bool) (*server, error) {
	panic(wire.Build(
		sql.NewDB,
		dao.New,
		repository2.New,
		//wire.Bind(new(repository.Repository), new(*repository2.Repository)),
		newProductService,
		newServiceOpts,
		service.New,
		service.NewProxy,
		wire.Bind(new(endpoint.Service), new(*service.ProxyService)),
		endpoint.New,
		transport.NewGRPCServer,
		wire.Struct(new(server), "*")))
}
