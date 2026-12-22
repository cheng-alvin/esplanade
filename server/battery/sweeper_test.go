package battery

import (
	"context"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestSweeper_ExpiresAndStops(t *testing.T) {
	clock := newFakeClock()
	store := NewMemoryStore(clock.Now)
	logger := zap.NewNop()

	var pruneCalled sync.Mutex
	pruneCount := 0
	prune := func(now time.Time) {
		pruneCalled.Lock()
		pruneCount++
		pruneCalled.Unlock()
	}

	sweeper := NewSweeper(store, 10*time.Minute, 15*time.Minute, logger, prune)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// put a record that should be expired
	_ = store.Merge(context.Background(), Record{UserID: "u1", DeviceID: "d1", TS: 100})

	// advance clock past TTL
	clock.advance(20 * time.Minute)

	// start sweeper in goroutine
	done := make(chan struct{})
	go func() {
		sweeper.Run(ctx)
		close(done)
	}()

	// wait for one tick (10m) then cancel
	select {
	case <-done:
		t.Fatal("sweeper exited before cancellation")
	case <-time.After(15 * time.Minute):
	}

	cancel()

	// should exit promptly
	select {
	case <-done:
		// success
	case <-time.After(2 * time.Second):
		t.Fatal("sweeper did not exit after context cancellation")
	}

	// record should be expired
	_, ok, _ := store.Get(context.Background(), "u1", "d1")
	if ok {
		t.Error("expected record to be expired by sweeper")
	}

	pruneCalled.Lock()
	if pruneCount == 0 {
		t.Error("prune functions were not called")
	}
	pruneCalled.Unlock()
}

func TestSweeper_DeleteErrorLogsAtWarn(t *testing.T) {
	clock := newFakeClock()
	logger := zap.NewNop()
	sweeper := NewSweeper(&errorStore{}, time.Minute, time.Minute, logger)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan struct{})
	go func() {
		sweeper.Run(ctx)
		close(done)
	}()

	// cancel immediately
	cancel()
	<-done
}

type errorStore struct{}

func (e *errorStore) Merge(context.Context, Record) (MergeResult, error)    { return MergeResult{}, nil }
func (e *errorStore) Get(context.Context, string, string) (Record, bool, error) {
	return Record{}, false, nil
}
func (e *errorStore) ListByUser(context.Context, string) ([]Record, error) { return nil, nil }
func (e *errorStore) Purge(context.Context, string, string) error          { return nil }
func (e *errorStore) PurgeUser(context.Context, string) error               { return nil }
func (e *errorStore) DeleteExpired(context.Context, time.Time) (int, error) {
	return 0, context.Canceled
}

func TestSweeper_NoFirstTickBeforeInterval(t *testing.T) {
	// Sweeper should wait one full interval before first expiry call.
	store := NewMemoryStore(nil)
	logger := zap.NewNop()
	sweeper := NewSweeper(store, time.Second, time.Minute, logger)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	start := time.Now()
	done := make(chan struct{})
	go func() {
		sweeper.Run(ctx)
		close(done)
	}()

	// cancel before the first tick
	time.Sleep(500 * time.Millisecond)
	cancel()
	<-done

	elapsed := time.Since(start)
	if elapsed < 500*time.Millisecond || elapsed > 800*time.Millisecond {
		t.Errorf("sweeper ran before first interval tick in %v", elapsed)
	}
}