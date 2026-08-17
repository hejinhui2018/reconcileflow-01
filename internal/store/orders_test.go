package store

import (
	"testing"

	"reconcileflow/internal/domain"
)

func TestOrderStoreAddByMerchant(t *testing.T) {
	s := NewOrderStore()
	s.Add(
		domain.Order{ID: "O1", MerchantID: "m1", OrderRef: "R1"},
		domain.Order{ID: "O2", MerchantID: "m2", OrderRef: "R2"},
		domain.Order{ID: "O3", MerchantID: "m1", OrderRef: "R3"},
	)
	m1 := s.ByMerchant("m1")
	if len(m1) != 2 {
		t.Fatalf("m1 = %d want 2", len(m1))
	}
	if m1[0].ID != "O1" || m1[1].ID != "O3" {
		t.Errorf("m1 order = %+v", m1)
	}
	m2 := s.ByMerchant("m2")
	if len(m2) != 1 || m2[0].ID != "O2" {
		t.Errorf("m2 = %+v", m2)
	}
	if s.ByMerchant("m3") != nil {
		t.Error("m3 should be empty")
	}
}

func TestOrderStoreAllLen(t *testing.T) {
	s := NewOrderStore()
	if s.Len() != 0 {
		t.Fatal("expected 0")
	}
	s.Add(domain.Order{ID: "O1", MerchantID: "m1"})
	all := s.All()
	if len(all) != 1 || all[0].ID != "O1" {
		t.Errorf("all = %+v", all)
	}
	all[0].ID = "CHANGED"
	if s.All()[0].ID == "CHANGED" {
		t.Error("All() should return a copy")
	}
}
