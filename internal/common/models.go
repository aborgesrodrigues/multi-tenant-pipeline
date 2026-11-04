package common

import (
	"time"

	"github.com/google/uuid"
)

type SchemaVersionType string
type EventType string

const (
	PageViewEventType     = EventType("page_view")
	ProductClickEventType = EventType("product_click")
	AddToCartEventType    = EventType("add_to_cart")
	PurchaseEventType     = EventType("purchase")
)

const (
	V1SchemaType = SchemaVersionType("v1")
	V2SchemaType = SchemaVersionType("v2")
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

func (e *Event) GetSchemaVersion() SchemaVersionType {
	if e.SchemaVersion == "" {
		return V1SchemaType
	}

	return e.SchemaVersion
}

type EventsBatch struct {
	Events []Event `json:"events"`
}
