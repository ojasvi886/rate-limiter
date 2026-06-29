package limiter

import "time"

// Algorithm selects which rate-limiting algorithm a RateLimiter uses.
type Algorithm int

const (
	TokenBucket      Algorithm = iota // refills at a constant rate up to a burst capacity
	SlidingWindowLog                  // counts requests within a rolling time window
)

// Config holds all parameters needed to construct a RateLimiter.
type Config struct {
	Algorithm  Algorithm
	Rate       int           // Token Bucket: tokens added per second; Sliding Window: max requests per window
	BurstSize  int           // Token Bucket only: maximum token capacity
	WindowSize time.Duration // Sliding Window only: length of the rolling window
	Clock      Clock         // injectable clock; defaults to real wall clock if nil
}

// RateLimiter is the public interface of this library.
type RateLimiter interface {
	TryAcquire(key string) bool
}

// New constructs a RateLimiter from cfg.
// Panics if an unknown Algorithm is specified.
func New(cfg Config) RateLimiter {
	if cfg.Clock == nil {
		cfg.Clock = realClock{}
	}
	switch cfg.Algorithm {
	case TokenBucket:
		return newTokenBucketLimiter(cfg)
	case SlidingWindowLog:
		return newSlidingWindowLimiter(cfg)
	default:
		panic("ratelimiter: unknown algorithm")
	}
}
