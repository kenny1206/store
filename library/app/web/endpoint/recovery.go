package endpoint

import (
	"context"
	"github.com/go-kit/kit/endpoint"
	"go.uber.org/zap"
	"google.golang.org/grpc/metadata"
	"store/library/app/domain/primitive"
	"store/library/log"
)

func Recovery(l *log.Logger) endpoint.Middleware {
	return func(next endpoint.Endpoint) endpoint.Endpoint {
		return func(ctx context.Context, request interface{}) (response interface{}, err error) {
			defer func() {
				if r := recover(); r != nil {
					md, _ := metadata.FromIncomingContext(ctx)
					l.Error("panic occurred", zap.Any("reason", r), zap.Any("md", md))
					err = primitive.ErrServerError
				}
			}()
			return next(ctx, request)
		}
	}
}
