package utils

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
		rate       = 5
		goroutines = 500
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
	assert.Equal(t, allowedCount, burst, "allowed requests should not exceed burst under concurrent load")

	limiter.locker.RLock()
	assert.Len(t, limiter.buckets, 1, "only one bucket should exist for the tenant")
	bucket := limiter.buckets[tenantID]
	limiter.locker.RUnlock()

	assert.NotNil(t, bucket)
	bucket.mu.Lock()
	tokens := bucket.tokens
	lastRefill := bucket.lastRefill
	bucket.mu.Unlock()

	assert.Equal(t, int(tokens), 0)
	assert.WithinDuration(t, time.Now(), lastRefill, time.Second)
}
