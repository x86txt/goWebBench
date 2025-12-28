package loadtest

import (
	"context"
	"sync"
	"time"
)

// RateLimiter controls the rate of operations using a token bucket algorithm.
type RateLimiter struct {
	mu sync.Mutex

	rate     float64   // tokens per second
	capacity float64   // max burst size
	tokens   float64   // current token count
	lastTime time.Time // last token refill time
}

// NewRateLimiter creates a rate limiter with the given rate (tokens/second).
// If rate <= 0, the limiter allows unlimited throughput.
func NewRateLimiter(rate float64) *RateLimiter {
	if rate <= 0 {
		return nil // nil limiter means unlimited
	}
	return &RateLimiter{
		rate:     rate,
		capacity: rate, // burst capacity equals one second of tokens
		tokens:   rate, // start full
		lastTime: time.Now(),
	}
}

// Wait blocks until a token is available or the context is cancelled.
// Returns nil on success, context error on cancellation.
func (rl *RateLimiter) Wait(ctx context.Context) error {
	if rl == nil {
		return nil // unlimited
	}

	for {
		rl.mu.Lock()
		now := time.Now()
		elapsed := now.Sub(rl.lastTime).Seconds()
		rl.tokens += elapsed * rl.rate
		if rl.tokens > rl.capacity {
			rl.tokens = rl.capacity
		}
		rl.lastTime = now

		if rl.tokens >= 1.0 {
			rl.tokens -= 1.0
			rl.mu.Unlock()
			return nil
		}

		// Calculate wait time for next token
		deficit := 1.0 - rl.tokens
		waitDuration := time.Duration(deficit/rl.rate*1e9) * time.Nanosecond
		rl.mu.Unlock()

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(waitDuration):
			// try again
		}
	}
}

// TryAcquire attempts to acquire a token without blocking.
// Returns true if a token was acquired, false otherwise.
func (rl *RateLimiter) TryAcquire() bool {
	if rl == nil {
		return true // unlimited
	}

	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(rl.lastTime).Seconds()
	rl.tokens += elapsed * rl.rate
	if rl.tokens > rl.capacity {
		rl.tokens = rl.capacity
	}
	rl.lastTime = now

	if rl.tokens >= 1.0 {
		rl.tokens -= 1.0
		return true
	}
	return false
}
