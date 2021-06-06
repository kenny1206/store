package service

import (
	"store/internal/order/domain/repository"
	"store/library/log"
	"store/protobuf/product"
)

type OptionFunc func(s *Service) error

func WithLogger(l *log.Logger) OptionFunc {
	return func(s *Service) error {
		s.l = l
		return nil
	}
}

func WithRepository(repo repository.Repository) OptionFunc {
	return func(s *Service) error {
		s.repo = repo
		return nil
	}
}

func WithProductService(svc product.ProductServiceClient) OptionFunc {
	return func(s *Service) error {
		s.ps = svc
		return nil
	}
}
