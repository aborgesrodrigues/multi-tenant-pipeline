package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
)

func TestCorrelationMiddleware(t *testing.T) {
	t.Run("uses incoming request ID", func(t *testing.T) {
		const requestID = "request-id-123"

		var gotCorrelationID any
		next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			gotCorrelationID = r.Context().Value(correlationIDKey)
		})

		req := httptest.NewRequest(http.MethodGet, "/v1/health", nil)
		req.Header.Set("X-Request-ID", requestID)
		recorder := httptest.NewRecorder()

		correlationMiddleware(next).ServeHTTP(recorder, req)

		assert.Equal(t, gotCorrelationID, requestID)
	})

	t.Run("generates request ID when missing", func(t *testing.T) {
		var gotCorrelationID any
		next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			gotCorrelationID = r.Context().Value(correlationIDKey)
		})

		req := httptest.NewRequest(http.MethodGet, "/v1/health", nil)
		recorder := httptest.NewRecorder()

		correlationMiddleware(next).ServeHTTP(recorder, req)

		correlationID, ok := gotCorrelationID.(string)
		_, err := uuid.Parse(correlationID)

		assert.True(t, ok)
		assert.NoError(t, err)
	})
}

func TestDurationMetricMiddleware(t *testing.T) {
	resetMetrics()

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodPost, "/v1/events", nil)
	recorder := httptest.NewRecorder()

	durationMetricMiddleware(next).ServeHTTP(recorder, req)

	assert.Equal(t, 1, testutil.CollectAndCount(IngestRequestDuration))
}
