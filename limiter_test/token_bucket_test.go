package limiter_test

import (
	"testing"
	"time"

	"ratelimiter/limiter"
)

var epoch = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

func newTB(rate, burst int) (limiter.RateLimiter, *limiter.FakeClock) {
	clk := limiter.NewFakeClock(epoch)
	l := limiter.New(limiter.Config{
		Algorithm: limiter.TokenBucket,
		Rate:      rate,
		BurstSize: burst,
		Clock:     clk,
	})
	return l, clk
}

// A full bucket should grant exactly BurstSize requests and deny the next one.
func TestTBAllowsUpToBurst(t *testing.T) {
	l, _ := newTB(10, 5)
	for i := 0; i < 5; i++ {
		if !l.TryAcquire("k") {
			t.Fatalf("request %d: expected granted", i+1)
		}
	}
	if l.TryAcquire("k") {
		t.Fatal("expected denied after burst exhausted")
	}
}

// After advancing time, tokens should refill proportionally.
func TestTBRefillAfterTime(t *testing.T) {
	l, clk := newTB(10, 10)

	// drain the bucket
	for i := 0; i < 10; i++ {
		l.TryAcquire("k")
	}
	if l.TryAcquire("k") {
		t.Fatal("expected denied on empty bucket")
	}

	// advance 0.5s → should add 5 tokens
	clk.Advance(500 * time.Millisecond)
	for i := 0; i < 5; i++ {
		if !l.TryAcquire("k") {
			t.Fatalf("refill request %d: expected granted", i+1)
		}
	}
	if l.TryAcquire("k") {
		t.Fatal("expected denied after refill tokens exhausted")
	}
}

// Tokens must never exceed BurstSize even after a long idle period.
func TestTBNoOverflow(t *testing.T) {
	l, clk := newTB(10, 5)

	// drain completely
	for i := 0; i < 5; i++ {
		l.TryAcquire("k")
	}

	// idle for 1 hour — would add 36000 tokens without the cap
	clk.Advance(time.Hour)

	granted := 0
	for i := 0; i < 10; i++ {
		if l.TryAcquire("k") {
			granted++
		}
	}
	if granted != 5 {
		t.Fatalf("expected exactly 5 grants after overflow period, got %d", granted)
	}
}

// An empty bucket must always return false regardless of key.
func TestTBZeroTokensDeny(t *testing.T) {
	l, _ := newTB(1, 1)
	l.TryAcquire("k") // drain
	for i := 0; i < 5; i++ {
		if l.TryAcquire("k") {
			t.Fatal("expected deny on empty bucket")
		}
	}
}

// Different keys must have independent buckets.
func TestTBKeyIsolation(t *testing.T) {
	l, _ := newTB(10, 2)

	// drain key "a"
	l.TryAcquire("a")
	l.TryAcquire("a")
	if l.TryAcquire("a") {
		t.Fatal("key a should be exhausted")
	}

	// key "b" should still have a full bucket
	if !l.TryAcquire("b") {
		t.Fatal("key b should be independent and unaffected")
	}
}
