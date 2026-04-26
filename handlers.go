package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
)

type Handler struct {
	logger  *slog.Logger
	service SVCInterface
}

func NewHandler(logger *slog.Logger) (*Handler, error) {
	svc, err := NewService(logger)

	if err != nil {
		return nil, fmt.Errorf("error instantiating service: %v", err)
	}

	return &Handler{
		logger:  logger,
		service: svc,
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
		return fmt.Errorf("error writing response %v", err)
	}

	return nil
}

func (h *Handler) addEvent(w http.ResponseWriter, r *http.Request) {
	event := &Event{}
	if err := json.NewDecoder(r.Body).Decode(event); err != nil {
		h.logger.Error("Unable to decode request body in handler.addEvent", "error", err)
		writeResponse(w, http.StatusBadRequest, "Payload in the wrong format")
		return
	}

	// check event type value
	if event.EventType != pageViewEventType && event.EventType != productClickEventType &&
		event.EventType != addToCartEventType && event.EventType != purchaseEventType {

		h.logger.Error("Invalid event_type value")
		writeResponse(w, http.StatusBadRequest, "Invalid event_type value")
		return
	}

	if err := h.service.AddEvent(r.Context(), event); err != nil {
		h.logger.Error("Error in handler.addEvent", "error", err)

		if err := writeResponse(w, http.StatusInternalServerError, "error adding event"); err != nil {
			h.logger.Error(err.Error())
		}
		return
	}

	if err := writeResponse(w, http.StatusOK, "ok"); err != nil {
		h.logger.Error(err.Error())
	}
}
