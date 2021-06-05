package service

import (
	"store/internal/product/domain/repository"
	"store/library/log"
)

type OptionFunc func(s *Service) error

func WithLogger(l *log.Logger) OptionFunc {
	return func(s *Service) error {
		s.l = l
		return nil
	}
}

func WithRepository(r repository.Repository) OptionFunc {
	return func(s *Service) error {
		s.repo = r
		return nil
	}
}

