package battery

import (
	"context"
	"sync"
	"time"

	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
	devicedomain "github.com/cheng-alvin/esplanade/server/devices"
)

// DeviceDirectory answers whether a device exists and belongs to a user.
type DeviceDirectory interface {
	Owns(ctx context.Context, userID, deviceID string) (bool, error)
	PruneStale(now time.Time)
}

// CachedDirectory wraps a DeviceDirectory and caches positive answers for a TTL.
// Negative answers are never cached so newly paired devices work immediately.
type CachedDirectory struct {
	inner DeviceDirectory
	cache map[string]cachedEntry
	ttl   time.Duration
	mu    sync.RWMutex
}

type cachedEntry struct {
	found    bool
	expires  time.Time
}

func NewCachedDirectory(inner DeviceDirectory, ttl time.Duration) *CachedDirectory {
	return &CachedDirectory{
		inner: inner,
		cache: make(map[string]cachedEntry),
		ttl:   ttl,
	}
}

func (c *CachedDirectory) Owns(ctx context.Context, userID, deviceID string) (bool, error) {
	key := userID + ":" + deviceID

	c.mu.RLock()
	entry, ok := c.cache[key]
	c.mu.RUnlock()

	if ok && time.Now().Before(entry.expires) {
		return entry.found, nil
	}

	found, err := c.inner.Owns(ctx, userID, deviceID)
	if err != nil {
		return false, err
	}

	c.mu.Lock()
	c.cache[key] = cachedEntry{found: found, expires: time.Now().Add(c.ttl)}
	c.mu.Unlock()

	return found, nil
}

func (c *CachedDirectory) PruneStale(now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for key, entry := range c.cache {
		if entry.expires.Before(now) {
			delete(c.cache, key)
		}
	}
	c.inner.PruneStale(now)
}

// DirectDirectory is an adapter over devices.Store that returns
// (userID, deviceID) as (string, string) for the battery handler's interface.
type DirectDirectory struct {
	Store *devicedomain.Store
}

func (d *DirectDirectory) Owns(ctx context.Context, userIDStr, deviceIDStr string) (bool, error) {
	userID, err := esmongo.ParseObjectID(userIDStr)
	if err != nil {
		return false, nil
	}
	deviceID, err := esmongo.ParseObjectID(deviceIDStr)
	if err != nil {
		return false, nil
	}

	_, err = d.Store.GetByID(ctx, userID, deviceID)
	if err != nil {
		if err == esmongo.ErrNotFound {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// PruneStale is a no-op since there is no cache to prune.
func (d *DirectDirectory) PruneStale(now time.Time) {}