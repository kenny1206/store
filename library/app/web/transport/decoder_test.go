package transport

import (
	"context"
	"reflect"
	"store/library/app/application/cqe"
	"store/protobuf/base"
	"testing"
)

func TestJsonDecodeGRPCRequest(t *testing.T) {
	type args struct {
		r  interface{}
		tr interface{}
	}

	tests := []struct {
		name    string
		args    args
		want    interface{}
		wantErr bool
	}{
		{
			name: "success",
			args: args{
				r:  cqe.Pagination{},
				tr: &base.PaginationRequest{
					Page: 1,
					PageSize: 10,
				},
			},
			want: &cqe.Pagination{
				PageSize: 10,
				Page:     1,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DecodeGRPCRequest(tt.args.r)(context.TODO(), tt.args.tr)
			if (err != nil) != tt.wantErr {
				t.Errorf("EncodeUnaryGRPCResponse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("EncodeUnaryGRPCResponse() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
