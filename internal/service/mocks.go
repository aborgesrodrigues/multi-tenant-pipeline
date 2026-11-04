package service

import (
	"context"
	"log/slog"

	"github.com/aborgesrodrigues/multi-tenant-pipeline/internal/common"
	db "github.com/aborgesrodrigues/multi-tenant-pipeline/internal/dao"
)

type MockService struct {
	HealthErr     error
	AddEventErr   error
	AddEventFn    func(event *common.Event) error
	ShutdownErr   error
	HealthCalls   int
	AddEventCalls int
	ShutdownCalls int
}

func (m *MockService) Health(_ context.Context) error {
	m.HealthCalls++
	return m.HealthErr
}

func (m *MockService) AddEvent(_ context.Context, event *common.Event) error {
	m.AddEventCalls++
	if m.AddEventFn != nil {
		return m.AddEventFn(event)
	}

	return m.AddEventErr
}

func (m *MockService) Shutdown(_ context.Context) error {
	m.ShutdownCalls++
	return m.ShutdownErr
}

type MockNDJSON struct {
	addEventCalls        int
	closeCalls           int
	closeErr             error
	lastAddEventArgument *common.Event
}

func (m *MockNDJSON) AddEvent(event *common.Event) {
	m.addEventCalls++
	m.lastAddEventArgument = event
}

func (m *MockNDJSON) Close(_ context.Context) error {
	m.closeCalls++
	return m.closeErr
}

func NewMockService(logger *slog.Logger, db db.DBInterface, ndjson NDJSONInterface) *Service {
	return &Service{
		logger: logger,
		db:     db,
		ndjson: ndjson,
	}
}
