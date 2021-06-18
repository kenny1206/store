package dto

import (
	"errors"
	"fmt"
	"google.golang.org/protobuf/proto"
	"reflect"
)

type BeforeAssemble interface {
	BeforeAssemble() error
}

func UnaryAssemble(t proto.Message, v interface{}) error {
	if vv, ok := v.(BeforeAssemble); ok {
		err := vv.BeforeAssemble()
		if err != nil {
			return err
		}
	}
	err := JsonConverter(v, t)
	return err
}

// PaginationAssemble assemble entity to *dto.Pagination
// argument data must be a slice
func PaginationAssemble(t proto.Message, data interface{}) (*Pagination, error) {
	v := reflect.Indirect(reflect.ValueOf(data))
	if v.Kind() != reflect.Slice {
		return nil, errors.New(fmt.Sprintf("data must be a slice, current:%v", v.Type()))
	}
	count := v.Len()
	list := make([]proto.Message, 0, count)
	for i := 0; i < v.Len(); i++ {
		idx := v.Index(i).Interface()
		if vv, ok := idx.(BeforeAssemble); ok {
			err := vv.BeforeAssemble()
			if err != nil {
				return nil, err
			}
		}
		item := reflect.New(reflect.TypeOf(t).Elem()).Interface().(proto.Message)
		err := JsonConverter(idx, item)
		if err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return &Pagination{
		Data:  list,
		Total: count,
	}, nil
}
