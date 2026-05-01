package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNDJSONAddEvent(t *testing.T) {
	nd := &NDJSON{
		ch: make(chan *Event, 1),
	}

	event := newTestEvent(pageViewEventType)
	nd.AddEvent(&event)

	got := <-nd.ch
	assert.Equal(t, &event, got)
}

func TestNDJSONFlush(t *testing.T) {
	tmpDir := t.TempDir()

	event1 := newTestEvent(pageViewEventType)
	event2 := newTestEvent(purchaseEventType)
	event1.TenantID = "tenant-flush"
	event2.TenantID = "tenant-flush"

	nd := &NDJSON{
		logger: testLogger(),
		path:   tmpDir,
		NDJSONTenant: map[string]*NDJSONTenant{
			event1.TenantID: {
				buffer: []*Event{&event1, &event2},
			},
		},
	}

	nd.flush()
	nd.closeFiles()

	hour := nd.NDJSONTenant[event1.TenantID].currentHour
	filename := filepath.Join(tmpDir, event1.TenantID, hour+".ndjson")
	data, err := os.ReadFile(filename)
	assert.NoError(t, err)

	lines := splitNonEmptyLines(string(data))
	assert.Len(t, lines, 2)

	var decoded []Event
	for _, line := range lines {
		var evt Event
		err := json.Unmarshal([]byte(line), &evt)
		assert.NoError(t, err)
		decoded = append(decoded, evt)
	}

	assert.Equal(t, event1.EventID, decoded[0].EventID)
	assert.Equal(t, event2.EventID, decoded[1].EventID)
	assert.Len(t, nd.NDJSONTenant[event1.TenantID].buffer, 0)
}

func TestNDJSONRotateAndCloseFiles(t *testing.T) {
	tmpDir := t.TempDir()
	hour := time.Now().Format("2006-01-02-15")
	tenantID := "tenant-rotate"

	nd := &NDJSON{
		logger: testLogger(),
		path:   tmpDir,
		NDJSONTenant: map[string]*NDJSONTenant{
			tenantID: {
				buffer: make([]*Event, 0),
			},
		},
	}

	nd.rotate(hour, tenantID)
	assert.NotNil(t, nd.NDJSONTenant[tenantID].file)
	assert.NotNil(t, nd.NDJSONTenant[tenantID].writer)
	assert.Equal(t, hour, nd.NDJSONTenant[tenantID].currentHour)

	_, err := nd.NDJSONTenant[tenantID].writer.WriteString("{\"ok\":true}\n")
	assert.NoError(t, err)

	nd.closeFiles()

	filename := filepath.Join(tmpDir, tenantID, hour+".ndjson")
	data, err := os.ReadFile(filename)
	assert.NoError(t, err)
	assert.Contains(t, string(data), "{\"ok\":true}")
}

func splitNonEmptyLines(data string) []string {
	rawLines := make([]string, 0)
	current := ""

	for _, r := range data {
		if r == '\n' {
			if current != "" {
				rawLines = append(rawLines, current)
			}
			current = ""
			continue
		}

		current += string(r)
	}

	if current != "" {
		rawLines = append(rawLines, current)
	}

	return rawLines
}
