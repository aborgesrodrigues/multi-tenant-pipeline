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
	AddEvent(ctx context.Context, event *Event) error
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

func (s *Service) AddEvent(ctx context.Context, event *Event) error {
	// search for same event_id for the last 24h
	hasEventLast24h, err := s.db.HasEventLast24h(ctx, event.EventID)
	if err != nil {
		return fmt.Errorf("error checking event_id in the last 24 hours: %v", err)
	}

	if *hasEventLast24h {
		// TODO add metric
		s.logger.WarnContext(ctx, "Duplicated event_id", "event_id", event.EventID)
		return nil
	}

	// set schema version if not passed
	if event.SchemaVersion == "" {
		event.SchemaVersion = v1SchemaType
	}

	if err := s.db.AddEvent(ctx, event); err != nil {
		return fmt.Errorf("error in svc.AddEvent: %v", err)
	}

	// TODO: add saving NDJSON files

	return nil
}
