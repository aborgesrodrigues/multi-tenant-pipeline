package main

import (
	"context"
	"io"
	"log/slog"
	"time"

	"github.com/google/uuid"
)

type mockService struct {
	healthErr    error
	addEventErr  error
	addEventFn   func(event *Event) error
	shutdownErr  error
	healthCalls  int
	addEventCalls int
	shutdownCalls int
}

func (m *mockService) Health(_ context.Context) error {
	m.healthCalls++
	return m.healthErr
}

func (m *mockService) AddEvent(_ context.Context, event *Event) error {
	m.addEventCalls++
	if m.addEventFn != nil {
		return m.addEventFn(event)
	}

	return m.addEventErr
}

func (m *mockService) Shutdown(_ context.Context) error {
	m.shutdownCalls++
	return m.shutdownErr
}

type mockDB struct {
	healthErr            error
	hasEventLast24h      bool
	hasEventLast24hErr   error
	addEventErr          error
	closeErr             error
	addEventCalls        int
	lastAddEventArgument Event
}

func (m *mockDB) Health(_ context.Context) error {
	return m.healthErr
}

func (m *mockDB) HasEventLast24h(_ context.Context, _ uuid.UUID) (*bool, error) {
	if m.hasEventLast24hErr != nil {
		return nil, m.hasEventLast24hErr
	}

	return &m.hasEventLast24h, nil
}

func (m *mockDB) AddEvent(_ context.Context, event *Event) error {
	m.addEventCalls++
	m.lastAddEventArgument = *event
	return m.addEventErr
}

func (m *mockDB) Close(_ context.Context) error {
	return m.closeErr
}

type mockNDJSON struct {
	addEventCalls        int
	closeCalls           int
	closeErr             error
	lastAddEventArgument *Event
}

func (m *mockNDJSON) AddEvent(event *Event) {
	m.addEventCalls++
	m.lastAddEventArgument = event
}

func (m *mockNDJSON) Close(_ context.Context) error {
	m.closeCalls++
	return m.closeErr
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func resetMetrics() {
	IngestEventsTotal.Reset()
	IngestRequestDuration.Reset()
	DroppedDuplicates.Reset()
}

func newTestEvent(eventType EventType) Event {
	return Event{
		EventID:    uuid.New(),
		TenantID:   "tenant-a",
		UserID:     "user-a",
		SessionID:  "session-a",
		EventType:  eventType,
		Properties: `{"source":"test"}`,
		OccurredAt: time.Now().UTC(),
	}
}
