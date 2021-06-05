package transport

import (
	"context"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
	"net/http"
	"reflect"
	"store/library/app/application/cqe"
	"store/library/app/application/dto"
	"store/library/app/domain/primitive"
	"store/protobuf/base"
	"testing"
)

func TestEncodePaginationResponse(t *testing.T) {
	type args struct {
		r interface{}
		f func(v interface{}) (proto.Message, error)
	}

	r := &base.PaginationRequest{
		Page:     1,
		PageSize: 10,
	}

	a, _ := anypb.New(r)

	data := []*anypb.Any{a}
	tests := []struct {
		name    string
		args    args
		want    *base.PaginationResponse
		wantErr bool
	}{
		{
			name: "empty_function",
			args: args{
				r: &dto.Pagination{
					Total: 1,
					Data:  []*base.PaginationRequest{r},
				},
			},
			want: &base.PaginationResponse{
				Code:  http.StatusOK,
				Msg:   dto.MessageOK,
				Total: 1,
				Data:  data,
			},
		},
		{
			name: "empty_function_failed",
			args: args{
				r: &dto.Pagination{
					Total: 1,
					Data: []*cqe.Pagination{
						{
							PageSize: 10,
							Page:     1,
						},
					},
				},
			},
			want: errorPaginationResponse(primitive.ErrServerError),
		},
		{
			name: "JsonCoder",
			args: args{
				r: &dto.Pagination{
					Total: 1,
					Data: []*cqe.Pagination{
						{
							PageSize: 10,
							Page:     1,
						},
					},
				},
				f: func(v interface{}) (proto.Message, error) {
					var d base.PaginationRequest
					err := JsonCoder(v, &d)
					return &d, err
				},
			},
			want: &base.PaginationResponse{
				Code:  http.StatusOK,
				Msg:   dto.MessageOK,
				Total: 1,
				Data:  data,
			},
		},
		{
			name: "error_function",
			args: args{
				r: cqe.Pagination{
					PageSize: 10,
					Page:     1,
				},
				f: func(v interface{}) (proto.Message, error) {
					return nil, primitive.ErrServerError
				},
			},
			want: &base.PaginationResponse{
				Code: http.StatusInternalServerError,
				Msg:  primitive.ErrServerError.Error(),
				Data: nil,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := EncodePaginationGRPCResponse(tt.args.f)(context.TODO(), tt.args.r)
			if (err != nil) != tt.wantErr {
				t.Errorf("EncodePaginationResponse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("EncodePaginationResponse() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEncodeGRPCResponse(t *testing.T) {
	type args struct {
		in0      context.Context
		response interface{}
	}
	tests := []struct {
		name    string
		args    args
		want    interface{}
		wantErr bool
	}{
		{
			name: "Success",
			args: args{
				in0:      context.TODO(),
				response: nil,
			},
			want: &base.Response{
				Code: http.StatusOK,
				Msg:  dto.MessageOK,
				Data: nil,
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := EncodeGRPCResponse(tt.args.in0, tt.args.response)
			if (err != nil) != tt.wantErr {
				t.Errorf("EncodeGRPCResponse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("EncodeGRPCResponse() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEncodeUnaryGRPCResponse(t *testing.T) {
	type args struct {
		r interface{}
		f func(v interface{}) (proto.Message, error)
	}

	r := &base.PaginationRequest{
		Page:     1,
		PageSize: 10,
	}

	a, _ := anypb.New(r) //ptypes.MarshalAny(r)

	tests := []struct {
		name    string
		args    args
		want    *base.Response
		wantErr bool
	}{
		{
			name: "empty_function",
			args: args{
				r: r,
			},
			want: &base.Response{
				Code: http.StatusOK,
				Msg:  dto.MessageOK,
				Data: a,
			},
		},
		{
			name: "empty_function_failed",
			args: args{
				r: &dto.Pagination{
					Total: 1,
					Data: cqe.Pagination{
						PageSize: 10,
						Page:     1,
					},
				},
			},
			want: &base.Response{
				Code: http.StatusInternalServerError,
				Msg:  primitive.ErrServerError.Error(),
				Data: nil,
			},
		},
		{
			name: "JsonCoder",
			args: args{
				r: cqe.Pagination{
					PageSize: 10,
					Page:     1,
				},
				f: func(v interface{}) (proto.Message, error) {
					var d base.PaginationRequest
					err := JsonCoder(v, &d)
					return &d, err
				},
			},
			want: &base.Response{
				Code: http.StatusOK,
				Msg:  dto.MessageOK,
				Data: a,
			},
		},
		{
			name: "error_function",
			args: args{
				r: cqe.Pagination{
					PageSize: 10,
					Page:     1,
				},
				f: func(v interface{}) (proto.Message, error) {
					err := JsonCoder(v, dto.Pagination{})
					return nil, err
				},
			},
			want: &base.Response{
				Code: http.StatusBadRequest,
				Msg:  "json: Unmarshal(non-pointer model.Pagination)",
				Data: nil,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := EncodeUnaryGRPCResponse(tt.args.f)(context.TODO(), tt.args.r)
			if (err != nil) != tt.wantErr {
				t.Errorf("EncodeUnaryGRPCResponse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("EncodeUnaryGRPCResponse() = %v, want %v", got, tt.want)
			}
		})
	}
}
