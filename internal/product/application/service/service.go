package service

import (
	"store/internal/product/domain/repository"
	"store/internal/product/domain/service"
	"store/library/log"
)

type Service struct {
	l    *log.Logger
	repo repository.Repository
	ds   *service.Service
}

func New(opts ...OptionFunc) (*Service, error) {
	s := &Service{}
	for _, opt := range opts {
		if err := opt(s); err != nil {
			return nil, err
		}
	}

	ds, err := service.New(
		service.WithLogger(s.l),
		service.WithRepository(s.repo),
	)
	if err != nil {
		return nil, err
	}
	s.ds = ds

	return s, nil
}
