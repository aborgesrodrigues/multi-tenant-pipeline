package main

import (
	"bufio"
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type NDJSONInterface interface {
	AddEvent(event *Event)
	Close()
}

type NDJSONTenant struct {
	tenantID    string
	buffer      []*Event
	file        *os.File
	writer      *bufio.Writer
	currentHour string
}

type NDJSON struct {
	ctx           context.Context
	cancel        context.CancelFunc
	NDJSONTenant  map[string]*NDJSONTenant
	bufferSize    int
	ch            chan *Event
	logger        *slog.Logger
	path          string
	flushInterval time.Duration
	flushWorkers  int
	locker        *sync.Mutex
}

func NewNDJSON(logger *slog.Logger) *NDJSON {
	ctx, cancel := context.WithCancel(context.Background())

	ndjson := &NDJSON{
		ctx:           ctx,
		cancel:        cancel,
		logger:        logger,
		path:          "/data/analytical/",
		ch:            make(chan *Event, 1000),
		NDJSONTenant:  make(map[string]*NDJSONTenant),
		bufferSize:    100,
		flushInterval: 5 * time.Second,
		flushWorkers:  5,
		locker:        &sync.Mutex{},
	}

	go ndjson.process()

	return ndjson
}

func (nd *NDJSON) AddEvent(event *Event) {
	nd.ch <- event
}

func (nd *NDJSON) process() {
	nd.logger.Info("Starting ndjson process")

	ticker := time.NewTicker(nd.flushInterval)
	defer ticker.Stop()

	for {
		select {
		case <-nd.ctx.Done():
			nd.flush()
			nd.closeFiles()
			return
		case event, ok := <-nd.ch:
			if !ok {
				nd.logger.Info("No event in the channel")
				nd.flush()
				nd.closeFiles()
				return
			}
			nd.logger.Info("Received event", "tenant_id", event.TenantID)

			nd.locker.Lock()
			key := event.TenantID
			ndjsonTenant, ok := nd.NDJSONTenant[key]
			if !ok {
				ndjsonTenant = &NDJSONTenant{
					tenantID: key,
					buffer:   make([]*Event, 0, nd.bufferSize),
				}
			}

			ndjsonTenant.buffer = append(ndjsonTenant.buffer, event)
			nd.NDJSONTenant[key] = ndjsonTenant
			nd.locker.Unlock()

			// check if buffer is full
			if len(ndjsonTenant.buffer) == nd.bufferSize {
				nd.flush()
			}
		case <-ticker.C:
			nd.flush()
		}
	}
}

func (nd *NDJSON) flush() {
	now := time.Now()
	hour := now.Format("2006-01-02-15-04")

	ndjsonTenantChannel := make(chan *NDJSONTenant, 10)

	for range nd.flushWorkers {
		go nd.flushWorker(hour, ndjsonTenantChannel)
	}

	for _, ndjsonTenant := range nd.NDJSONTenant {
		ndjsonTenantChannel <- ndjsonTenant
	}

	close(ndjsonTenantChannel)
}

func (nd *NDJSON) flushWorker(hour string, ndjsonTenantChannel chan *NDJSONTenant) {
	for ndjsonTenant := range ndjsonTenantChannel {
		if hour != ndjsonTenant.currentHour {
			nd.rotate(hour, ndjsonTenant.tenantID)
		}

		for _, event := range ndjsonTenant.buffer {
			data, err := json.Marshal(event)
			if err != nil {
				nd.logger.Error("error marshalling event to write to json", "error", err)
				continue
			}

			ndjsonTenant.writer.Write(data)
			ndjsonTenant.writer.WriteByte('\n')
		}

		// clear buffer
		clear(ndjsonTenant.buffer)
		ndjsonTenant.buffer = ndjsonTenant.buffer[:0]

		nd.locker.Lock()
		nd.NDJSONTenant[ndjsonTenant.tenantID] = ndjsonTenant
		nd.locker.Unlock()
	}
}

func (nd *NDJSON) closeFiles() {
	nd.logger.Info("Closing files")

	nd.locker.Lock()
	for tenantID, ndjsonTenant := range nd.NDJSONTenant {
		if ndjsonTenant.writer != nil {
			ndjsonTenant.writer.Flush()
		}
		if ndjsonTenant.file != nil {
			ndjsonTenant.file.Close()
		}

		nd.NDJSONTenant[tenantID] = ndjsonTenant
	}
	nd.locker.Unlock()
}

func (nd *NDJSON) rotate(hour string, tenantID string) {
	nd.logger.Info("Rotating files")
	nd.closeFiles()

	// create directory
	dir := filepath.Join(nd.path, tenantID)
	os.MkdirAll(dir, 0755)

	// crete file
	filename := filepath.Join(dir, hour+".ndjson")

	nd.logger.Info("Creating file", "filename", filename)

	file, err := os.OpenFile(
		filename,
		os.O_CREATE|os.O_WRONLY|os.O_APPEND,
		0644,
	)
	if err != nil {
		nd.logger.Error("error creating file", "filename", filename, "error", err)
		return
	}

	nd.locker.Lock()
	ndjsonTenant := nd.NDJSONTenant[tenantID]
	// update ndjson tenant
	ndjsonTenant.file = file
	ndjsonTenant.writer = bufio.NewWriter(file)
	ndjsonTenant.currentHour = hour

	nd.NDJSONTenant[tenantID] = ndjsonTenant
	nd.locker.Unlock()
}

func (nd *NDJSON) Close() {
	nd.logger.Info("Closing NDJSON")

	close(nd.ch)
	nd.cancel()
}
