package dto

import (
	"net/http"
	"store/library/app/domain/primitive"
)

var Default = Response{
	Code: http.StatusOK,
	Msg:  MessageOK,
}

var DefaultError = Response{
	Code: http.StatusInternalServerError,
	Msg:  "server error",
}

type Response struct {
	Code int32  `json:"code"`
	Msg  string `json:"msg,omitempty"`
	Err  error  `json:"-"`
}

func ResponseFromError(err error) *Response {
	r := DefaultError
	if oe, ok := err.(primitive.OutgoingError); ok {
		r.Msg = oe.GetMessage()
		r.Code = oe.GetCode()
	}
	r.Err = err
	return &r
}

func (r *Response) OK() bool {
	return r.Code == http.StatusOK
}
