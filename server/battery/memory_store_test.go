package battery

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestMemoryStore_FirstWriteApplies(t *testing.T) {
	store := NewMemoryStore(nil)
	rec := Record{UserID: "u1", DeviceID: "d1", TS: 100, Payload: []byte("test")}

	result, err := store.Merge(context.Background(), rec)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Applied {
		t.Error("expected Applied=true for first write")
	}
	if result.CurrentTS != 100 {
		t.Errorf("CurrentTS = %d, want 100", result.CurrentTS)
	}

	got, ok, err := store.Get(context.Background(), "u1", "d1")
	if err != nil {
		t.Fatalf("Get error: %v", err)
	}
	if !ok {
		t.Fatal("expected record to exist")
	}
	if got.TS != 100 {
		t.Errorf("stored TS = %d, want 100", got.TS)
	}
}

func TestMemoryStore_NewerWins(t *testing.T) {
	store := NewMemoryStore(nil)
	rec1 := Record{UserID: "u1", DeviceID: "d1", TS: 100, Payload: []byte("old")}

	_, _ = store.Merge(context.Background(), rec1)

	rec2 := Record{UserID: "u1", DeviceID: "d1", TS: 200, Payload: []byte("new")}
	result, err := store.Merge(context.Background(), rec2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Applied {
		t.Error("expected Applied=true for newer write")
	}
	if result.CurrentTS != 200 {
		t.Errorf("CurrentTS = %d, want 200", result.CurrentTS)
	}

	got, _, _ := store.Get(context.Background(), "u1", "d1")
	if string(got.Payload) != "new" {
		t.Errorf("payload = %q, want 'new'", got.Payload)
	}
}

func TestMemoryStore_OlderAndEqualLose(t *testing.T) {
	store := NewMemoryStore(nil)
	rec1 := Record{UserID: "u1", DeviceID: "d1", TS: 100, Payload: []byte("current")}
	_, _ = store.Merge(context.Background(), rec1)

	// older write
	recOld := Record{UserID: "u1", DeviceID: "d1", TS: 50, Payload: []byte("stale")}
	result, err := store.Merge(context.Background(), recOld)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Applied {
		t.Error("expected Applied=false for older write")
	}
	if result.CurrentTS != 100 {
		t.Errorf("CurrentTS = %d, want 100", result.CurrentTS)
	}

	got, _, _ := store.Get(context.Background(), "u1", "d1")
	if string(got.Payload) != "current" {
		t.Errorf("payload = %q, want 'current'", got.Payload)
	}

	// equal TS (duplicate)
	recDup := Record{UserID: "u1", DeviceID: "d1", TS: 100, Payload: []byte("dup")}
	result, err = store.Merge(context.Background(), recDup)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Applied {
		t.Error("expected Applied=false for equal TS (duplicate)")
	}
	if result.CurrentTS != 100 {
		t.Errorf("CurrentTS = %d, want 100", result.CurrentTS)
	}
}

func TestMemoryStore_UserIsolation(t *testing.T) {
	store := NewMemoryStore(nil)

	rec1 := Record{UserID: "u1", DeviceID: "d1", TS: 100, Payload: []byte("u1d1")}
	rec2 := Record{UserID: "u2", DeviceID: "d1", TS: 100, Payload: []byte("u2d1")}
	rec3 := Record{UserID: "u1", DeviceID: "d2", TS: 100, Payload: []byte("u1d2")}

	_, _ = store.Merge(context.Background(), rec1)
	_, _ = store.Merge(context.Background(), rec2)
	_, _ = store.Merge(context.Background(), rec3)

	got1, ok1, _ := store.Get(context.Background(), "u1", "d1")
	if !ok1 || string(got1.Payload) != "u1d1" {
		t.Errorf("u1/d1 = %q, ok=%v, want 'u1d1', true", got1.Payload, ok1)
	}

	got2, ok2, _ := store.Get(context.Background(), "u2", "d1")
	if !ok2 || string(got2.Payload) != "u2d1" {
		t.Errorf("u2/d1 = %q, ok=%v, want 'u2d1', true", got2.Payload, ok2)
	}

	got3, ok3, _ := store.Get(context.Background(), "u1", "d2")
	if !ok3 || string(got3.Payload) != "u1d2" {
		t.Errorf("u1/d2 = %q, ok=%v, want 'u1d2', true", got3.Payload, ok3)
	}

	// cross-user lookup
	_, okCross, _ := store.Get(context.Background(), "u1", "d1")
	if okCross {
		t.Error("u1 should not be able to read u2/d1")
	}
}

func TestMemoryStore_ListByUserOrderingAndCopySafety(t *testing.T) {
	store := NewMemoryStore(nil)

	_ = store.Merge(context.Background(), Record{UserID: "u1", DeviceID: "d3", TS: 300, Payload: []byte("p3")})
	_ = store.Merge(context.Background(), Record{UserID: "u1", DeviceID: "d1", TS: 100, Payload: []byte("p1")})
	_ = store.Merge(context.Background(), Record{UserID: "u1", DeviceID: "d2", TS: 200, Payload: []byte("p2")})

	records, err := store.ListByUser(context.Background(), "u1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(records) != 3 {
		t.Fatalf("expected 3 records, got %d", len(records))
	}

	// sorted by DeviceID ascending
	if records[0].DeviceID != "d1" || records[1].DeviceID != "d2" || records[2].DeviceID != "d3" {
		t.Errorf("records not sorted by DeviceID: %v", records)
	}

	// mutate returned slice and payload
	records[0].DeviceID = "modified"
	records[0].Payload[0] = 'X'
	records[1].Payload = append(records[1].Payload, 0)

	// verify underlying store unchanged
	got1, _, _ := store.Get(context.Background(), "u1", "d1")
	if got1.DeviceID != "d1" || got1.Payload[0] != 'p' {
		t.Error("mutation leaked to store (DeviceID or Payload)")
	}
}

func TestMemoryStore_Purge(t *testing.T) {
	store := NewMemoryStore(nil)
	_ = store.Merge(context.Background(), Record{UserID: "u1", DeviceID: "d1", TS: 100})

	if err := store.Purge(context.Background(), "u1", "d1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, ok, _ := store.Get(context.Background(), "u1", "d1")
	if ok {
		t.Error("expected record to be deleted after Purge")
	}
}

func TestMemoryStore_PurgeUser(t *testing.T) {
	store := NewMemoryStore(nil)
	_ = store.Merge(context.Background(), Record{UserID: "u1", DeviceID: "d1", TS: 100})
	_ = store.Merge(context.Background(), Record{UserID: "u1", DeviceID: "d2", TS: 100})
	_ = store.Merge(context.Background(), Record{UserID: "u2", DeviceID: "d1", TS: 100})

	if err := store.PurgeUser(context.Background(), "u1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, ok1, _ := store.Get(context.Background(), "u1", "d1")
	if ok1 {
		t.Error("expected u1/d1 to be deleted")
	}
	_, ok2, _ := store.Get(context.Background(), "u1", "d2")
	if ok2 {
		t.Error("expected u1/d2 to be deleted")
	}

	_, ok3, _ := store.Get(context.Background(), "u2", "d1")
	if !ok3 {
		t.Error("expected u2/d1 to still exist")
	}
}

func TestMemoryStore_DeleteExpired(t *testing.T) {
	clock := newFakeClock()
	store := NewMemoryStore(clock.Now)

	// first write at time 0
	_ = store.Merge(context.Background(), Record{UserID: "u1", DeviceID: "d1", TS: 100})
	clock.advance(5 * time.Minute)
	_ = store.Merge(context.Background(), Record{UserID: "u2", DeviceID: "d1", TS: 100})

	// records have ReceivedAt at those times
	// delete anything older than 10m (now - 10m when now = 15m)
	removed, err := store.DeleteExpired(context.Background(), clock.Now().Add(-10*time.Minute))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// u1 record at 0m should be deleted, u2 at 5m within bound
	if removed != 1 {
		t.Errorf("expected 1 removed, got %d", removed)
	}

	// u1/d1 should be gone
	_, ok, _ := store.Get(context.Background(), "u1", "d1")
	if ok {
		t.Error("expected u1/d1 to be expired")
	}

	// u2/d1 should remain (5m >= 15m - 10m threshold)
	_, ok, _ = store.Get(context.Background(), "u2", "d1")
	if !ok {
		t.Error("expected u2/d1 to still exist")
	}
}

func TestMemoryStore_DeleteExpiredBoundary(t *testing.T) {
	clock := newFakeClock()
	store := NewMemoryStore(clock.Now)

	// record at time 0
	_ = store.Merge(context.Background(), Record{UserID: "u1", DeviceID: "d1", TS: 100})
	// boundary: ReceivedAt exactly at olderThan should NOT be deleted
	removed, _ := store.DeleteExpired(context.Background(), clock.Now())
	if removed != 0 {
		t.Errorf("records with ReceivedAt == olderThan should not be deleted, removed %d", removed)
	}
}

func TestMemoryStore_ConcurrentMerge(t *testing.T) {
	store := NewMemoryStore(nil)
	var wg sync.WaitGroup
	var allErrors sync.Map

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			ts := int64(idx + 1) // 1..100
			_, err := store.Merge(context.Background(), Record{
				UserID:   "u1",
				DeviceID: "d1",
				TS:       ts,
				Payload:  []byte("payload"),
			})
			if err != nil {
				allErrors.Store(idx, err)
			}
		}(i)
	}
	wg.Wait()

	// check for errors
	allErrors.Range(func(key, value interface{}) bool {
		t.Errorf("goroutine %v error: %v", key, value)
		return true
	})

	// final stored TS must be max (100)
	got, _, _ := store.Get(context.Background(), "u1", "d1")
	if got.TS != 100 {
		t.Errorf("final TS = %d, want 100", got.TS)
	}
}

func TestMemoryStore_ReclaimedUserIDMapOnPurge(t *testing.T) {
	store := NewMemoryStore(nil)
	_ = store.Merge(context.Background(), Record{UserID: "u1", DeviceID: "d1", TS: 100})

	_ = store.Purge(context.Background(), "u1", "d1")

	store.mu.RLock()
	_, isEmpty := store.records["u1"]
	store.mu.RUnlock()

	if isEmpty {
		t.Error("expected empty map to be deleted after last device purged")
	}
}

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Now()}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}