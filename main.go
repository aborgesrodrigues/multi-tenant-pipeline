package main

import (
	"net/http"
	"time"
)

func main() {
	logger := NewLogger()

	handler := NewHandler(logger)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", handler.health)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  5 * time.Second,  // TODO: needs to be changed?
		WriteTimeout: 5 * time.Second,  // TODO: needs to be changed?
		IdleTimeout:  15 * time.Second, // TODO: needs to be changed?
	}

	logger.Info("starting server")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("could not start the server, error: %v", err)
		panic("could not start the server")
	}
}
