package main

import (
	"context"
	"fmt"
	"log/slog"
)

type Service struct {
	logger *slog.Logger
	db     DBInterface
}

type SVCInterface interface {
	Health(ctx context.Context) error
}

func NewService(logger *slog.Logger) (*Service, error) {
	db, err := NewDB(logger)

	if err != nil {
		return nil, fmt.Errorf("error instantiating DB: %v", err)
	}

	return &Service{
		logger: logger,
		db:     db,
	}, nil
}

func (s *Service) Health(ctx context.Context) error {
	return s.db.Health(ctx)
}
