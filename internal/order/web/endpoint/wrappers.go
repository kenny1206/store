package endpoint

import (
	"github.com/go-kit/kit/endpoint"
	"store/library/app/web/endpoint/wrappers"
)

func (e *Endpoints) InitWrappers() *wrappers.Wrappers {
	w := wrappers.New(e)
	w.Register("", CreateOrderEndpointWrapper)
	return w
}

func CreateOrderEndpointWrapper(e interface{}, m endpoint.Middleware) {
	end, ok := e.(*Endpoints)
	if !ok {
		return
	}
	end.CreateOrderHandlerEndpoint = m(end.CreateOrderHandlerEndpoint)
}
