package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	RegisterMetrics()
	logger := NewLogger()

	handler, err := NewHandler(logger)
	if err != nil {
		logger.Error("error instantiating handler", "error", err)
		panic("error instantiating handler")
	}

	// add routes
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health", handler.health)
	mux.HandleFunc("POST /v1/events", handler.addEvent)
	mux.HandleFunc("POST /v1/events/batch", handler.addEventBatch)
	mux.Handle("/metrics", promhttp.Handler())

	limiter := NewTenantLimiter(1000, 2000)

	// set middlewares
	middlewareMux := durationMetricMiddleware(
		rateLimitMiddleware(
			limiter,
			correlationMiddleware(mux),
		),
	)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      middlewareMux,
		ReadTimeout:  5 * time.Second,  // TODO: needs to be changed?
		WriteTimeout: 5 * time.Second,  // TODO: needs to be changed?
		IdleTimeout:  15 * time.Second, // TODO: needs to be changed?
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		logger.Info("starting server")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("could not start the server, error", "error", err)
			panic("could not start the server")
		}
	}()

	// block until receice the SIGTERM signal
	<-stop
	logger.Info("shutdown signal received")
	logger.Info("initiating graceful shutdown")

	// max timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Graceful shutdown
	if err := server.Shutdown(ctx); err != nil {
		logger.Info("graceful shutdown failed", "error", err)
		if err := server.Close(); err != nil {
			logger.Info("forced close failed", "error", err)
		}
	}

	if err := handler.shutdown(ctx); err != nil {
		logger.Error("error shutting down handler", "error", err)
	}
}
