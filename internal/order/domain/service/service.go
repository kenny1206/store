package service

import (
	"store/internal/product/domain/repository"
	"store/library/log"
)

type Service struct {
	l    *log.Logger
	repo repository.Repository
}

func New(opts ...OptionFunc) (*Service, error) {
	s := &Service{}
	for _, opt := range opts {
		if err := opt(s); err != nil {
			return nil, err
		}
	}
	return s, nil
}
