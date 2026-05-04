package main

import (
	"context"
	"fmt"
	"log/slog"

	"golang.org/x/sync/errgroup"
)

type Service struct {
	logger *slog.Logger
	db     DBInterface
	ndjson NDJSONInterface
}

type SVCInterface interface {
	Health(ctx context.Context) error
	AddEvent(ctx context.Context, event *Event) error
	Shutdown(ctx context.Context) error
}

func NewService(logger *slog.Logger) (*Service, error) {
	db, err := NewDB(logger)

	if err != nil {
		return nil, fmt.Errorf("error instantiating DB: %w", err)
	}

	return &Service{
		logger: logger,
		db:     db,
		ndjson: NewNDJSON(logger),
	}, nil
}

func (s *Service) Health(ctx context.Context) error {
	return s.db.Health(ctx)
}

func (s *Service) AddEvent(ctx context.Context, event *Event) error {
	correlationID := ctx.Value(correlationIDKey)

	// search for same event_id for the last 24h
	hasEventLast24h, err := s.db.HasEventLast24h(ctx, event.EventID)
	if err != nil {
		return fmt.Errorf("error checking event_id in the last 24 hours: %w", err)
	}

	if *hasEventLast24h {
		//add metric
		DroppedDuplicates.WithLabelValues(event.TenantID).Inc()

		s.logger.WarnContext(ctx, "Duplicated event_id", correlationIDKey, correlationID, "event_id", event.EventID)
		return nil
	}

	event.CorrelationID = correlationID.(string)

	// set schema version if not passed
	if event.SchemaVersion == "" {
		event.SchemaVersion = v1SchemaType
	}

	// save event
	var g errgroup.Group

	g.Go(func() error {
		if err := s.db.AddEvent(ctx, event); err != nil {
			return fmt.Errorf("error calling db.AddEvent: %w", err)
		}

		return nil
	})

	// TODO: add saving NDJSON files
	g.Go(func() error {
		// if context is closed should handle flushing the data to the files
		s.ndjson.AddEvent(event)
		return nil
	})

	// wait for goroutines to finish
	if err := g.Wait(); err != nil {
		return fmt.Errorf("Error saving events %w", err)
	}

	return nil
}

func (s *Service) Shutdown(ctx context.Context) error {
	var g errgroup.Group
	g.Go(func() error {
		if err := s.db.Close(); err != nil {
			return fmt.Errorf("error closing db: %w", err)
		}

		return nil
	})

	// TODO: add saving NDJSON files
	g.Go(func() error {
		if err := s.ndjson.Close(ctx); err != nil {
			return fmt.Errorf("error closing ndjson: %w", err)
		}

		return nil
	})

	// wait for goroutines to finish
	if err := g.Wait(); err != nil {
		return fmt.Errorf("Error saving events %w", err)
	}

	return nil
}
