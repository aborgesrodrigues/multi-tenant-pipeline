package main

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"
)

const correlationIDKey string = "correlationID"

func correlationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		correlationID := r.Header.Get("X-Request-ID")

		if correlationID == "" {
			correlationID = uuid.NewString()
		}

		ctx := context.WithValue(r.Context(), correlationIDKey, correlationID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func durationMetricMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		next.ServeHTTP(w, r)

		IngestRequestDuration.
			WithLabelValues(r.URL.Path).
			Observe(time.Since(start).Seconds())
	})
}
