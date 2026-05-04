package main

import (
	"context"
	"errors"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
)

func TestServiceHealth(t *testing.T) {
	tests := map[string]struct {
		dbError  error
		expected error
	}{
		"success": {
			dbError:  nil,
			expected: nil,
		},
		"database is down": {
			dbError:  errors.New("database is down"),
			expected: errors.New("database is down"),
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			service := &Service{
				logger: testLogger(),
				db: &mockDB{
					healthErr: tt.dbError,
				},
			}

			gotErr := service.Health(context.Background())

			assert.Equal(t, gotErr, tt.expected)
		})
	}
}

func TestServiceAddEvent(t *testing.T) {
	ctx := context.WithValue(context.Background(), correlationIDKey, "some_key")
	t.Run("sucess", func(t *testing.T) {
		ndjson := &mockNDJSON{}
		db := &mockDB{
			hasEventLast24hErr: nil,
		}

		service := &Service{
			logger: testLogger(),
			db:     db,
			ndjson: ndjson,
		}

		event := newTestEvent(pageViewEventType)
		err := service.AddEvent(ctx, &event)

		assert.NoError(t, err)
		assert.Equal(t, 1, ndjson.addEventCalls)
		assert.Equal(t, 1, db.addEventCalls)
	})

	t.Run("fail_duplicate", func(t *testing.T) {
		ndjson := &mockNDJSON{}
		db := &mockDB{
			hasEventLast24hErr: errors.New("query failed"),
		}

		service := &Service{
			logger: testLogger(),
			db:     db,
			ndjson: ndjson,
		}

		event := newTestEvent(pageViewEventType)
		err := service.AddEvent(context.Background(), &event)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "error checking event_id in the last 24 hours")
		assert.Equal(t, 0, ndjson.addEventCalls)
		assert.Equal(t, 0, db.addEventCalls)
	})

	t.Run("success_skips_duplicates", func(t *testing.T) {
		resetMetrics()

		db := &mockDB{
			hasEventLast24h: true,
		}
		ndjson := &mockNDJSON{}
		service := &Service{
			logger: testLogger(),
			db:     db,
			ndjson: ndjson,
		}
		event := newTestEvent(pageViewEventType)

		err := service.AddEvent(ctx, &event)

		assert.NoError(t, err)
		assert.Equal(t, 0, db.addEventCalls)
		assert.Equal(t, 0, ndjson.addEventCalls)
		assert.Equal(t, testutil.ToFloat64(DroppedDuplicates.WithLabelValues(event.TenantID)), 1.0)
	})

	t.Run("success_missing_schema_version", func(t *testing.T) {
		db := &mockDB{
			hasEventLast24h: false,
		}
		ndjson := &mockNDJSON{}
		service := &Service{
			logger: testLogger(),
			db:     db,
			ndjson: ndjson,
		}
		event := newTestEvent(pageViewEventType)

		err := service.AddEvent(ctx, &event)

		assert.NoError(t, err)
		assert.Equal(t, db.addEventCalls, 1)
		assert.Equal(t, 1, ndjson.addEventCalls)
		assert.Equal(t, "some_key", ndjson.lastAddEventArgument.CorrelationID)
		assert.Equal(t, db.lastAddEventArgument.SchemaVersion, v1SchemaType)
		assert.Equal(t, ndjson.lastAddEventArgument.SchemaVersion, v1SchemaType)
	})

	t.Run("fail_db_insert", func(t *testing.T) {
		ndjson := &mockNDJSON{}
		service := &Service{
			logger: testLogger(),
			db: &mockDB{
				hasEventLast24h: false,
				addEventErr:     errors.New("insert failed"),
			},
			ndjson: ndjson,
		}
		event := newTestEvent(pageViewEventType)

		err := service.AddEvent(ctx, &event)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Error saving events")
		assert.Equal(t, 1, ndjson.addEventCalls)
	})
}

func TestServiceShutdown(t *testing.T) {
	closeErr := errors.New("close failed")

	tests := map[string]struct {
		dbErr           error
		wantErrContains string
		wantError       bool
	}{
		"success": {
			dbErr:           nil,
			wantErrContains: "",
			wantError:       false,
		},
		"failure": {
			dbErr:           closeErr,
			wantErrContains: "error closing db: close failed",
			wantError:       true,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			ndjson := &mockNDJSON{}
			service := &Service{
				logger: testLogger(),
				db: &mockDB{
					closeErr: tt.dbErr,
				},
				ndjson: ndjson,
			}

			gotErr := service.Shutdown(context.Background())

			if tt.wantError {
				assert.Error(t, gotErr)
				assert.Contains(t, gotErr.Error(), tt.wantErrContains)
			} else {
				assert.NoError(t, gotErr)
			}
			assert.Equal(t, 1, ndjson.closeCalls)
		})
	}
}
