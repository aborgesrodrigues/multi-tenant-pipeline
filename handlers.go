package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/google/uuid"
)

type Handler struct {
	logger            *slog.Logger
	service           SVCInterface
	maxEventBatchSize int
}

type ResponseEvent struct {
	EventID    uuid.UUID `json:"event_id"`
	StatusCode int       `json:"status_code"`
}

type ResponseBatch struct {
	Results []ResponseEvent `json:"results"`
}

var errInvalidEventType = errors.New("invalid event_type value")

func NewHandler(logger *slog.Logger) (*Handler, error) {
	svc, err := NewService(logger)

	if err != nil {
		return nil, fmt.Errorf("error instantiating service: %w", err)
	}

	return &Handler{
		logger:            logger,
		service:           svc,
		maxEventBatchSize: 500,
	}, nil
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Health(r.Context()); err != nil {
		h.logger.Error("error calling health endpoint", "error", err)

		if err := writeResponse(w, http.StatusInternalServerError, "Service it not healthy"); err != nil {
			h.logger.Error(err.Error())
		}
		return
	}

	if err := writeResponse(w, http.StatusOK, "ok"); err != nil {
		h.logger.Error(err.Error())
	}
}

func writeResponse(w http.ResponseWriter, status int, message any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(message); err != nil {
		return fmt.Errorf("error writing response %w", err)
	}

	return nil
}

func writeResponseEvent(w http.ResponseWriter, status int, message any, event *Event) error {
	// increment metric
	IngestEventsTotal.WithLabelValues(string(event.getSchemaVersion()), strconv.Itoa(status)).Inc()

	return writeResponse(w, status, message)
}

func (h *Handler) addEvent(w http.ResponseWriter, r *http.Request) {
	correlationID := r.Context().Value(correlationIDKey)

	event := &Event{}
	if err := json.NewDecoder(r.Body).Decode(event); err != nil {
		h.logger.Error("Unable to decode request body in handler.addEvent", correlationIDKey, correlationID, "error", err)
		writeResponse(w, http.StatusBadRequest, "Payload in the wrong format")
		return
	}

	// check event type value
	if err := validateEvent(event); err != nil {
		h.logger.Error("Invalid event_type value", correlationIDKey, correlationID, "error", err)
		writeResponseEvent(w, http.StatusBadRequest, fmt.Sprintf("Invalid event_type value: %s", event.EventType), event)
		return
	}

	if err := h.service.AddEvent(r.Context(), event); err != nil {
		h.logger.Error("Error in handler.addEvent", correlationIDKey, correlationID, "error", err)

		if err := writeResponseEvent(w, http.StatusInternalServerError, "error adding event", event); err != nil {
			h.logger.Error(err.Error())
		}
		return
	}

	if err := writeResponseEvent(w, http.StatusOK, "ok", event); err != nil {
		h.logger.Error(err.Error())
	}
}

func validateEvent(event *Event) error {
	if event.EventType != pageViewEventType && event.EventType != productClickEventType &&
		event.EventType != addToCartEventType && event.EventType != purchaseEventType {

		return errInvalidEventType
	}

	return nil
}

func (h *Handler) addEventBatch(w http.ResponseWriter, r *http.Request) {
	correlationID := r.Context().Value(correlationIDKey)

	eventsBatch := &EventsBatch{}
	if err := json.NewDecoder(r.Body).Decode(eventsBatch); err != nil {
		h.logger.Error("Unable to decode request body in handler.addEventBatch", correlationIDKey, correlationID, "error", err)
		writeResponse(w, http.StatusBadRequest, "Payload in the wrong format")
		return
	}

	eventsSize := len(eventsBatch.Events)
	if eventsSize > h.maxEventBatchSize {
		message := fmt.Sprintf("The maximum amount of events sent exceeds the allowed limit. Allowed: %d, sent %d", 500, eventsSize)

		h.logger.Error(message)
		writeResponse(w, http.StatusBadRequest, message)
		return
	}

	// update metric
	AnalyticalFlushBatchSize.Observe(float64(eventsSize))

	// create an entry for each event_id
	results := make([]ResponseEvent, eventsSize)
	for i, event := range eventsBatch.Events {
		results[i] = ResponseEvent{
			EventID:    event.EventID,
			StatusCode: http.StatusOK,
		}
		if err := validateEvent(&event); err != nil {
			// increment metric
			IngestEventsTotal.WithLabelValues(string(event.getSchemaVersion()), strconv.Itoa(http.StatusBadRequest)).Inc()

			results[i].StatusCode = http.StatusBadRequest
			continue
		}

		if err := h.service.AddEvent(r.Context(), &event); err != nil {
			// increment metric
			IngestEventsTotal.WithLabelValues(string(event.getSchemaVersion()), strconv.Itoa(http.StatusInternalServerError)).Inc()

			results[i].StatusCode = http.StatusInternalServerError
			continue
		}
		// increment metric
		IngestEventsTotal.WithLabelValues(string(event.getSchemaVersion()), strconv.Itoa(http.StatusOK)).Inc()
	}

	if err := writeResponse(w, http.StatusOK, results); err != nil {
		h.logger.Error(err.Error())
	}
}

func (h *Handler) shutdown(ctx context.Context) error {
	h.logger.Info("shutting down services")
	if err := h.service.Shutdown(ctx); err != nil {
		return fmt.Errorf("error shutting down services: %w", err)
	}

	return nil
}
