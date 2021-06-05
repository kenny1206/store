package transport

import (
	"context"
	"github.com/go-kit/kit/endpoint"
	"github.com/go-kit/kit/transport/grpc"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
	"net/http"
	"reflect"
	"store/protobuf/base"
	"store/library/app/application/dto"
	"store/library/app/domain/primitive"
)

// EncodeGRPCResponse covert empty to *base.Response
func EncodeGRPCResponse(_ context.Context, response interface{}) (interface{}, error) {
	if f, ok := response.(endpoint.Failer); ok && f.Failed() != nil {
		return ErrorResponse(f.Failed()), nil
	}
	return defaultResponse(), nil
}

// EncodeUnaryGRPCResponse covert unary data to *base.Response
// the count of f must be 0 or 1, use ... here for optional
func EncodeUnaryGRPCResponse(fun ...func(v interface{}) (proto.Message, error)) grpc.EncodeResponseFunc {
	return func(_ context.Context, response interface{}) (interface{}, error) {
		if f, ok := response.(endpoint.Failer); ok && f.Failed() != nil {
			return ErrorResponse(f.Failed()), nil
		}
		if len(fun) == 0 || fun[0] == nil {
			m, ok := response.(proto.Message)
			if !ok {
				return ErrorResponse(primitive.NewOutgoingError(http.StatusInternalServerError, "invalid response")), nil
			}
			return resultEncode(nil, m), nil
		}
		m, err := fun[0](response)
		return resultEncode(err, m), nil
	}
}

// EncodePaginationGRPCResponse covert data list to *base.PaginationResponse
// the count of f must be 0 or 1, use ... here for optional
func EncodePaginationGRPCResponse(fun ...func(v interface{}) (proto.Message, error)) grpc.EncodeResponseFunc {
	return func(_ context.Context, response interface{}) (interface{}, error) {
		if f, ok := response.(endpoint.Failer); ok && f.Failed() != nil {
			return paginationEncode(f.Failed(), 0, nil), nil
		}

		resp, ok := response.(*dto.Pagination)
		if !ok {
			return errorPaginationResponse(primitive.NewOutgoingError(http.StatusInternalServerError, "invalid response")), nil
		}

		if err := resp.Verify(); err != nil {
			return paginationEncode(err, 0, nil), nil
		}

		v := reflect.ValueOf(resp.Data)
		pms := make([]proto.Message, 0, v.Len())
		for i := 0; i < v.Len(); i++ {
			idx := v.Index(i)
			item := idx.Interface()
			if len(fun) == 0 || fun[0] == nil {
				m, ok := item.(proto.Message)
				if !ok {
					return errorPaginationResponse(primitive.NewOutgoingError(http.StatusInternalServerError, "invalid response")), nil
				}
				pms = append(pms, m)
				continue
			}
			m, err := fun[0](item)
			if err != nil {
				return errorPaginationResponse(primitive.NewOutgoingError(http.StatusInternalServerError, "invalid response")), nil
			}
			pms = append(pms, m)
		}
		return paginationEncode(nil, resp.Total, pms), nil
	}
}

func defaultResponse() *base.Response {
	r := &dto.Default
	return &base.Response{
		Code: r.Code,
		Msg:  r.Msg,
	}
}

func ErrorResponse(err error) *base.Response {
	r := dto.ResponseFromError(err)
	return &base.Response{
		Code: r.Code,
		Msg:  r.Msg,
	}
}

func errorPaginationResponse(err error) *base.PaginationResponse {
	r := dto.ResponseFromError(err)
	return &base.PaginationResponse{
		Code: r.Code,
		Msg:  r.Msg,
	}
}

func resultEncode(err error, data proto.Message) *base.Response {
	if err != nil {
		return ErrorResponse(err)
	}
	r := &dto.Default
	var a *anypb.Any
	a, err = anypb.New(data)
	if err != nil {
		return ErrorResponse(err)
	}

	return &base.Response{
		Code: r.Code,
		Msg:  r.Msg,
		Data: a,
	}
}

func paginationEncode(err error, total int32, data []proto.Message) *base.PaginationResponse {
	if err != nil {
		return errorPaginationResponse(err)
	}
	r := &dto.Default
	var as []*anypb.Any
	as = make([]*anypb.Any, 0, len(data))
	for _, v := range data {
		a, err := anypb.New(v)
		if err != nil {
			return errorPaginationResponse(err)
		}
		as = append(as, a)

	}

	return &base.PaginationResponse{
		Code:  r.Code,
		Msg:   r.Msg,
		Total: total,
		Data:  as,
	}
}
