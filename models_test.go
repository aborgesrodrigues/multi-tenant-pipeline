package main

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
			expected: v1SchemaType,
		},
		"returns explicit schema version v1": {
			event: Event{
				SchemaVersion: v1SchemaType,
			},
			expected: v1SchemaType,
		},
		"returns explicit schema version v2": {
			event: Event{
				SchemaVersion: v2SchemaType,
			},
			expected: v2SchemaType,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.event.getSchemaVersion())
		})
	}
}
