package utils

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
)

const CorrelationIDKey string = "correlationID"

func CorrelationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		correlationID := r.Header.Get("X-Request-ID")

		if correlationID == "" {
			correlationID = uuid.NewString()
		}

		ctx := context.WithValue(r.Context(), CorrelationIDKey, correlationID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func DurationMetricMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		next.ServeHTTP(w, r)

		IngestRequestDuration.
			WithLabelValues(r.URL.Path).
			Observe(time.Since(start).Seconds())
	})
}

func RateLimitMiddleware(limiter *TenantLimiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tenantID := r.Header.Get("X-Tenant-ID")
		if tenantID == "" {
			http.Error(w, "missing tenant id", http.StatusBadRequest)
			return
		}

		allowed, retryAfter := limiter.Allow(tenantID)
		if !allowed {
			// increase counter
			RateLimitRejections.WithLabelValues(tenantID).Inc()

			seconds := int(retryAfter.Seconds())
			if seconds <= 0 {
				seconds = 1
			}

			w.Header().Set("Retry-After", strconv.Itoa(seconds))
			http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}
