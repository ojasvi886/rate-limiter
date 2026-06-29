package limiter_test

import (
	"testing"
	"time"

	"ratelimiter/limiter"
)

func newSW(rate int, window time.Duration) (limiter.RateLimiter, *limiter.FakeClock) {
	clk := limiter.NewFakeClock(epoch)
	l := limiter.New(limiter.Config{
		Algorithm:  limiter.SlidingWindowLog,
		Rate:       rate,
		WindowSize: window,
		Clock:      clk,
	})
	return l, clk
}

// Exactly Rate requests must be granted within one window.
func TestSWAllowsUpToRate(t *testing.T) {
	l, _ := newSW(3, time.Minute)
	for i := 0; i < 3; i++ {
		if !l.TryAcquire("k") {
			t.Fatalf("request %d: expected granted", i+1)
		}
	}
}

// The (Rate+1)th request in the same window must be denied.
func TestSWDeniesOverRate(t *testing.T) {
	l, _ := newSW(3, time.Minute)
	for i := 0; i < 3; i++ {
		l.TryAcquire("k")
	}
	if l.TryAcquire("k") {
		t.Fatal("expected denied on 4th request within window")
	}
}

// Once the window expires, old entries are evicted and new requests are granted.
func TestSWWindowExpiry(t *testing.T) {
	l, clk := newSW(3, time.Minute)

	// fill the window
	for i := 0; i < 3; i++ {
		l.TryAcquire("k")
	}
	if l.TryAcquire("k") {
		t.Fatal("expected denied before window expires")
	}

	// advance past the full window — all 3 entries are now expired
	clk.Advance(time.Minute + time.Millisecond)

	for i := 0; i < 3; i++ {
		if !l.TryAcquire("k") {
			t.Fatalf("post-expiry request %d: expected granted", i+1)
		}
	}
}

// A request at exactly the window boundary must be evicted, not retained.
func TestSWEdgeBoundary(t *testing.T) {
	l, clk := newSW(1, time.Minute)

	l.TryAcquire("k") // granted at t=0

	// advance exactly the window size — t=0 entry should be evicted (it's at the cutoff)
	clk.Advance(time.Minute)
	if !l.TryAcquire("k") {
		t.Fatal("expected granted: entry at t=0 should be evicted at t=1m")
	}
}

// Different keys must have independent windows.
func TestSWKeyIsolation(t *testing.T) {
	l, _ := newSW(2, time.Minute)

	l.TryAcquire("a")
	l.TryAcquire("a")
	if l.TryAcquire("a") {
		t.Fatal("key a should be exhausted")
	}

	if !l.TryAcquire("b") {
		t.Fatal("key b should be independent and unaffected")
	}
}
