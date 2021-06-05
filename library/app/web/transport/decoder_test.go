package transport

import (
	"context"
	"reflect"
	"store/library/app/application/cqe"
	"store/library/app/application/dto"
	"testing"
)

func TestJsonDecodeGRPCRequest(t *testing.T) {
	type args struct {
		r  interface{}
		tr interface{}
	}

	r := &cqe.Pagination{
		Page:     1,
		PageSize: 10,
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
				r:  r,
				tr: &dto.Pagination{},
			},
			want: &cqe.Pagination{
				PageSize: 10,
				Page:     1,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := JsonDecodeGRPCRequest(tt.args.tr)(context.TODO(), tt.args.r)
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
