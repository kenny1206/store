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

func WithRepository(repo repository.Repository) OptionFunc {
	return func(s *Service) error {
		s.repo = repo
		return nil
	}
}
