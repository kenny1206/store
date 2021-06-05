package transport

import (
	"context"
	"github.com/go-kit/kit/transport/grpc"
	"reflect"
)

// JsonDecodeGRPCRequest covert dto to CQE
// f is and object of response
func JsonDecodeGRPCRequest(t interface{}) grpc.DecodeRequestFunc {
	return func(_ context.Context, request interface{}) (interface{}, error) {
		d := reflect.New(reflect.Indirect(reflect.ValueOf(t)).Type()).Interface()
		err := JsonCoder(request, d)
		return d, err
	}
}
