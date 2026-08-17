package quarantine

import "sync"

// Store is an in-memory, append-only collection of quarantined entries. It is
// safe for concurrent use.
type Store struct {
	mu      sync.Mutex
	entries []Entry
}

// NewStore returns an empty Store.
func NewStore() *Store { return &Store{} }

// Add appends a quarantined entry.
func (s *Store) Add(e Entry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries = append(s.entries, e)
}

// All returns a copy of all quarantined entries in insertion order.
func (s *Store) All() []Entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Entry, len(s.entries))
	copy(out, s.entries)
	return out
}

// Len returns the number of quarantined entries.
func (s *Store) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.entries)
}
