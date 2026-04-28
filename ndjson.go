package main

import (
	"bufio"
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"time"
)

type NDJSONInterface interface {
	AddEvent(event *Event)
	Close()
}

type NDJSON struct {
	ctx           context.Context
	cancel        context.CancelFunc
	buffer        map[string][]*Event
	file          map[string]*os.File
	writer        map[string]*bufio.Writer
	currentHour   map[string]string
	bufferSize    int
	ch            chan *Event
	logger        *slog.Logger
	path          string
	flushInterval time.Duration
}

func NewNDJSON(logger *slog.Logger) *NDJSON {
	ctx, cancel := context.WithCancel(context.Background())

	ndjson := &NDJSON{
		ctx:           ctx,
		cancel:        cancel,
		logger:        logger,
		path:          "/data/analytical/",
		ch:            make(chan *Event, 1000),
		buffer:        make(map[string][]*Event),
		bufferSize:    100,
		file:          make(map[string]*os.File),
		writer:        make(map[string]*bufio.Writer),
		currentHour:   make(map[string]string),
		flushInterval: 5 * time.Second,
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
			nd.closeFiles()
		case event := <-nd.ch:
			nd.logger.Info("Received event", "tenant_id", event.TenantID)

			key := event.TenantID
			buffer, ok := nd.buffer[key]
			if !ok {
				buffer = make([]*Event, 0, nd.bufferSize)
			}

			buffer = append(buffer, event)
			nd.buffer[key] = buffer

			// check if buffer is full
			if len(nd.buffer[key]) == nd.bufferSize {
				nd.flush()
			}
		case <-ticker.C:
			nd.flush()
		}
	}
}

func (nd *NDJSON) flush() {
	nd.logger.Info("Flushing data to files")

	now := time.Now()
	hour := now.Format("2006-01-02-15")

	for tenantID, events := range nd.buffer {
		if hour != nd.currentHour[tenantID] {
			nd.rotate(hour, tenantID)
		}

		nd.logger.Info("Flushing data", "tenant_id", tenantID, "amount", len(events))
		for _, event := range events {
			data, err := json.Marshal(event)
			if err != nil {
				nd.logger.Error("error marshalling event to write to json", "error", err)
				continue
			}

			nd.writer[tenantID].Write(data)
			nd.writer[tenantID].WriteByte('\n')
		}

		// clear buffer
		clear(events)
		nd.buffer[tenantID] = events[:0]
	}
}

func (nd *NDJSON) closeFiles() {
	nd.logger.Info("Closing files")

	for tenantID := range nd.buffer {
		if nd.writer[tenantID] != nil {
			nd.writer[tenantID].Flush()
		}
		if nd.file[tenantID] != nil {
			nd.file[tenantID].Close()
		}
	}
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
	nd.file[tenantID] = file
	nd.writer[tenantID] = bufio.NewWriter(file)

	nd.currentHour[tenantID] = hour
}

func (nd *NDJSON) Close() {
	nd.logger.Info("Closing NDJSON")

	nd.cancel()
}
