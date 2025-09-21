package mcp

import (
	"sync"
	"time"
)

// TokenBucketRateLimiter implements a token bucket rate limiter
type TokenBucketRateLimiter struct {
	mu         sync.RWMutex
	buckets    map[string]*TokenBucket
	capacity   int
	refillRate time.Duration
	maxTokens  int
}

// TokenBucket represents a token bucket for rate limiting
type TokenBucket struct {
	tokens     int
	capacity   int
	lastRefill time.Time
	refillRate time.Duration
}

// NewTokenBucketRateLimiter creates a new token bucket rate limiter
func NewTokenBucketRateLimiter(capacity int, refillRate time.Duration) *TokenBucketRateLimiter {
	return &TokenBucketRateLimiter{
		buckets:    make(map[string]*TokenBucket),
		capacity:   capacity,
		refillRate: refillRate,
		maxTokens:  capacity,
	}
}

// Allow checks if a request is allowed for the given session ID
func (rl *TokenBucketRateLimiter) Allow(sessionID string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	bucket, exists := rl.buckets[sessionID]
	if !exists {
		bucket = &TokenBucket{
			tokens:     rl.capacity,
			capacity:   rl.capacity,
			lastRefill: time.Now(),
			refillRate: rl.refillRate,
		}
		rl.buckets[sessionID] = bucket
	}

	// Refill tokens
	now := time.Now()
	elapsed := now.Sub(bucket.lastRefill)
	tokensToAdd := int(elapsed / bucket.refillRate)

	if tokensToAdd > 0 {
		bucket.tokens = min(bucket.capacity, bucket.tokens+tokensToAdd)
		bucket.lastRefill = now
	}

	// Check if request is allowed
	if bucket.tokens > 0 {
		bucket.tokens--
		return true
	}

	return false
}

// Reset resets the rate limiter for a specific session
func (rl *TokenBucketRateLimiter) Reset(sessionID string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	delete(rl.buckets, sessionID)
}

// GetStatus returns the current status of a session's rate limit
func (rl *TokenBucketRateLimiter) GetStatus(sessionID string) RateLimitStatus {
	rl.mu.RLock()
	defer rl.mu.RUnlock()

	bucket, exists := rl.buckets[sessionID]
	if !exists {
		return RateLimitStatus{
			Remaining: rl.capacity,
			Capacity:  rl.capacity,
			ResetTime: time.Now().Add(rl.refillRate),
		}
	}

	return RateLimitStatus{
		Remaining: bucket.tokens,
		Capacity:  bucket.capacity,
		ResetTime: bucket.lastRefill.Add(rl.refillRate),
	}
}

// RateLimitStatus represents the current rate limit status
type RateLimitStatus struct {
	Remaining int       `json:"remaining"`
	Capacity  int       `json:"capacity"`
	ResetTime time.Time `json:"reset_time"`
}

// SlidingWindowRateLimiter implements a sliding window rate limiter
type SlidingWindowRateLimiter struct {
	mu      sync.RWMutex
	windows map[string]*SlidingWindow
	limit   int
	window  time.Duration
}

// SlidingWindow represents a sliding window for rate limiting
type SlidingWindow struct {
	requests []time.Time
	limit    int
	window   time.Duration
}

// NewSlidingWindowRateLimiter creates a new sliding window rate limiter
func NewSlidingWindowRateLimiter(limit int, window time.Duration) *SlidingWindowRateLimiter {
	return &SlidingWindowRateLimiter{
		windows: make(map[string]*SlidingWindow),
		limit:   limit,
		window:  window,
	}
}

// Allow checks if a request is allowed for the given session ID
func (rl *SlidingWindowRateLimiter) Allow(sessionID string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	window, exists := rl.windows[sessionID]
	if !exists {
		window = &SlidingWindow{
			requests: make([]time.Time, 0),
			limit:    rl.limit,
			window:   rl.window,
		}
		rl.windows[sessionID] = window
	}

	now := time.Now()
	cutoff := now.Add(-window.window)

	// Remove old requests outside the window
	validRequests := make([]time.Time, 0)
	for _, req := range window.requests {
		if req.After(cutoff) {
			validRequests = append(validRequests, req)
		}
	}
	window.requests = validRequests

	// Check if request is allowed
	if len(window.requests) < window.limit {
		window.requests = append(window.requests, now)
		return true
	}

	return false
}

