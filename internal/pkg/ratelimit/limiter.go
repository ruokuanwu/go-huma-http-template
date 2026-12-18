package ratelimit

import (
	"sync"
	"time"
)

type bucket struct {
	count int
	reset time.Time
}

type Limiter struct {
	maxAttempts int
	window      time.Duration
	maxKeys     int
	mu          sync.Mutex
	entries     map[string]bucket
	active      chan struct{}
}

func New(maxAttempts int, window time.Duration, maxKeys, concurrency int) *Limiter {
	return &Limiter{
		maxAttempts: maxAttempts,
		window:      window,
		maxKeys:     maxKeys,
		entries:     make(map[string]bucket),
		active:      make(chan struct{}, concurrency),
	}
}

// TryAcquire counts attempts even when all concurrency slots are busy.
// On success, call release exactly once when the work finishes.
func (l *Limiter) TryAcquire(key string) (release func(), ok bool) {
	if !l.allowAttempt(key, time.Now()) {
		return nil, false
	}
	select {
	case l.active <- struct{}{}:
		return func() { <-l.active }, true
	default:
		return nil, false
	}
}

func (l *Limiter) allowAttempt(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	for k, entry := range l.entries {
		if !now.Before(entry.reset) {
			delete(l.entries, k)
		}
	}
	entry, exists := l.entries[key]
	if (!exists && len(l.entries) >= l.maxKeys) || entry.count >= l.maxAttempts {
		return false
	}
	if !exists {
		entry.reset = now.Add(l.window)
	}
	entry.count++
	l.entries[key] = entry
	return true
}
