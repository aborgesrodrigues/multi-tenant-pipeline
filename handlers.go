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
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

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
