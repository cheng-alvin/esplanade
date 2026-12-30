package battery

import (
	"cmp"
	"context"
	"slices"
	"sync"
	"time"
)

// MemoryStore is an in-memory Store keyed by (userID, deviceID). State is
// lost on restart by design; devices repopulate it on their next report.
type MemoryStore struct {
	mu      sync.RWMutex
	records map[string]map[string]Record
	clock   func() time.Time
}

// NewMemoryStore returns a store that stamps ReceivedAt from clock, which
// defaults to time.Now when nil.
func NewMemoryStore(clock func() time.Time) *MemoryStore {
	if clock == nil {
		clock = time.Now
	}
	return &MemoryStore{
		records: make(map[string]map[string]Record),
		clock:   clock,
	}
}

func (s *MemoryStore) Merge(_ context.Context, rec Record) (MergeResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	userDevices := s.records[rec.UserID]
	current, ok := userDevices[rec.DeviceID]
	// An equal TS is a duplicate delivery; last-write-wins by TS keeps merge
	// idempotent and commutative under any delivery order.
	if ok && rec.TS <= current.TS {
		return MergeResult{Applied: false, CurrentTS: current.TS}, nil
	}

	rec.ReceivedAt = s.clock()
	rec.Payload = cloneBytes(rec.Payload)

	if userDevices == nil {
		userDevices = make(map[string]Record)
		s.records[rec.UserID] = userDevices
	}
	userDevices[rec.DeviceID] = rec
	return MergeResult{Applied: true, CurrentTS: rec.TS}, nil
}

func (s *MemoryStore) Get(_ context.Context, userID, deviceID string) (Record, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rec, ok := s.records[userID][deviceID]
	if !ok {
		return Record{}, false, nil
	}
	return cloneRecord(rec), true, nil
}

func (s *MemoryStore) ListByUser(_ context.Context, userID string) ([]Record, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	userDevices := s.records[userID]
	records := make([]Record, 0, len(userDevices))
	for _, rec := range userDevices {
		records = append(records, cloneRecord(rec))
	}
	slices.SortFunc(records, func(a, b Record) int { return cmp.Compare(a.DeviceID, b.DeviceID) })
	return records, nil
}

func (s *MemoryStore) Purge(_ context.Context, userID, deviceID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	userDevices := s.records[userID]
	delete(userDevices, deviceID)
	if len(userDevices) == 0 {
		delete(s.records, userID)
	}
	return nil
}

func (s *MemoryStore) PurgeUser(_ context.Context, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.records, userID)
	return nil
}

func (s *MemoryStore) DeleteExpired(_ context.Context, olderThan time.Time) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	removed := 0
	for userID, userDevices := range s.records {
		for deviceID, rec := range userDevices {
			if rec.ReceivedAt.Before(olderThan) {
				delete(userDevices, deviceID)
				removed++
			}
		}
		if len(userDevices) == 0 {
			delete(s.records, userID)
		}
	}
	return removed, nil
}

// cloneRecord copies the payload so callers never share slices with the map.
func cloneRecord(rec Record) Record {
	rec.Payload = cloneBytes(rec.Payload)
	return rec
}

func cloneBytes(b []byte) []byte {
	return append([]byte(nil), b...)
}
