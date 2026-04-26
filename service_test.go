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
	t.Run("sucess", func(t *testing.T) {
		service := &Service{
			logger: testLogger(),
			db: &mockDB{
				hasEventLast24hErr: nil,
			},
		}

		event := newTestEvent(pageViewEventType)
		err := service.AddEvent(context.Background(), &event)

		assert.NoError(t, err)
	})

	t.Run("fail_duplicate", func(t *testing.T) {
		service := &Service{
			logger: testLogger(),
			db: &mockDB{
				hasEventLast24hErr: errors.New("query failed"),
			},
		}

		event := newTestEvent(pageViewEventType)
		err := service.AddEvent(context.Background(), &event)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "error checking event_id in the last 24 hours")
	})

	t.Run("success_skips_duplicates", func(t *testing.T) {
		resetMetrics()

		db := &mockDB{
			hasEventLast24h: true,
		}
		service := &Service{
			logger: testLogger(),
			db:     db,
		}
		event := newTestEvent(pageViewEventType)

		err := service.AddEvent(context.WithValue(context.Background(), correlationIDKey, "corr-1"), &event)

		assert.NoError(t, err)
		assert.Equal(t, db.addEventCalls, 0)
		assert.Equal(t, testutil.ToFloat64(DroppedDuplicates.WithLabelValues(event.TenantID)), 1.0)
	})

	t.Run("success_missing_schema_version", func(t *testing.T) {
		db := &mockDB{
			hasEventLast24h: false,
		}
		service := &Service{
			logger: testLogger(),
			db:     db,
		}
		event := newTestEvent(pageViewEventType)

		err := service.AddEvent(context.Background(), &event)

		assert.NoError(t, err)
		assert.Equal(t, db.addEventCalls, 1)
		assert.Equal(t, db.lastAddEventArgument.SchemaVersion, v1SchemaType)
	})

	t.Run("fail_db_insert", func(t *testing.T) {
		service := &Service{
			logger: testLogger(),
			db: &mockDB{
				hasEventLast24h: false,
				addEventErr:     errors.New("insert failed"),
			},
		}
		event := newTestEvent(pageViewEventType)

		err := service.AddEvent(context.Background(), &event)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Error saving events")
	})
}

func TestServiceShutdown(t *testing.T) {
	closeErr := errors.New("close failed")

	tests := map[string]struct {
		dbErr   error
		wantErr error
	}{
		"success": {
			dbErr:   nil,
			wantErr: nil,
		},
		"failure": {
			dbErr:   closeErr,
			wantErr: closeErr,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			service := &Service{
				logger: testLogger(),
				db: &mockDB{
					closeErr: tt.dbErr,
				},
			}

			gotErr := service.Shutdown()

			assert.Equal(t, tt.wantErr, gotErr)
		})
	}
}