// Reset resets the rate limiter for a specific session
func (rl *SlidingWindowRateLimiter) Reset(sessionID string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	delete(rl.windows, sessionID)
}

// AdaptiveRateLimiter implements an adaptive rate limiter
type AdaptiveRateLimiter struct {
	mu          sync.RWMutex
	sessions    map[string]*AdaptiveSession
	baseLimit   int
	window      time.Duration
	maxLimit    int
	minLimit    int
	adaptFactor float64
}

// AdaptiveSession represents an adaptive session
type AdaptiveSession struct {
	currentLimit  int
	requests      []time.Time
	errors        []time.Time
	successRate   float64
	lastAdaptTime time.Time
}

// NewAdaptiveRateLimiter creates a new adaptive rate limiter
func NewAdaptiveRateLimiter(baseLimit int, window time.Duration, maxLimit, minLimit int) *AdaptiveRateLimiter {
	return &AdaptiveRateLimiter{
		sessions:    make(map[string]*AdaptiveSession),
		baseLimit:   baseLimit,
		window:      window,
		maxLimit:    maxLimit,
		minLimit:    minLimit,
		adaptFactor: 0.1,
	}
}

// Allow checks if a request is allowed and adapts the limit based on success rate
func (rl *AdaptiveRateLimiter) Allow(sessionID string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	session, exists := rl.sessions[sessionID]
	if !exists {
		session = &AdaptiveSession{
			currentLimit:  rl.baseLimit,
			requests:      make([]time.Time, 0),
			errors:        make([]time.Time, 0),
			successRate:   1.0,
			lastAdaptTime: time.Now(),
		}
		rl.sessions[sessionID] = session
	}

	now := time.Now()
	cutoff := now.Add(-rl.window)

	// Clean old requests and errors
	session.requests = filterTimeSlice(session.requests, cutoff)
	session.errors = filterTimeSlice(session.errors, cutoff)

	// Adapt limit based on success rate
	if now.Sub(session.lastAdaptTime) > rl.window {
		rl.adaptLimit(session)
		session.lastAdaptTime = now
	}

	// Check if request is allowed
	if len(session.requests) < session.currentLimit {
		session.requests = append(session.requests, now)
		return true
	}

	return false
}

// RecordError records an error for adaptive rate limiting
func (rl *AdaptiveRateLimiter) RecordError(sessionID string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	session, exists := rl.sessions[sessionID]
	if exists {
		session.errors = append(session.errors, time.Now())
	}
}

// Reset resets the rate limiter for a specific session
func (rl *AdaptiveRateLimiter) Reset(sessionID string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	delete(rl.sessions, sessionID)
}

// adaptLimit adapts the rate limit based on success rate
func (rl *AdaptiveRateLimiter) adaptLimit(session *AdaptiveSession) {
	totalRequests := len(session.requests)
	totalErrors := len(session.errors)

	if totalRequests > 0 {
		session.successRate = float64(totalRequests-totalErrors) / float64(totalRequests)
	} else {
		session.successRate = 1.0
	}

	// Adjust limit based on success rate
	if session.successRate > 0.95 {
		// High success rate, increase limit
		newLimit := int(float64(session.currentLimit) * (1.0 + rl.adaptFactor))
		session.currentLimit = min(newLimit, rl.maxLimit)
	} else if session.successRate < 0.8 {
		// Low success rate, decrease limit
		newLimit := int(float64(session.currentLimit) * (1.0 - rl.adaptFactor))
		session.currentLimit = max(newLimit, rl.minLimit)
	}
}

// Helper functions

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func filterTimeSlice(slice []time.Time, cutoff time.Time) []time.Time {
	result := make([]time.Time, 0)
	for _, t := range slice {
		if t.After(cutoff) {
			result = append(result, t)
		}
	}
	return result
}
