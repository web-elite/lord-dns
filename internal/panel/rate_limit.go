package panel

import (
	"sync"
	"time"
)

type rateEntry struct {
	count int
	start time.Time
	last time.Time
}

type requestLimiter struct {
	mu sync.Mutex
	entries map[string]rateEntry
	limit int
	window time.Duration
	maxEntries int
}

func newRequestLimiter(limit int, window time.Duration, maxEntries int) *requestLimiter {
	return &requestLimiter{entries: make(map[string]rateEntry), limit: limit, window: window, maxEntries: maxEntries}
}

func (l *requestLimiter) Allow(key string) bool {
	if key == "" { key = "unknown" }
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()

	entry, exists := l.entries[key]
	if !exists {
		if len(l.entries) >= l.maxEntries {
			for k, value := range l.entries {
				if now.Sub(value.last) > l.window*2 { delete(l.entries, k) }
			}
			if len(l.entries) >= l.maxEntries { return false }
		}
		entry = rateEntry{start: now, last: now}
	}
	if now.Sub(entry.start) >= l.window {
		entry = rateEntry{start: now, last: now}
	}
	entry.last = now
	entry.count++
	l.entries[key] = entry
	return entry.count <= l.limit
}
