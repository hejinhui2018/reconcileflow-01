package dedup

import (
	"testing"

	"reconcileflow/internal/domain"
)

func TestMarkDuplicate(t *testing.T) {
	s := NewStore()
	r := domain.Record{ID: "R1", MerchantID: "m", Provider: "p"}
	k := KeyFor(r)
	if !s.Mark(k) {
		t.Fatal("first mark should be new")
	}
	if s.Mark(k) {
		t.Fatal("second mark should be duplicate")
	}
	if !s.Seen(k) {
		t.Fatal("key should be seen")
	}
	if s.Len() != 1 {
		t.Fatalf("Len = %d want 1", s.Len())
	}
}

func TestMarkDifferentScopes(t *testing.T) {
	s := NewStore()
	r1 := domain.Record{ID: "R1", MerchantID: "m1", Provider: "p1"}
	r2 := domain.Record{ID: "R1", MerchantID: "m1", Provider: "p2"}
	r3 := domain.Record{ID: "R1", MerchantID: "m2", Provider: "p1"}
	if !s.Mark(KeyFor(r1)) {
		t.Fatal("r1 should be new")
	}
	if !s.Mark(KeyFor(r2)) {
		t.Fatal("r2 should be new (different provider)")
	}
	if !s.Mark(KeyFor(r3)) {
		t.Fatal("r3 should be new (different merchant)")
	}
}

func TestReset(t *testing.T) {
	s := NewStore()
	s.Mark(KeyFor(domain.Record{ID: "R1", MerchantID: "m", Provider: "p"}))
	s.Reset()
	if s.Len() != 0 {
		t.Fatalf("Len after reset = %d", s.Len())
	}
}
