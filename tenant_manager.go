package main

import (
	"sync"
	"time"
)

type TenantLimiter struct {
	mu      sync.RWMutex
	buckets map[string]*TokenBucket
	rate    float64
	burst   float64
}

func NewTenantLimiter(rate float64, burst float64) *TenantLimiter {
	return &TenantLimiter{
		buckets: make(map[string]*TokenBucket),
		rate:    rate,
		burst:   burst,
	}
}

func (tl *TenantLimiter) getBucket(tenantID string) *TokenBucket {
	tl.mu.RLock()
	bucket, ok := tl.buckets[tenantID]
	tl.mu.RUnlock()

	if ok {
		return bucket
	}

	tl.mu.Lock()
	defer tl.mu.Unlock()

	// Double-check locking
	if bucket, ok = tl.buckets[tenantID]; ok {
		return bucket
	}

	bucket = NewTokenBucket(tl.rate, tl.burst)
	tl.buckets[tenantID] = bucket
	return bucket
}

func (tl *TenantLimiter) Allow(tenantID string) (bool, time.Duration) {
	bucket := tl.getBucket(tenantID)
	return bucket.Allow()
}
