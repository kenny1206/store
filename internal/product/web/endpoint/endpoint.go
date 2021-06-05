package endpoint

import (
	"store/library/log"
)

type Endpoints struct {
}

func New(s Service, l *log.Logger) (*Endpoints, error) {
	e := &Endpoints{}
	return e, nil
}
