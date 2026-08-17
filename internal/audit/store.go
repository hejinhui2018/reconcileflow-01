package audit

import "sync"

// Store is an append-only, in-memory audit trail. It is safe for concurrent
// use.
type Store struct {
	mu      sync.Mutex
	entries []Entry
}

// NewStore returns an empty Store.
func NewStore() *Store { return &Store{} }

// Append records a new entry, assigning the next sequence number and the given
// recorded timestamp. It returns the stored entry.
func (s *Store) Append(e Entry) Entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	e.Sequence = len(s.entries) + 1
	s.entries = append(s.entries, e)
	return e
}

// All returns a copy of all entries in sequence order.
func (s *Store) All() []Entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Entry, len(s.entries))
	copy(out, s.entries)
	return out
}

// Len returns the number of audit entries.
func (s *Store) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.entries)
}

// ByAction returns entries matching the given action, in sequence order.
func (s *Store) ByAction(a Action) []Entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Entry
	for _, e := range s.entries {
		if e.Action == a {
			out = append(out, e)
		}
	}
	return out
}
