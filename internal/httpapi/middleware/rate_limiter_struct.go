package middleware

import (
	"sync"
	"time"
)

type RateLimiter struct {
	mu       *sync.Mutex
	requests map[string][]time.Time
}

func NewRateLimiter() *RateLimiter {
	var mu sync.Mutex
	return &RateLimiter{
		mu:       &mu,
		requests: make(map[string][]time.Time),
	}
}

func (r *RateLimiter) allow(reqIP string, maxRequests int) bool {

	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	for i, t := range r.requests[reqIP] {
		if !t.After(now.Add(-60 * time.Second)) {
			r.requests[reqIP] = append(r.requests[reqIP][:i], r.requests[reqIP][i+1:]...)
		}
	}

	reqsCount := len(r.requests[reqIP])
	if reqsCount >= maxRequests {
		return false
	}
	r.requests[reqIP] = append(r.requests[reqIP], now)
	return true
}
