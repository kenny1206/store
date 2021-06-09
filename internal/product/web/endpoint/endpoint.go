package endpoint

import (
	"context"
	"github.com/go-kit/kit/endpoint"
	"store/internal/product/application/cqe"
	endpoint2 "store/library/app/web/endpoint"
	"store/library/app/web/endpoint/wrappers"
	"store/library/log"
)

type Endpoints struct {
	AllocateInventoryEndpoint endpoint.Endpoint
}

func New(s Service, l *log.Logger) (*Endpoints, error) {
	e := &Endpoints{}
	e.AllocateInventoryEndpoint = endpoint2.MakeEndpoint(func(ctx context.Context, i interface{}) (interface{}, error) {
		req := i.(*cqe.AllocateInventoryCommand)
		return nil, s.AllocateInventory(ctx, req)
	})
	w := wrappers.New(e)
	w.WrapAll(endpoint2.LoggingMiddleware(l), endpoint2.RequestFilter(endpoint2.XIDField), endpoint2.Recovery(l))
	return e, nil
}
