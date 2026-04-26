package main

import (
	"net/http"
	"time"
)

func main() {
	logger := NewLogger()

	handler, err := NewHandler(logger)
	if err != nil {
		logger.Error("error instantiating handler: %w", err)
		panic("error instantiating handler")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health", handler.health)
	mux.HandleFunc("POST /v1/events", handler.addEvent)
	mux.HandleFunc("POST /v1/events/batch", handler.addEventBatch)
	// mux.Handle("/metrics", promhttp.Handler())

	middlewareMux := correlationMiddleware(mux)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      middlewareMux,
		ReadTimeout:  5 * time.Second,  // TODO: needs to be changed?
		WriteTimeout: 5 * time.Second,  // TODO: needs to be changed?
		IdleTimeout:  15 * time.Second, // TODO: needs to be changed?
	}

	logger.Info("starting server")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("could not start the server, error: %w", err)
		panic("could not start the server")
	}
}
