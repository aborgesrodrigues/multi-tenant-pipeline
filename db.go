package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

type DB struct {
	logger *slog.Logger
	db     *sql.DB
}

type DBInterface interface {
	Health(ctx context.Context) error
	HasEventLast24h(ctx context.Context, eventID uuid.UUID) (*bool, error)
	AddEvent(ctx context.Context, event *Event) error
	Close() error
}

func NewDB(logger *slog.Logger) (*DB, error) {
	connString := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		os.Getenv("DB_HOST"),
		os.Getenv("POSTGRES_USER"),
		os.Getenv("POSTGRES_PASSWORD"), // TODO: password must be from a secret manager
		os.Getenv("POSTGRES_DB"),
		os.Getenv("POSTGRES_PORT"),
		"disable", // for production it should be confifured properly
	)
	db, err := sql.Open("postgres", connString)
	if err != nil {
		return nil, fmt.Errorf("error connecting to database: %w", err)
	}

	return &DB{
		logger: logger,
		db:     db,
	}, nil
}

func (d *DB) Health(ctx context.Context) error {
	if err := d.db.PingContext(ctx); err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	return nil
}

func (d *DB) HasEventLast24h(ctx context.Context, eventID uuid.UUID) (*bool, error) {
	twentyFourHoursAgo := time.Now().Add(-24 * time.Hour)

	var exists bool
	err := d.db.QueryRowContext(
		ctx,
		`	
			SELECT EXISTS(
				SELECT 1
				FROM public.event
				WHERE event_id = $1
					AND ocurred_at > $2	
			)`,
		eventID, twentyFourHoursAgo,
	).Scan(&exists)

	if err != nil {
		return nil, fmt.Errorf("error when checking for event in DB.GetEventLast24h query: %w", err)
	}

	return &exists, nil
}

func (d *DB) AddEvent(ctx context.Context, event *Event) error {
	_, err := d.db.ExecContext(
		ctx,
		`	
			INSERT INTO public.event(event_id, tenant_id, user_id, session_id, event_type, properties, ocurred_at, schema_version, device_id, correlation_id)
        	VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		`,
		event.EventID, event.TenantID, event.UserID, event.SessionID, event.EventType,
		event.Properties, event.OccurredAt, event.SchemaVersion, event.DeviceID, event.CorrelationID,
	)

	if err != nil {
		return fmt.Errorf("error executing DB.AddEvent insert query: %w", err)
	}

	return nil
}

func (d *DB) Close() error {
	d.logger.Info("Closing database")
	return d.db.Close()
}
