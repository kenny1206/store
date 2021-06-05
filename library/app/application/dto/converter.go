package dto

import (
	"encoding/json"
	"errors"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
	"net/http"
	"reflect"
	"store/protobuf/base"
	"store/library/app/domain/primitive"
)

// JsonConverter
// convert objects with json encode & json decode
// it can convert 2 objects with the same fields
func JsonConverter(e interface{}, d interface{}) error {
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	err = json.Unmarshal(b, d)
	return err
}

// ResponseDecode
// convert *any.Any to definite proto.Message
// it is a quick helper function for checking *base.Response and convert it to grpc object
func ResponseDecode(resp *base.Response, data proto.Message) (err error) {
	if resp.Code != http.StatusOK {
		return primitive.NewOutgoingError(resp.Code, resp.Msg)
	}
	return anypb.UnmarshalTo(resp.Data, data, proto.UnmarshalOptions{})
}

// PaginationResponseDecode
// convert []*any.Any to definite []proto.Message
// it is a quick helper function for checking *base.PaginationResponse and convert it to grpc object slice
func PaginationResponseDecode(resp *base.PaginationResponse, t proto.Message) (total int32, list []proto.Message, err error) {
	if resp.Code != http.StatusOK {
		return 0, nil, errors.New(resp.Msg)
	}
	for _, d := range resp.Data {
		item := reflect.New(reflect.Indirect(reflect.ValueOf(t)).Type()).Interface().(proto.Message)
		err = anypb.UnmarshalTo(d, item, proto.UnmarshalOptions{})
		if err != nil {
			return
		}
		list = append(list, item)
	}
	total = resp.Total
	return
}
