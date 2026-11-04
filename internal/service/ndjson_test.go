package service

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/aborgesrodrigues/multi-tenant-pipeline/internal/common"
	"github.com/aborgesrodrigues/multi-tenant-pipeline/internal/utils"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestNDJSONAddEvent(t *testing.T) {
	nd := &NDJSON{
		ch: make(chan *common.Event, 1),
	}

	event := utils.NewTestEvent(common.PageViewEventType)
	nd.AddEvent(&event)

	got := <-nd.ch
	assert.Equal(t, &event, got)
}

func TestNDJSONFlush(t *testing.T) {
	tmpDir := t.TempDir()

	tenants := []string{"tenant-flush-1", "tenant-flush-2", "tenant-flush-3"}
	expectedIDsByTenant := make(map[string][]uuid.UUID, len(tenants))
	tenantData := make(map[string]*NDJSONTenant, len(tenants))

	for _, tenantID := range tenants {
		event1 := utils.NewTestEvent(common.PageViewEventType)
		event2 := utils.NewTestEvent(common.PurchaseEventType)
		event1.TenantID = tenantID
		event2.TenantID = tenantID

		expectedIDsByTenant[tenantID] = []uuid.UUID{event1.EventID, event2.EventID}
		tenantData[tenantID] = &NDJSONTenant{
			tenantID: tenantID,
			buffer:   []*common.Event{&event1, &event2},
		}
	}

	nd := &NDJSON{
		logger:       utils.GetTestLogger(),
		path:         tmpDir,
		NDJSONTenant: tenantData,
		flushWorkers: 3,
		locker:       sync.Mutex{},
	}

	nd.flush()

	// flush is asynchronous; wait until all workers drain tenant buffers.
	assert.Eventually(t, func() bool {
		nd.locker.Lock()
		defer nd.locker.Unlock()

		for _, tenantID := range tenants {
			if len(nd.NDJSONTenant[tenantID].buffer) != 0 {
				return false
			}
			if nd.NDJSONTenant[tenantID].currentHour == "" {
				return false
			}
		}

		return true
	}, 2*time.Second, 10*time.Millisecond)

	nd.closeFiles()

	for _, tenantID := range tenants {
		nd.locker.Lock()
		hour := nd.NDJSONTenant[tenantID].currentHour
		nd.locker.Unlock()

		filename := filepath.Join(tmpDir, tenantID, hour+".ndjson")
		data, err := os.ReadFile(filename)
		assert.NoError(t, err)

		lines := splitNonEmptyLines(string(data))
		if !assert.Len(t, lines, 2) {
			continue
		}

		var actualIDs []uuid.UUID
		for _, line := range lines {
			var evt common.Event
			err := json.Unmarshal([]byte(line), &evt)
			assert.NoError(t, err)
			actualIDs = append(actualIDs, evt.EventID)
		}

		assert.ElementsMatch(t, expectedIDsByTenant[tenantID], actualIDs)
	}
}

func TestNDJSONRotateAndCloseFiles(t *testing.T) {
	tmpDir := t.TempDir()
	hour := time.Now().Format("2006-01-02-15")
	tenantID := "tenant-rotate"

	nd := &NDJSON{
		logger: utils.GetTestLogger(),
		path:   tmpDir,
		NDJSONTenant: map[string]*NDJSONTenant{
			tenantID: {
				tenantID: tenantID,
				buffer:   make([]*common.Event, 0),
			},
		},
		flushWorkers: 1,
		locker:       sync.Mutex{},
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
