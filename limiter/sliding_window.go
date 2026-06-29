package limiter

import (
	"sort"
	"time"
)

// swState holds the mutable per-key state for a sliding window log.
type swState struct {
	log []time.Time // timestamps of all accepted requests within the current window
}

// slidingWindowLimiter implements RateLimiter using the Sliding Window Log algorithm.
type slidingWindowLimiter struct {
	cfg   Config
	store store
}

func newSlidingWindowLimiter(cfg Config) *slidingWindowLimiter {
	return &slidingWindowLimiter{cfg: cfg}
}

// TryAcquire returns true if the number of requests in the current window is below Rate.
// It evicts timestamps older than the window before checking.
func (l *slidingWindowLimiter) TryAcquire(key string) bool {
	now := l.cfg.Clock.Now()

	e := l.store.get(key, func() any {
		return &swState{}
	})

	e.mu.Lock()
	defer e.mu.Unlock()

	s := e.state.(*swState)

	// evict all timestamps that have fallen outside the window
	cutoff := now.Add(-l.cfg.WindowSize)
	idx := sort.Search(len(s.log), func(i int) bool {
		return s.log[i].After(cutoff)
	})
	s.log = s.log[idx:]

	if len(s.log) < l.cfg.Rate {
		s.log = append(s.log, now)
		return true
	}
	return false
}
