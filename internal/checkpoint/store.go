package checkpoint

import (
	"sync"

	"reconcileflow/internal/domain"
)

// key identifies a scope for checkpoint storage.
type key struct {
	MerchantID domain.MerchantID
	Provider   domain.Provider
}

// Store is an in-memory, per-scope checkpoint store. It is safe for concurrent
// use.
type Store struct {
	mu   sync.Mutex
	data map[key]Checkpoint
}

// NewStore returns an empty Store.
func NewStore() *Store { return &Store{data: make(map[key]Checkpoint)} }

// Save records the checkpoint for a scope, but only advances it: a cursor that
// is behind the stored one is ignored so out-of-order workers cannot regress
// progress, and at the same cursor the larger processed count wins. This keeps
// different merchant/provider scopes isolated while remaining concurrency-safe.
func (s *Store) Save(c Checkpoint) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := key{c.MerchantID, c.Provider}
	if cur, ok := s.data[k]; ok {
		switch cmp := c.Cursor.Compare(cur.Cursor); {
		case cmp > 0:
			// New cursor is further along; advance.
		case cmp == 0:
			// Same cursor: keep the larger count to avoid regressing progress.
			if c.Count <= cur.Count {
				return
			}
		default:
			// New cursor is behind the stored one; ignore it.
			return
		}
	}
	s.data[k] = c
}

// Load returns the checkpoint for a scope, if any.
func (s *Store) Load(mid domain.MerchantID, p domain.Provider) (Checkpoint, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.data[key{mid, p}]
	return c, ok
}

// Clear removes the checkpoint for a scope, for example after a successful
// full import.
func (s *Store) Clear(mid domain.MerchantID, p domain.Provider) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, key{mid, p})
}
