//+build wireinject

package web

import (
	"github.com/google/wire"
	"store/internal/product/application/service"
	"store/internal/product/domain/repository"
	"store/internal/product/infrastructure/dao"
	repository2 "store/internal/product/infrastructure/repository"
	"store/internal/product/web/endpoint"
	"store/internal/product/web/transport"
	"store/library/app/infrastructure/sql"
	"store/library/config"
	"store/library/log"
)

func NewServer(c config.App, sc sql.Config, l *log.Logger) (*server, error) {
	panic(wire.Build(
		sql.NewDB,
		dao.New,
		repository2.New,
		wire.Bind(new(repository.Repository), new(*repository2.Repository)),
		newServiceOpts,
		service.New,
		wire.Bind(new(endpoint.Service), new(*service.Service)),
		endpoint.New,
		transport.NewGRPCServer,
		wire.Struct(new(server), "*")))
}
