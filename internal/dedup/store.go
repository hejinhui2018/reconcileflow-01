package dedup

import "sync"

// Store records which settlement records have already been imported per scope.
// It is safe for concurrent use.
type Store struct {
	mu   sync.Mutex
	seen map[Key]bool
}

// NewStore returns an empty Store.
func NewStore() *Store { return &Store{seen: make(map[Key]bool)} }

// Mark records the key as imported. It returns true if the key was new and false
// if it was already present (a duplicate).
func (s *Store) Mark(k Key) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.seen[k] {
		return false
	}
	s.seen[k] = true
	return true
}

// Seen reports whether the key has been marked as imported.
func (s *Store) Seen(k Key) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.seen[k]
}

// Len returns the number of marked keys.
func (s *Store) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.seen)
}

// Reset clears all marked keys, for example when a scope is re-imported from
// scratch.
func (s *Store) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seen = make(map[Key]bool)
}
