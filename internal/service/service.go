package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/aborgesrodrigues/multi-tenant-pipeline/internal/common"
	db "github.com/aborgesrodrigues/multi-tenant-pipeline/internal/dao"
	"github.com/aborgesrodrigues/multi-tenant-pipeline/internal/utils"
	"golang.org/x/sync/errgroup"
)

type Service struct {
	logger *slog.Logger
	db     db.DBInterface
	ndjson NDJSONInterface
}

type SVCInterface interface {
	Health(ctx context.Context) error
	AddEvent(ctx context.Context, event *common.Event) error
	Shutdown(ctx context.Context) error
}

func NewService(logger *slog.Logger) (*Service, error) {
	db, err := db.NewDB(logger)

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

func (s *Service) AddEvent(ctx context.Context, event *common.Event) error {
	correlationID := ctx.Value(utils.CorrelationIDKey)

	event.CorrelationID = correlationID.(string)

	// set schema version if not passed
	if event.SchemaVersion == "" {
		event.SchemaVersion = common.V1SchemaType
	}

	// save event
	var g errgroup.Group

	g.Go(func() error {
		if err := s.db.AddEvent(ctx, event); err != nil {
			// if duplicated increment metric
			if errors.Is(err, db.ErrDuplicatedEvent) {
				s.logger.WarnContext(ctx, "Duplicated event_id", utils.CorrelationIDKey, correlationID, "event_id", event.EventID)

				utils.DroppedDuplicates.WithLabelValues(event.TenantID).Inc()

				return nil
			}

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
		if err := s.db.Close(ctx); err != nil {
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
