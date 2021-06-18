package dto

import (
	"errors"
	"fmt"
	"reflect"
)

var MessageOK = "OK"

type Pagination struct {
	Data  interface{} `json:"data"`
	Total int         `json:"total"`
}

func (r *Pagination) Verify() error {
	if r.Data == nil {
		return nil
	}
	t := reflect.TypeOf(r.Data)
	if t.Kind() != reflect.Array && t.Kind() != reflect.Slice {
		return typeError(t)
	}
	return nil
}

func typeError(t reflect.Type) error {
	return errors.New(fmt.Sprintf("invalid data type:%s", t.String()))
}
