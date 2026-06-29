package limiter

// tbState holds the mutable per-key state for a token bucket.
type tbState struct {
	tokens     float64 // current available tokens
	lastRefill int64   // unix nanoseconds of last refill; avoids time.Time allocation per call
}

// tokenBucketLimiter implements RateLimiter using the Token Bucket algorithm.
type tokenBucketLimiter struct {
	cfg   Config
	store store
}

func newTokenBucketLimiter(cfg Config) *tokenBucketLimiter {
	return &tokenBucketLimiter{cfg: cfg}
}

// TryAcquire returns true if a token is available for key, false if the bucket is empty.
// It refills tokens proportional to elapsed time since the last call for this key.
func (l *tokenBucketLimiter) TryAcquire(key string) bool {
	now := l.cfg.Clock.Now()
	nowNano := now.UnixNano()

	e := l.store.get(key, func() any {
		return &tbState{
			tokens:     float64(l.cfg.BurstSize),
			lastRefill: nowNano,
		}
	})

	e.mu.Lock()
	defer e.mu.Unlock()

	s := e.state.(*tbState)

	// refill tokens based on how much time has passed since last call
	elapsed := float64(nowNano-s.lastRefill) / 1e9 // seconds
	s.tokens += float64(l.cfg.Rate) * elapsed
	if s.tokens > float64(l.cfg.BurstSize) {
		s.tokens = float64(l.cfg.BurstSize)
	}
	s.lastRefill = nowNano

	if s.tokens >= 1.0 {
		s.tokens--
		return true
	}
	return false
}
