package review

import "sync"

// Store is an in-memory collection of review cases. It is safe for concurrent
// use.
type Store struct {
	mu    sync.Mutex
	cases []Case
}

// NewStore returns an empty Store.
func NewStore() *Store { return &Store{} }

// Add appends one or more review cases.
func (s *Store) Add(c ...Case) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cases = append(s.cases, c...)
}

// All returns a copy of all review cases in insertion order.
func (s *Store) All() []Case {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Case, len(s.cases))
	copy(out, s.cases)
	return out
}

// Len returns the number of review cases.
func (s *Store) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.cases)
}
