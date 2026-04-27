package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateEvent(t *testing.T) {
	validTypes := []EventType{
		pageViewEventType,
		productClickEventType,
		addToCartEventType,
		purchaseEventType,
	}

	for _, eventType := range validTypes {
		t.Run(string(eventType), func(t *testing.T) {
			event := Event{EventType: eventType}

			assert.NoError(t, validateEvent(&event))
		})
	}

	t.Run("invalid type", func(t *testing.T) {
		event := Event{EventType: EventType("invalid")}

		err := validateEvent(&event)

		assert.True(t, errors.Is(err, errInvalidEventType))
	})
}

func TestHandlerHealth(t *testing.T) {
	t.Run("returns 200 when service is healthy", func(t *testing.T) {
		handler := &Handler{
			logger:  testLogger(),
			service: &mockService{},
		}
		req := httptest.NewRequest(http.MethodGet, "/v1/health", nil)
		recorder := httptest.NewRecorder()

		handler.health(recorder, req)

		var response string
		err := json.NewDecoder(recorder.Body).Decode(&response)

		assert.Equal(t, recorder.Code, http.StatusOK)
		assert.NoError(t, err)
		assert.Equal(t, response, "ok")
	})

	t.Run("returns 500 when service is unhealthy", func(t *testing.T) {
		handler := &Handler{
			logger: testLogger(),
			service: &mockService{
				healthErr: errors.New("db not reachable"),
			},
		}
		req := httptest.NewRequest(http.MethodGet, "/v1/health", nil)
		recorder := httptest.NewRecorder()

		handler.health(recorder, req)

		var response string
		err := json.NewDecoder(recorder.Body).Decode(&response)

		assert.Equal(t, recorder.Code, http.StatusInternalServerError)
		assert.NoError(t, err)
		assert.Equal(t, response, "Service it not healthy")
	})
}

func TestHandlerAddEvent(t *testing.T) {
	t.Run("invalid_json_payload", func(t *testing.T) {
		handler := &Handler{
			logger:  testLogger(),
			service: &mockService{},
		}
		req := httptest.NewRequest(http.MethodPost, "/v1/events", bytes.NewBufferString("{"))
		recorder := httptest.NewRecorder()

		handler.addEvent(recorder, req)

		assert.Equal(t, recorder.Code, http.StatusBadRequest)
	})

	t.Run("invalid_event_type", func(t *testing.T) {
		resetMetrics()

		service := &mockService{}
		handler := &Handler{
			logger:  testLogger(),
			service: service,
		}
		event := newTestEvent(EventType("invalid"))
		payload, err := json.Marshal(event)

		assert.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/v1/events", bytes.NewReader(payload))
		recorder := httptest.NewRecorder()

		handler.addEvent(recorder, req)

		assert.Equal(t, recorder.Code, http.StatusBadRequest)
		assert.Equal(t, service.addEventCalls, 0)
	})

	t.Run("service_fails", func(t *testing.T) {
		resetMetrics()

		service := &mockService{
			addEventErr: errors.New("insert failed"),
		}
		handler := &Handler{
			logger:  testLogger(),
			service: service,
		}
		event := newTestEvent(pageViewEventType)
		payload, err := json.Marshal(event)

		assert.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/v1/events", bytes.NewReader(payload))
		recorder := httptest.NewRecorder()

		handler.addEvent(recorder, req)

		assert.Equal(t, recorder.Code, http.StatusInternalServerError)
		assert.Equal(t, service.addEventCalls, 1)
	})

	t.Run("success", func(t *testing.T) {
		resetMetrics()

		service := &mockService{}
		handler := &Handler{
			logger:  testLogger(),
			service: service,
		}
		event := newTestEvent(pageViewEventType)
		payload, err := json.Marshal(event)

		assert.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/v1/events", bytes.NewReader(payload))
		recorder := httptest.NewRecorder()

		handler.addEvent(recorder, req)

		assert.Equal(t, recorder.Code, http.StatusOK)
		assert.Equal(t, service.addEventCalls, 1)
	})
}

func TestHandlerAddEventBatch(t *testing.T) {
	t.Run("batch_size_exceeds_limit", func(t *testing.T) {
		handler := &Handler{
			logger:            testLogger(),
			service:           &mockService{},
			maxEventBatchSize: 1,
		}

		batch := EventsBatch{
			Events: []Event{
				newTestEvent(pageViewEventType),
				newTestEvent(pageViewEventType),
			},
		}
		payload, err := json.Marshal(batch)
		assert.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/v1/events/batch", bytes.NewReader(payload))
		recorder := httptest.NewRecorder()
		handler.addEventBatch(recorder, req)

		var response string
		err = json.NewDecoder(recorder.Body).Decode(&response)

		assert.Equal(t, recorder.Code, http.StatusBadRequest)
		assert.NoError(t, err)
		assert.Contains(t, response, "The maximum amount of events sent exceeds the allowed limit")
	})

	t.Run("success", func(t *testing.T) {
		resetMetrics()

		successEvent := newTestEvent(pageViewEventType)
		invalidEvent := newTestEvent(EventType("invalid"))
		errorEvent := newTestEvent(purchaseEventType)

		calls := 0
		service := &mockService{
			addEventFn: func(_ *Event) error {
				calls++
				if calls == 2 {
					return errors.New("db insert failed")
				}
				return nil
			},
		}
		handler := &Handler{
			logger:            testLogger(),
			service:           service,
			maxEventBatchSize: 10,
		}

		batch := EventsBatch{
			Events: []Event{successEvent, invalidEvent, errorEvent},
		}
		payload, err := json.Marshal(batch)
		assert.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/v1/events/batch", bytes.NewReader(payload))
		recorder := httptest.NewRecorder()

		handler.addEventBatch(recorder, req)

		var response []ResponseEvent
		err = json.NewDecoder(recorder.Body).Decode(&response)

		assert.Equal(t, recorder.Code, http.StatusOK)
		assert.NoError(t, err)
		assert.Len(t, response, 3)
		assert.Equal(t, response[0].EventID, successEvent.EventID)
		assert.Equal(t, response[0].StatusCode, http.StatusOK)
		assert.Equal(t, response[1].EventID, invalidEvent.EventID)
		assert.Equal(t, response[1].StatusCode, http.StatusBadRequest)
		assert.Equal(t, response[2].EventID, errorEvent.EventID)
		assert.Equal(t, response[2].StatusCode, http.StatusInternalServerError)
		assert.Equal(t, service.addEventCalls, 2)
	})
}
