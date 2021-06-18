package dto

import (
	"google.golang.org/protobuf/proto"
	"reflect"
	"store/library/app/application/cqe"
	"store/protobuf/base"
	"testing"
)

func TestPaginationAssemble(t *testing.T) {
	type args struct {
		t    proto.Message
		data interface{}
	}
	var data = []*cqe.Pagination{
		{
			PageSize: 10,
			Page:     1,
		},
		{
			PageSize: 10,
			Page:     2,
		},
	}
	tests := []struct {
		name    string
		args    args
		want    *Pagination
		wantErr bool
	}{
		{
			name: "default",
			args: args{
				t:    &base.PaginationRequest{},
				data: &data,
			},
			want: &Pagination{
				Data: []proto.Message{
					&base.PaginationRequest{
						Page:     1,
						PageSize: 10,
					},
					&base.PaginationRequest{
						Page:     2,
						PageSize: 10,
					},
				},
				Total: 2,
			},
		},
		{
			name: "slice ptr",
			args: args{
				t:    &base.PaginationRequest{},
				data: data,
			},
			want: &Pagination{
				Data: []proto.Message{
					&base.PaginationRequest{
						Page:     1,
						PageSize: 10,
					},
					&base.PaginationRequest{
						Page:     2,
						PageSize: 10,
					},
				},
				Total: 2,
			},
		},
		{
			name: "not slice",
			args: args{
				t:    &base.PaginationRequest{},
				data: data[0],
			},
			want:    nil,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := PaginationAssemble(tt.args.t, tt.args.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("PaginationAssemble() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("PaginationAssemble() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUnaryAssemble(t *testing.T) {
	type args struct {
		t proto.Message
		v interface{}
	}
	tests := []struct {
		name    string
		args    args
		want    proto.Message
		wantErr bool
	}{
		{
			name: "Success",
			args: args{
				t: &base.PaginationRequest{},
				v: &cqe.Pagination{
					PageSize: 10,
					Page:     1,
				},
			},
			want: &base.PaginationRequest{
				Page:     1,
				PageSize: 10,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := UnaryAssemble(tt.args.t, tt.args.v)
			if (err != nil) != tt.wantErr {
				t.Errorf("UnaryAssemble() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(tt.args.t, tt.want) {
				t.Errorf("UnaryAssemble() got = %v, want %v", tt.args.t, tt.want)
			}
		})
	}
}
