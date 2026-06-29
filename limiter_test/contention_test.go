package limiter_test

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestNoOverGrantTB fires 1000 goroutines at a single key and verifies the
// Token Bucket never grants more than BurstSize requests in one burst.
func TestNoOverGrantTB(t *testing.T) {
	const burst = 10
	l, _ := newTB(1, burst)

	var granted atomic.Int64
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if l.TryAcquire("shared") {
				granted.Add(1)
			}
		}()
	}
	wg.Wait()

	if granted.Load() > burst {
		t.Fatalf("over-granted: got %d, max allowed %d", granted.Load(), burst)
	}
}

// TestNoOverGrantSW fires 1000 goroutines at a single key and verifies the
// Sliding Window never grants more than Rate requests within the window.
func TestNoOverGrantSW(t *testing.T) {
	const rate = 10
	l, _ := newSW(rate, time.Minute)

	var granted atomic.Int64
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if l.TryAcquire("shared") {
				granted.Add(1)
			}
		}()
	}
	wg.Wait()

	if granted.Load() > rate {
		t.Fatalf("over-granted: got %d, max allowed %d", granted.Load(), rate)
	}
}

// TestKeyIsolationConcurrent spins up 100 goroutines each operating on a
// unique key and verifies each key receives its full independent quota.
func TestKeyIsolationConcurrent(t *testing.T) {
	const keys = 100
	const burst = 5
	l, _ := newTB(1, burst)

	results := make([]atomic.Int64, keys)
	var wg sync.WaitGroup

	for i := 0; i < keys; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			key := fmt.Sprintf("user:%d", idx)
			for j := 0; j < 10; j++ {
				if l.TryAcquire(key) {
					results[idx].Add(1)
				}
			}
		}(i)
	}
	wg.Wait()

	for i := 0; i < keys; i++ {
		got := results[i].Load()
		if got != burst {
			t.Errorf("key user:%d granted %d, expected %d", i, got, burst)
		}
	}
}

// TestDataRaceTB and TestDataRaceSW exist to be run with -race flag.
// Any data race in the hot path will be caught by the race detector.
func TestDataRaceTB(t *testing.T) {
	l, _ := newTB(100, 100)
	var wg sync.WaitGroup
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			l.TryAcquire(fmt.Sprintf("key:%d", i%10))
		}(i)
	}
	wg.Wait()
}

func TestDataRaceSW(t *testing.T) {
	l, _ := newSW(100, time.Minute)
	var wg sync.WaitGroup
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			l.TryAcquire(fmt.Sprintf("key:%d", i%10))
		}(i)
	}
	wg.Wait()
}

// BenchmarkTBContention measures Token Bucket throughput under parallel load on a single key.
func BenchmarkTBContention(b *testing.B) {
	l, _ := newTB(1_000_000, 1_000_000)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			l.TryAcquire("shared")
		}
	})
}

// BenchmarkSWContention measures Sliding Window throughput under parallel load on a single key.
func BenchmarkSWContention(b *testing.B) {
	l, _ := newSW(1_000_000, time.Hour)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			l.TryAcquire("shared")
		}
	})
}
