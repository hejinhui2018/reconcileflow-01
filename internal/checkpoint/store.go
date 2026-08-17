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

// Save records the checkpoint for a scope. Progress is monotonic: an
// out-of-order worker cannot replace a later cursor with an earlier one, and
// repeated saves at the same cursor cannot reduce the processed count.
func (s *Store) Save(c Checkpoint) {
	s.mu.Lock()
	defer s.mu.Unlock()

	k := key{c.MerchantID, c.Provider}
	if current, ok := s.data[k]; ok {
		order := c.Cursor.Compare(current.Cursor)
		if order < 0 || (order == 0 && c.Count < current.Count) {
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
