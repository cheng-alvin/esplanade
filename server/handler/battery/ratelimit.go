package battery

import (
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// DeviceLimiter is a per-device rate limiter. Idle entries are pruned when
// PruneStale is called with a time earlier than all last-seen times.
type DeviceLimiter struct {
	mu    sync.RWMutex
	limiters map[string]*limiterEntry
	lim    rate.Limit
	burst  int
}

type limiterEntry struct {
	limiter *rate.Limiter
	lastSeen time.Time
}

func NewDeviceLimiter(lim float64, burst int) *DeviceLimiter {
	return &DeviceLimiter{
		limiters: make(map[string]*limiterEntry),
		lim:      rate.Limit(lim),
		burst:    burst,
	}
}

func (l *DeviceLimiter) Allow(deviceID string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	entry, ok := l.limiters[deviceID]
	if !ok {
		entry = &limiterEntry{
			limiter:  rate.NewLimiter(l.lim, l.burst),
			lastSeen: time.Now(),
		}
		l.limiters[deviceID] = entry
	}
	entry.lastSeen = time.Now()
	return entry.limiter.Allow()
}

func (l *DeviceLimiter) PruneStale(olderThan time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()

	for id, entry := range l.limiters {
		if entry.lastSeen.Before(olderThan) {
			delete(l.limiters, id)
		}
	}
}

func (l *DeviceLimiter) Close() {
	// No resources to clean up currently
}