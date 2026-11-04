package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/aborgesrodrigues/multi-tenant-pipeline/internal/common"
	"github.com/lib/pq"
)

var ErrDuplicatedEvent = errors.New("error inserting duplicated event")

type DB struct {
	logger *slog.Logger
	db     *sql.DB
}

type DBInterface interface {
	Health(ctx context.Context) error
	AddEvent(ctx context.Context, event *common.Event) error
	Close(ctx context.Context) error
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

func (d *DB) AddEvent(ctx context.Context, event *common.Event) error {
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
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" { // 23505 related to duplicated event
			return ErrDuplicatedEvent
		}

		return fmt.Errorf("error executing DB.AddEvent insert query: %w", err)
	}

	return nil
}

func (d *DB) Close(ctx context.Context) error {
	<-ctx.Done()

	d.logger.Info("Closing database")

	// shutdown cancelled/timed out externally
	return d.db.Close()
}

func (d *DB) GetDB() *sql.DB {
	return d.db
}
