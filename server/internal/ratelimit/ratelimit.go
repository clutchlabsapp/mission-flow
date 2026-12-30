// Package ratelimit counts requests per key, such as a client's address,
// in memory. Counts reset when the server restarts, which is fine for
// slowing down a script; it is not a quota.
package ratelimit

import (
	"sync"
	"time"
)

// Limiter allows Limit requests per key in each Window.
type Limiter struct {
	Limit  int
	Window time.Duration
	// Now is the clock; nil means the real one.
	Now func() time.Time

	mu      sync.Mutex
	windows map[string]window
	swept   time.Time
}

type window struct {
	start time.Time
	count int
}

func (l *Limiter) now() time.Time {
	if l.Now != nil {
		return l.Now()
	}
	return time.Now()
}

// Allow counts a request and says whether it is within the limit.
func (l *Limiter) Allow(key string) bool {
	if l == nil {
		return true // no limiter set, as in tests: nothing is limited
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if l.windows == nil {
		l.windows = map[string]window{}
	}
	// Forget finished windows now and then, so the map stays the size of
	// the recent callers.
	if now.Sub(l.swept) >= l.Window {
		for k, w := range l.windows {
			if now.Sub(w.start) >= l.Window {
				delete(l.windows, k)
			}
		}
		l.swept = now
	}
	w, ok := l.windows[key]
	if !ok || now.Sub(w.start) >= l.Window {
		w = window{start: now}
	}
	w.count++
	l.windows[key] = w
	return w.count <= l.Limit
}
