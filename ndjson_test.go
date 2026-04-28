package main

import (
	"bufio"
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
		logger:      testLogger(),
		path:        tmpDir,
		buffer:      map[string][]*Event{event1.TenantID: {&event1, &event2}},
		file:        make(map[string]*os.File),
		writer:      make(map[string]*bufio.Writer),
		currentHour: make(map[string]string),
	}

	nd.flush()
	nd.closeFiles()

	hour := nd.currentHour[event1.TenantID]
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
	assert.Len(t, nd.buffer[event1.TenantID], 0)
}

func TestNDJSONRotateAndCloseFiles(t *testing.T) {
	tmpDir := t.TempDir()
	hour := time.Now().Format("2006-01-02-15")
	tenantID := "tenant-rotate"

	nd := &NDJSON{
		logger: testLogger(),
		path:   tmpDir,
		buffer: map[string][]*Event{
			tenantID: {},
		},
		file:        make(map[string]*os.File),
		writer:      make(map[string]*bufio.Writer),
		currentHour: make(map[string]string),
	}

	nd.rotate(hour, tenantID)
	assert.NotNil(t, nd.file[tenantID])
	assert.NotNil(t, nd.writer[tenantID])
	assert.Equal(t, hour, nd.currentHour[tenantID])

	_, err := nd.writer[tenantID].WriteString("{\"ok\":true}\n")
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
