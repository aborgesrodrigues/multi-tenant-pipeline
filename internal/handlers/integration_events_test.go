package handlers

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/aborgesrodrigues/multi-tenant-pipeline/internal/common"
	"github.com/aborgesrodrigues/multi-tenant-pipeline/internal/dao"
	"github.com/aborgesrodrigues/multi-tenant-pipeline/internal/service"
	"github.com/aborgesrodrigues/multi-tenant-pipeline/internal/utils"
	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func setupPostgresIntegrationDB(t *testing.T) *dao.DB {
	t.Helper()

	ctx := context.Background()

	pgContainer, err := postgres.Run(
		ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("events"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
	)
	if err != nil {
		t.Skipf("unable to start postgres testcontainer: %v", err)
	}
	t.Cleanup(func() {
		_ = pgContainer.Terminate(context.Background())
	})

	host, err := pgContainer.Host(ctx)
	assert.NoError(t, err)

	mappedPort, err := pgContainer.MappedPort(ctx, "5432/tcp")
	assert.NoError(t, err)

	t.Setenv("DB_HOST", host)
	t.Setenv("POSTGRES_USER", "postgres")
	t.Setenv("POSTGRES_PASSWORD", "postgres")
	t.Setenv("POSTGRES_DB", "events")
	t.Setenv("POSTGRES_PORT", mappedPort.Port())

	db, err := dao.NewDB(utils.GetTestLogger())
	if err != nil {
		t.Fatalf("error creating DB: %v", err)
	}
	t.Cleanup(func() {
		_ = db.GetDB().Close()
	})

	if !assert.Eventually(t, func() bool {
		return db.Health(ctx) == nil
	}, 30*time.Second, 500*time.Millisecond) {
		t.Fatal("database did not become healthy in time")
	}

	return db
}

func TestIntegrationAddEventEndpoint(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	ctx := context.Background()
	db := setupPostgresIntegrationDB(t)

	sqlFile, err := os.ReadFile("../../dev/initial.sql")
	assert.NoError(t, err)

	for range 10 {
		_, err = db.GetDB().ExecContext(ctx, string(sqlFile))
		if err == nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	assert.NoError(t, err)

	service := service.NewMockService(utils.GetTestLogger(), db, &service.MockNDJSON{})

	handler := &Handler{
		logger:  utils.GetTestLogger(),
		service: service,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/events", handler.AddEvent)

	middlewareMux := utils.DurationMetricMiddleware(
		utils.RateLimitMiddleware(
			utils.NewTenantLimiter(1000, 2000),
			utils.CorrelationMiddleware(mux),
		),
	)

	t.Run("success_persists_event", func(t *testing.T) {
		event := utils.NewTestEvent(common.PageViewEventType)
		payload, err := json.Marshal(event)
		if err != nil {
			t.Fatalf("error marshalling event: %v", err)
		}

		req := httptest.NewRequest(http.MethodPost, "/v1/events", bytes.NewReader(payload))
		req.Header.Set("X-Tenant-ID", event.TenantID)
		req.Header.Set("X-Request-ID", "integration-request-id")
		recorder := httptest.NewRecorder()

		middlewareMux.ServeHTTP(recorder, req)

		assert.Equal(t, http.StatusOK, recorder.Code)

		var (
			storedEventID       string
			storedTenantID      string
			storedUserID        string
			storedSessionID     string
			storedEventType     string
			storedProperties    string
			storedOccurredAt    time.Time
			storedSchemaVersion string
			storedDeviceID      sql.NullString
			storedCorrelationID string
		)

		err = db.GetDB().QueryRowContext(
			ctx,
			`
			SELECT
				event_id,
				tenant_id,
				user_id,
				session_id,
				event_type,
				properties::text,
				ocurred_at,
				schema_version,
				device_id,
				correlation_id
			FROM public.event
			WHERE event_id = $1
			`,
			event.EventID,
		).Scan(
			&storedEventID,
			&storedTenantID,
			&storedUserID,
			&storedSessionID,
			&storedEventType,
			&storedProperties,
			&storedOccurredAt,
			&storedSchemaVersion,
			&storedDeviceID,
			&storedCorrelationID,
		)
		assert.NoError(t, err)

		assert.Equal(t, event.EventID.String(), storedEventID)
		assert.Equal(t, event.TenantID, storedTenantID)
		assert.Equal(t, event.UserID, storedUserID)
		assert.Equal(t, event.SessionID, storedSessionID)
		assert.Equal(t, string(event.EventType), storedEventType)
		assert.Equal(t, `{"source":"test"}`, storedProperties)
		assert.WithinDuration(t, event.OccurredAt.UTC(), storedOccurredAt.UTC(), time.Second)
		assert.Equal(t, string(common.V1SchemaType), storedSchemaVersion)
		assert.False(t, storedDeviceID.Valid)
		assert.Equal(t, "integration-request-id", storedCorrelationID)
	})

	t.Run("duplicate_event_id_returns_ok_and_keeps_single_row", func(t *testing.T) {
		event := utils.NewTestEvent(common.PageViewEventType)
		payload, err := json.Marshal(event)
		if err != nil {
			t.Fatalf("error marshalling event: %v", err)
		}

		firstReq := httptest.NewRequest(http.MethodPost, "/v1/events", bytes.NewReader(payload))
		firstReq.Header.Set("X-Tenant-ID", event.TenantID)
		firstReq.Header.Set("X-Request-ID", "duplicate-first")
		firstRecorder := httptest.NewRecorder()
		middlewareMux.ServeHTTP(firstRecorder, firstReq)

		secondReq := httptest.NewRequest(http.MethodPost, "/v1/events", bytes.NewReader(payload))
		secondReq.Header.Set("X-Tenant-ID", event.TenantID)
		secondReq.Header.Set("X-Request-ID", "duplicate-second")
		secondRecorder := httptest.NewRecorder()
		middlewareMux.ServeHTTP(secondRecorder, secondReq)

		assert.Equal(t, http.StatusOK, firstRecorder.Code)
		assert.Equal(t, http.StatusOK, secondRecorder.Code)

		var count int
		err = db.GetDB().QueryRowContext(
			ctx,
			`SELECT COUNT(*) FROM public.event WHERE event_id = $1`,
			event.EventID,
		).Scan(&count)

		assert.NoError(t, err)
		assert.Equal(t, 1, count)
	})
}
