package endpoint

import (
	"context"
	"github.com/go-kit/kit/endpoint"
	"store/internal/order/application/cqe"
	endpoint2 "store/library/app/web/endpoint"
	"store/library/app/web/endpoint/wrappers"
	"store/library/log"
)

type Endpoints struct {
	CreateOrderHandlerEndpoint endpoint.Endpoint
}

func New(s Service, l *log.Logger) (*Endpoints, error) {
	e := &Endpoints{}
	e.CreateOrderHandlerEndpoint = endpoint2.MakeEndpoint(func(ctx context.Context, i interface{}) (interface{}, error) {
		req := i.(*cqe.CreateOrderCommand)
		return s.CreateOrder(ctx, req)
	})
	w := wrappers.New(e)
	w.WrapAll(endpoint2.LoggingMiddleware(l), endpoint2.RequestFilter(endpoint2.XIDField), endpoint2.Recovery(l))
	return e, nil
}
