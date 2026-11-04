package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/aborgesrodrigues/multi-tenant-pipeline/internal/common"
	"github.com/aborgesrodrigues/multi-tenant-pipeline/internal/service"
	"github.com/aborgesrodrigues/multi-tenant-pipeline/internal/utils"
	"github.com/google/uuid"
)

type Handler struct {
	logger            *slog.Logger
	service           service.SVCInterface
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
	svc, err := service.NewService(logger)

	if err != nil {
		return nil, fmt.Errorf("error instantiating service: %w", err)
	}

	return &Handler{
		logger:            logger,
		service:           svc,
		maxEventBatchSize: 500,
	}, nil
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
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

func writeResponseEvent(w http.ResponseWriter, status int, message any, event *common.Event) error {
	// increment metric
	utils.IngestEventsTotal.WithLabelValues(string(event.GetSchemaVersion()), strconv.Itoa(status)).Inc()

	return writeResponse(w, status, message)
}

func (h *Handler) AddEvent(w http.ResponseWriter, r *http.Request) {
	correlationID := r.Context().Value(utils.CorrelationIDKey)

	event := &common.Event{}
	if err := json.NewDecoder(r.Body).Decode(event); err != nil {
		h.logger.Error("Unable to decode request body in handler.addEvent", utils.CorrelationIDKey, correlationID, "error", err)
		writeResponse(w, http.StatusBadRequest, "Payload in the wrong format")
		return
	}

	// check event type value
	if err := validateEvent(event); err != nil {
		h.logger.Error("Invalid event_type value", utils.CorrelationIDKey, correlationID, "error", err)
		writeResponseEvent(w, http.StatusBadRequest, fmt.Sprintf("Invalid event_type value: %s", event.EventType), event)
		return
	}

	if err := h.service.AddEvent(r.Context(), event); err != nil {
		h.logger.Error("Error in handler.addEvent", utils.CorrelationIDKey, correlationID, "error", err)

		if err := writeResponseEvent(w, http.StatusInternalServerError, "error adding event", event); err != nil {
			h.logger.Error(err.Error())
		}
		return
	}

	if err := writeResponseEvent(w, http.StatusOK, "ok", event); err != nil {
		h.logger.Error(err.Error())
	}
}

func validateEvent(event *common.Event) error {
	if event.EventType != common.PageViewEventType && event.EventType != common.ProductClickEventType &&
		event.EventType != common.AddToCartEventType && event.EventType != common.PurchaseEventType {

		return errInvalidEventType
	}

	return nil
}

func (h *Handler) AddEventBatch(w http.ResponseWriter, r *http.Request) {
	correlationID := r.Context().Value(utils.CorrelationIDKey)

	eventsBatch := &common.EventsBatch{}
	if err := json.NewDecoder(r.Body).Decode(eventsBatch); err != nil {
		h.logger.Error("Unable to decode request body in handler.addEventBatch", utils.CorrelationIDKey, correlationID, "error", err)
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
	utils.AnalyticalFlushBatchSize.Observe(float64(eventsSize))

	// create an entry for each event_id
	results := make([]ResponseEvent, eventsSize)
	for i, event := range eventsBatch.Events {
		results[i] = ResponseEvent{
			EventID:    event.EventID,
			StatusCode: http.StatusOK,
		}
		if err := validateEvent(&event); err != nil {
			// increment metric
			utils.IngestEventsTotal.WithLabelValues(string(event.GetSchemaVersion()), strconv.Itoa(http.StatusBadRequest)).Inc()

			results[i].StatusCode = http.StatusBadRequest
			continue
		}

		if err := h.service.AddEvent(r.Context(), &event); err != nil {
			// increment metric
			utils.IngestEventsTotal.WithLabelValues(string(event.GetSchemaVersion()), strconv.Itoa(http.StatusInternalServerError)).Inc()

			results[i].StatusCode = http.StatusInternalServerError
			continue
		}
		// increment metric
		utils.IngestEventsTotal.WithLabelValues(string(event.GetSchemaVersion()), strconv.Itoa(http.StatusOK)).Inc()
	}

	if err := writeResponse(w, http.StatusOK, results); err != nil {
		h.logger.Error(err.Error())
	}
}

func (h *Handler) Shutdown(ctx context.Context) error {
	h.logger.Info("shutting down services")
	if err := h.service.Shutdown(ctx); err != nil {
		return fmt.Errorf("error shutting down services: %w", err)
	}

	return nil
}
