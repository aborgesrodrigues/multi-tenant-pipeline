package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
)

type Handler struct {
	Logger *slog.Logger
}

func NewHandler(logger *slog.Logger) *Handler {
	return &Handler{
		Logger: logger,
	}
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := writeResponse(w, http.StatusOK, "ok"); err != nil {
		h.Logger.Error(err.Error())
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
