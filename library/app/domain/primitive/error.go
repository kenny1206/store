package primitive

import (
	"github.com/pkg/errors"
	"net/http"
)

var (
	ErrBadRequest = &outgoingError{
		err:  errors.New("bad request"),
		code: http.StatusBadRequest,
	}
	ErrServerError = &outgoingError{
		err:  errors.New("server error"),
		code: http.StatusInternalServerError,
	}
)

type OutgoingError interface {
	error
	GetCode() int32
	GetMessage() string
}

type outgoingError struct {
	err  error
	code int32
	msg  string
}

func NewServerError(msg string) error {
	err := errors.New(msg)
	outgoingError := &outgoingError{
		err:  err,
		code: http.StatusInternalServerError,
	}
	return outgoingError
}

func NewBadRequest(msg string) error {
	err := errors.New(msg)
	outgoingError := &outgoingError{
		err:  err,
		code: http.StatusBadRequest,
	}
	return outgoingError
}

func NewOutgoingError(code int32, msg string, errs ...error) error {
	var err error
	if errs != nil {
		err = errs[0]
	} else {
		err = errors.New(msg)
	}
	err = errors.WithStack(err)
	oe := &outgoingError{
		err:  err,
		code: code,
		msg:  msg,
	}
	return oe
}

func (oe *outgoingError) Error() string {
	if oe.msg == "" {
		return oe.err.Error()
	}
	return oe.msg + ":" + oe.err.Error()
}

func (oe *outgoingError) GetCode() int32 {
	return oe.code
}

func (oe *outgoingError) GetMessage() string {
	if oe.msg == "" {
		return oe.Error()
	}
	return oe.msg
}
