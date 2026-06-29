package limiter

import "sync"

// entry holds per-key algorithm state behind its own mutex.
// Locking at the entry level means different keys never contend.
type entry struct {
	mu    sync.Mutex
	state any // algorithm-specific data , type-asserted by each algorithm
}

type store struct {
	m sync.Map // key string → *entry
}

// get returns the entry for key, creating it (via init) exactly once even
// under concurrent access thanks to sync.Map.LoadOrStore.
func (s *store) get(key string, init func() any) *entry {
	// init() is called before LoadOrStore so state is never nil when another
	// goroutine retrieves this entry. The losing goroutine's entry is discarded.
	e := &entry{state: init()}
	actual, loaded := s.m.LoadOrStore(key, e)
	if loaded {
		return actual.(*entry)
	}
	return e
}
