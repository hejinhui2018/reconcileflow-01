// Package store provides in-memory repositories for the entities that the
// reconciliation pipeline reads and writes.
package store

import (
	"sync"

	"reconcileflow/internal/domain"
)

// OrderStore is an in-memory repository of merchant orders. It is safe for
// concurrent use.
type OrderStore struct {
	mu     sync.Mutex
	orders []domain.Order
}

// NewOrderStore returns an empty OrderStore.
func NewOrderStore() *OrderStore { return &OrderStore{} }

// Add stores one or more orders.
func (s *OrderStore) Add(o ...domain.Order) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.orders = append(s.orders, o...)
}

// ByMerchant returns all orders for the given merchant, in insertion order.
func (s *OrderStore) ByMerchant(mid domain.MerchantID) []domain.Order {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []domain.Order
	for _, o := range s.orders {
		if o.MerchantID == mid {
			out = append(out, o)
		}
	}
	return out
}

// All returns a copy of every stored order.
func (s *OrderStore) All() []domain.Order {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]domain.Order, len(s.orders))
	copy(out, s.orders)
	return out
}

// Len returns the number of stored orders.
func (s *OrderStore) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.orders)
}
