package battery

import (
	"context"
	"time"
)

// Record is the latest known battery state of one device. Payload is opaque
// to the server; ReceivedAt is stamped by the store on apply.
type Record struct {
	UserID     string
	DeviceID   string // the device the data describes (the origin)
	TS         int64  // origin-assigned, Unix milliseconds, monotonic per device
	Payload    []byte
	ReceivedAt time.Time
	RelayedBy  string // uploader's device ID when it differs from DeviceID, else empty
}

type MergeResult struct {
	Applied   bool
	CurrentTS int64 // the stored record's TS after the merge
}

// Store keeps the latest battery record per (UserID, DeviceID).
// Implementations keep the context parameters and error returns so a shared
// implementation can replace the in-memory one without changing callers.
type Store interface {
	Merge(ctx context.Context, rec Record) (MergeResult, error)
	Get(ctx context.Context, userID, deviceID string) (Record, bool, error)
	ListByUser(ctx context.Context, userID string) ([]Record, error)
	// Purge removes a device's record. Callers in the device revocation flow
	// must invoke it when a device is revoked or soft-deleted.
	Purge(ctx context.Context, userID, deviceID string) error
	PurgeUser(ctx context.Context, userID string) error
	DeleteExpired(ctx context.Context, olderThan time.Time) (int, error)
}
