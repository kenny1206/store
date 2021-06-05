package web

import (
	"context"
	"encoding/json"
	"github.com/justinas/alice"
	"net"
	"net/http"
	"store/library/app/web/transport"

	grpc2 "github.com/go-kit/kit/transport/grpc"
	"github.com/grpc-ecosystem/grpc-gateway/runtime"
	"go.uber.org/zap"
	"google.golang.org/grpc"

	"store/library/app/signal"
	"store/library/config"
	"store/library/group"
	"store/library/log"
)

func protoErrorHandler(l *log.Logger) runtime.ProtoErrorHandlerFunc {
	return func(ctx context.Context, mux *runtime.ServeMux, mar runtime.Marshaler, writer http.ResponseWriter, request *http.Request, err error) {
		writer.WriteHeader(http.StatusOK)
		if err != nil {
			l.Error("proto error",
				zap.Error(err),
				zap.Any("url", request.URL),
				zap.Any("method", request.Method),
				zap.Any("body", request.Body),
				zap.Any("header", request.Header),
			)
			resp := transport.ErrorResponse(err)
			v, _ := json.Marshal(resp)
			_, _ = writer.Write(v)
		}
		return
	}
}

func Exec(
	handlerFromEndpoint func(ctx context.Context, mux *runtime.ServeMux, endpoint string, opts []grpc.DialOption) error,
	grpcServerHandler func(s *grpc.Server),
	l *log.Logger,
	c config.App,
	handlers ...alice.Constructor,
) error {
	g := group.New()

	sj := signal.New()
	var jobs []group.Job
	jobs = append(jobs, sj)

	if c.HTTPAddress != "" {
		listener, err := net.Listen("tcp", c.HTTPAddress)
		if err != nil {
			return err
		}

		ctx := context.Background()
		opts := []grpc.DialOption{grpc.WithInsecure()}

		gwMux := runtime.NewServeMux(runtime.WithProtoErrorHandler(protoErrorHandler(l)), runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{OrigName: true, EmitDefaults: true}))
		if err = handlerFromEndpoint(ctx, gwMux, c.GRPCAddress, opts); err != nil {
			return err
		}

		mux := http.NewServeMux()
		chain := alice.New(handlers...)
		mux.Handle("/", chain.Then(gwMux))

		j := group.NewQuickJob(func() error {
			l.Info("start http listener", zap.String("addr", c.HTTPAddress))
			return http.Serve(listener, mux)
		}, func(err error) {
			_ = listener.Close()
		})

		if err = g.Add(j); err != nil {
			return err
		}
	}

	{
		// The gRPC listener mounts the Go kit gRPC server we created.
		listener, err := net.Listen("tcp", c.GRPCAddress)
		if err != nil {
			return err
		}

		j := group.NewQuickJob(func() error {
			l.Info("start grpc listener", zap.String("addr", c.GRPCAddress))
			gs := grpc.NewServer(grpc.UnaryInterceptor(grpc2.Interceptor))
			grpcServerHandler(gs)
			return gs.Serve(listener)
		}, func(err error) {
			_ = listener.Close()
		})
		if err = g.Add(j); err != nil {
			return err
		}
	}
	return g.Run()
}
