package utils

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
			gotCorrelationID = r.Context().Value(CorrelationIDKey)
		})

		req := httptest.NewRequest(http.MethodGet, "/v1/health", nil)
		req.Header.Set("X-Request-ID", requestID)
		recorder := httptest.NewRecorder()

		CorrelationMiddleware(next).ServeHTTP(recorder, req)

		assert.Equal(t, gotCorrelationID, requestID)
	})

	t.Run("generates request ID when missing", func(t *testing.T) {
		var gotCorrelationID any
		next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			gotCorrelationID = r.Context().Value(CorrelationIDKey)
		})

		req := httptest.NewRequest(http.MethodGet, "/v1/health", nil)
		recorder := httptest.NewRecorder()

		CorrelationMiddleware(next).ServeHTTP(recorder, req)

		correlationID, ok := gotCorrelationID.(string)
		_, err := uuid.Parse(correlationID)

		assert.True(t, ok)
		assert.NoError(t, err)
	})
}

func TestDurationMetricMiddleware(t *testing.T) {
	ResetMetrics()

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodPost, "/v1/events", nil)
	recorder := httptest.NewRecorder()

	DurationMetricMiddleware(next).ServeHTTP(recorder, req)

	assert.Equal(t, 1, testutil.CollectAndCount(IngestRequestDuration))
}

func TestRateLimitMiddleware(t *testing.T) {
	limiter := NewTenantLimiter(1, 1)
	calls := 0

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.WriteHeader(http.StatusOK)
	})

	handler := RateLimitMiddleware(limiter, next)

	t.Run("success", func(t *testing.T) {
		req1 := httptest.NewRequest(http.MethodPost, "/v1/events", nil)
		req1.Header.Set("X-Tenant-ID", "tenant-rate-limit")
		recorder1 := httptest.NewRecorder()
		handler.ServeHTTP(recorder1, req1)

		assert.Equal(t, http.StatusOK, recorder1.Code)
		assert.Equal(t, 1, calls)
	})

	t.Run("retry after", func(t *testing.T) {
		req2 := httptest.NewRequest(http.MethodPost, "/v1/events", nil)
		req2.Header.Set("X-Tenant-ID", "tenant-rate-limit")
		recorder2 := httptest.NewRecorder()
		handler.ServeHTTP(recorder2, req2)

		assert.Equal(t, http.StatusTooManyRequests, recorder2.Code)
		assert.Equal(t, "1", recorder2.Header().Get("Retry-After"))
		assert.Equal(t, 1, calls)
	})
}
