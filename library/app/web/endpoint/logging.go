package endpoint

import (
	"context"
	"encoding/json"
	"github.com/go-kit/kit/endpoint"
	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"
	"go.uber.org/zap"
	"google.golang.org/grpc/metadata"
	"store/library/log"
	"time"
)

// LoggingMiddleware returns an endpoint middleware that logs the
// duration of each invocation, and the resulting error, if any.
func LoggingMiddleware(logger *log.Logger) endpoint.Middleware {
	return func(next endpoint.Endpoint) endpoint.Endpoint {
		return func(ctx context.Context, request interface{}) (response interface{}, err error) {
			// trace in server
			md, _ := metadata.FromIncomingContext(ctx)
			tracer := opentracing.GlobalTracer()
			spanCtx, _ := tracer.Extract(opentracing.HTTPHeaders, opentracing.HTTPHeadersCarrier(md))
			span := tracer.StartSpan("endpoint", ext.RPCServerOption(spanCtx))
			defer span.Finish()
			defer func(begin time.Time) {
				md, _ := metadata.FromIncomingContext(ctx)
				var fields = []zap.Field{
					zap.Int64("cost", int64(time.Since(begin))),
					zap.Any("req", request),
					zap.Any("md", md),
				}

				var rm map[string]interface{}
				b, err1 := json.Marshal(response)
				if err1 == nil {
					_ = json.Unmarshal(b, &rm)
				}
				if rm != nil {
					fields = append(fields, zap.Any("res", rm))
				}
				if err != nil {
					logger.Error("endpoint log",
						zap.Int64("cost", int64(time.Since(begin))),
						zap.Error(err),
						zap.Any("req", request),
						zap.Any("res", response),
					)
					ext.Error.Set(span, true)
					fields = append(fields, zap.Error(err))
					logger.Error("endpoint log", fields...)
				} else {
					logger.Info("endpoint log", fields...)
				}
			}(time.Now())
			return next(ctx, request)
		}
	}
}
