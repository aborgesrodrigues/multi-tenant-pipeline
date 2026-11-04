package utils

import (
	"io"
	"log/slog"
	"time"

	"github.com/aborgesrodrigues/multi-tenant-pipeline/internal/common"
	"github.com/google/uuid"
)

func GetTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func ResetMetrics() {
	IngestEventsTotal.Reset()
	IngestRequestDuration.Reset()
	DroppedDuplicates.Reset()
}

func NewTestEvent(eventType common.EventType) common.Event {
	return common.Event{
		EventID:    uuid.New(),
		TenantID:   "tenant-a",
		UserID:     "user-a",
		SessionID:  "session-a",
		EventType:  eventType,
		Properties: `{"source":"test"}`,
		OccurredAt: time.Now().UTC(),
	}
}
