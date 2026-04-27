package main

import (
	"time"

	"github.com/google/uuid"
)

type SchemaVersionType string
type EventType string

const (
	pageViewEventType     = EventType("page_view")
	productClickEventType = EventType("product_click")
	addToCartEventType    = EventType("add_to_cart")
	purchaseEventType     = EventType("purchase")
)

const (
	v1SchemaType = SchemaVersionType("v1")
	v2SchemaType = SchemaVersionType("v2")
)

type Event struct {
	EventID       uuid.UUID `json:"event_id"`
	CorrelationID string    `json:"correlation_id"`
	TenantID      string    `json:"tenant_id"`
	UserID        string    `json:"user_id"`
	SessionID     string    `json:"session_id"`
	EventType     EventType `json:"event_type"`
	Properties    string    `json:"properties"`
	OccurredAt    time.Time `json:"occurred_at"`
	// v2 fields
	SchemaVersion SchemaVersionType `json:"schema_version"`
	DeviceID      *string           `json:"device_id,omitempty"`
}

func (e *Event) getSchemaVersion() SchemaVersionType {
	if e.SchemaVersion == "" {
		return v1SchemaType
	}

	return e.SchemaVersion
}

type EventsBatch struct {
	Events []Event `json:"events"`
}
