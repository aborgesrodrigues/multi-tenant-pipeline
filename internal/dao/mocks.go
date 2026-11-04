package dao

import (
	"context"

	"github.com/aborgesrodrigues/multi-tenant-pipeline/internal/common"
)

type MockDB struct {
	HealthErr error
	// HasEventLast24h      bool
	// HasEventLast24hErr   error
	AddEventErr          error
	CloseErr             error
	AddEventCalls        int
	LastAddEventArgument common.Event
}

func (m *MockDB) Health(_ context.Context) error {
	return m.HealthErr
}

// func (m *MockDB) HasEventLast24h(_ context.Context, _ uuid.UUID) (*bool, error) {
// 	if m.HasEventLast24hErr != nil {
// 		return nil, m.HasEventLast24hErr
// 	}

// 	return &m.HasEventLast24h, nil
// }

func (m *MockDB) AddEvent(_ context.Context, event *common.Event) error {
	m.AddEventCalls++
	m.LastAddEventArgument = *event
	return m.AddEventErr
}

func (m *MockDB) Close(_ context.Context) error {
	return m.CloseErr
}
