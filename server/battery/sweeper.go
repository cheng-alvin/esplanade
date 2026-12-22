package battery

import (
	"context"
	"time"

	"go.uber.org/zap"
)

// PruneFunc lets callers prune their own caches or limiters on each sweep
// without this package importing them.
type PruneFunc func(now time.Time)

type Sweeper struct {
	store     Store
	interval  time.Duration
	recordTTL time.Duration
	logger    *zap.Logger
	prune     []PruneFunc
}

func NewSweeper(store Store, interval, recordTTL time.Duration, logger *zap.Logger, prune ...PruneFunc) *Sweeper {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Sweeper{
		store:     store,
		interval:  interval,
		recordTTL: recordTTL,
		logger:    logger,
		prune:     prune,
	}
}

// Run expires records on every interval tick until ctx is cancelled.
func (s *Sweeper) Run(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			removed, err := s.store.DeleteExpired(ctx, now.Add(-s.recordTTL))
			if err != nil {
				s.logger.Warn("deleting expired battery records", zap.Error(err))
			} else {
				s.logger.Debug("deleted expired battery records", zap.Int("removed", removed))
			}
			for _, prune := range s.prune {
				prune(now)
			}
		}
	}
}
