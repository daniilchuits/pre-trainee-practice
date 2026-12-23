package middleware

import (
	"sync"
	"time"
)

type rateLimiter struct {
	mu       *sync.Mutex
	requests map[string][]time.Time
}

func NewRateLimiter() *rateLimiter {
	var mu sync.Mutex
	return &rateLimiter{
		mu:       &mu,
		requests: make(map[string][]time.Time),
	}
}
