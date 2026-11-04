package service

import (
	"context"
	"errors"
	"testing"

	"github.com/aborgesrodrigues/multi-tenant-pipeline/internal/common"
	"github.com/aborgesrodrigues/multi-tenant-pipeline/internal/dao"
	"github.com/aborgesrodrigues/multi-tenant-pipeline/internal/utils"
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
				logger: utils.GetTestLogger(),
				db: &dao.MockDB{
					HealthErr: tt.dbError,
				},
			}

			gotErr := service.Health(context.Background())

			assert.Equal(t, gotErr, tt.expected)
		})
	}
}

func TestServiceAddEvent(t *testing.T) {
	ctx := context.WithValue(context.Background(), utils.CorrelationIDKey, "some_key")
	t.Run("sucess", func(t *testing.T) {
		ndjson := &MockNDJSON{}
		db := &dao.MockDB{}

		service := &Service{
			logger: utils.GetTestLogger(),
			db:     db,
			ndjson: ndjson,
		}

		event := utils.NewTestEvent(common.PageViewEventType)
		err := service.AddEvent(ctx, &event)

		assert.NoError(t, err)
		assert.Equal(t, 1, ndjson.addEventCalls)
		assert.Equal(t, 1, db.AddEventCalls)
	})

	t.Run("fail_duplicate", func(t *testing.T) {
		ndjson := &MockNDJSON{}
		db := &dao.MockDB{
			AddEventErr: errors.New("query failed"),
		}

		service := &Service{
			logger: utils.GetTestLogger(),
			db:     db,
			ndjson: ndjson,
		}

		event := utils.NewTestEvent(common.PageViewEventType)
		err := service.AddEvent(ctx, &event)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "error calling db.AddEvent")
		assert.Equal(t, 1, ndjson.addEventCalls)
		assert.Equal(t, 1, db.AddEventCalls)
	})

	t.Run("success_skips_duplicates", func(t *testing.T) {
		utils.ResetMetrics()

		db := &dao.MockDB{
			AddEventErr: dao.ErrDuplicatedEvent,
		}
		ndjson := &MockNDJSON{}
		service := &Service{
			logger: utils.GetTestLogger(),
			db:     db,
			ndjson: ndjson,
		}
		event := utils.NewTestEvent(common.PageViewEventType)

		err := service.AddEvent(ctx, &event)

		assert.NoError(t, err)
		assert.Equal(t, 1, db.AddEventCalls)
		assert.Equal(t, 1, ndjson.addEventCalls)
		assert.Equal(t, testutil.ToFloat64(utils.DroppedDuplicates.WithLabelValues(event.TenantID)), 1.0)
	})

	t.Run("success_missing_schema_version", func(t *testing.T) {
		db := &dao.MockDB{}
		ndjson := &MockNDJSON{}
		service := &Service{
			logger: utils.GetTestLogger(),
			db:     db,
			ndjson: ndjson,
		}
		event := utils.NewTestEvent(common.PageViewEventType)

		err := service.AddEvent(ctx, &event)

		assert.NoError(t, err)
		assert.Equal(t, db.AddEventCalls, 1)
		assert.Equal(t, 1, ndjson.addEventCalls)
		assert.Equal(t, "some_key", ndjson.lastAddEventArgument.CorrelationID)
		assert.Equal(t, db.LastAddEventArgument.SchemaVersion, common.V1SchemaType)
		assert.Equal(t, ndjson.lastAddEventArgument.SchemaVersion, common.V1SchemaType)
	})

	t.Run("fail_db_insert", func(t *testing.T) {
		ndjson := &MockNDJSON{}
		service := &Service{
			logger: utils.GetTestLogger(),
			db: &dao.MockDB{
				AddEventErr: errors.New("insert failed"),
			},
			ndjson: ndjson,
		}
		event := utils.NewTestEvent(common.PageViewEventType)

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
			ndjson := &MockNDJSON{}
			service := &Service{
				logger: utils.GetTestLogger(),
				db: &dao.MockDB{
					CloseErr: tt.dbErr,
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
