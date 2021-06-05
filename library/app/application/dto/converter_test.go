package dto

import (
	"fmt"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
	"net/http"
	"testing"
	"store/protobuf/base"
)

func TestJsonConverter(t *testing.T) {
	type args struct {
		e interface{}
		d interface{}
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "Success",
			args: args{
				e: &base.PaginationRequest{
					Page:     1,
					PageSize: 10,
				},
				d: &Pagination{},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := JsonConverter(tt.args.e, tt.args.d); (err != nil) != tt.wantErr {
				t.Log(tt.args.d)
				t.Errorf("JsonConverter() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestPaginationResponseDecode(t *testing.T) {
	type args struct {
		resp *base.PaginationResponse
		data proto.Message
	}

	r := &base.PaginationRequest{
		Page:     1,
		PageSize: 10,
	}

	a, _ := anypb.New(r)

	tests := []struct {
		name      string
		args      args
		wantTotal int32
		wantList  []proto.Message
		wantErr   bool
	}{
		{
			name: "Success",
			args: args{
				resp: &base.PaginationResponse{
					Code:  http.StatusOK,
					Msg:   MessageOK,
					Total: 2,
					Data:  []*anypb.Any{a, a},
				},
				data: &base.PaginationRequest{},
			},
			wantTotal: 2,
			wantList:  []proto.Message{r, r},
		},
		{
			name: "Error_Code",
			args: args{
				resp: &base.PaginationResponse{
					Code:  http.StatusBadRequest,
					Msg:   "Failed",
					Total: 0,
					Data:  nil,
				},
				data: &base.PaginationRequest{},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotTotal, gotList, err := PaginationResponseDecode(tt.args.resp, tt.args.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("PaginationResponseDecode() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if gotTotal != tt.wantTotal {
				t.Errorf("PaginationResponseDecode() gotTotal = %v, want %v", gotTotal, tt.wantTotal)
			}
			if fmt.Sprintf("%v", gotList) != fmt.Sprintf("%v", tt.wantList) {
				t.Errorf("PaginationResponseDecode() gotList = %v, want %v", gotList, tt.wantList)
			}
		})
	}
}

func TestResponseDecode(t *testing.T) {
	type args struct {
		resp *base.Response
		data proto.Message
	}
	r := &base.PaginationRequest{
		Page:     1,
		PageSize: 10,
	}

	a, _ := anypb.New(r)
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "Success",
			args: args{
				resp: &base.Response{
					Code: http.StatusOK,
					Msg:  MessageOK,
					Data: a,
				},
				data: &base.PaginationRequest{},
			},
		},
		{
			name: "Error_Code",
			args: args{
				resp: &base.Response{
					Code: http.StatusBadRequest,
					Msg:  "Failed",
					Data: nil,
				},
				data: &base.PaginationRequest{},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ResponseDecode(tt.args.resp, tt.args.data); (err != nil) != tt.wantErr {
				t.Errorf("ResponseDecode() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
