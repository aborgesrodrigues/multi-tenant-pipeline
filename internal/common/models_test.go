package common

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetSchemaVersion(t *testing.T) {
	tests := map[string]struct {
		event    Event
		expected SchemaVersionType
	}{
		"defaults to v1 when empty": {
			event:    Event{},
			expected: V1SchemaType,
		},
		"returns explicit schema version v1": {
			event: Event{
				SchemaVersion: V1SchemaType,
			},
			expected: V1SchemaType,
		},
		"returns explicit schema version v2": {
			event: Event{
				SchemaVersion: V2SchemaType,
			},
			expected: V2SchemaType,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.event.GetSchemaVersion())
		})
	}
}
