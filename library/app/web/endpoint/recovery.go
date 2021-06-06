package endpoint

import (
	"context"
	"github.com/go-kit/kit/endpoint"
	"go.uber.org/zap"
	"store/library/app/domain/primitive"
	"store/library/log"
)

func Recovery(l *log.Logger) endpoint.Middleware {
	return func(next endpoint.Endpoint) endpoint.Endpoint {
		return func(ctx context.Context, request interface{}) (response interface{}, err error) {
			defer func() {
				if err != nil {
					l.Error("error occurred", zap.Error(err))
				}
				if r := recover(); r != nil {
					l.Error("panic occurred", zap.Any("reason", r))
					err = primitive.ErrServerError
				}
			}()
			return next(ctx, request)
		}
	}
}
