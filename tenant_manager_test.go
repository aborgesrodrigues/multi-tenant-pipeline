package main

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTenantLimiter(t *testing.T) {
	const (
		tenantID   = "tenant-concurrent"
		burst      = 25
		rate       = 0.001
		goroutines = 500
		maxRefill  = 1
		maxAllowed = burst + maxRefill
	)

	limiter := NewTenantLimiter(rate, burst)

	var allowed int64
	var wg sync.WaitGroup
	wg.Add(goroutines)

	for range goroutines {
		go func() {
			defer wg.Done()
			ok, _ := limiter.Allow(tenantID)
			if ok {
				atomic.AddInt64(&allowed, 1)
			}
		}()
	}

	wg.Wait()

	allowedCount := int(atomic.LoadInt64(&allowed))
	assert.LessOrEqual(t, allowedCount, maxAllowed, "allowed requests should not exceed burst under concurrent load")
	assert.GreaterOrEqual(t, allowedCount, 1, "at least one request should be allowed")

	limiter.mu.RLock()
	assert.Len(t, limiter.buckets, 1, "only one bucket should exist for the tenant")
	bucket := limiter.buckets[tenantID]
	limiter.mu.RUnlock()

	if assert.NotNil(t, bucket) {
		bucket.mu.Lock()
		tokens := bucket.tokens
		lastRefill := bucket.lastRefill
		bucket.mu.Unlock()

		assert.GreaterOrEqual(t, tokens, float64(0))
		assert.LessOrEqual(t, tokens, float64(burst))
		assert.WithinDuration(t, time.Now(), lastRefill, time.Second)
	}
}
