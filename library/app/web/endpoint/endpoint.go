package endpoint

import (
	"context"
	"github.com/go-kit/kit/endpoint"
)

func MakeEndpoint(f func(context.Context, interface{}) (interface{}, error)) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return f(ctx, request)
	}
}
