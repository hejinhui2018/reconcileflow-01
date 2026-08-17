package checkpoint

import (
	"testing"
	"time"

	"reconcileflow/internal/domain"
	"reconcileflow/internal/paging"
)

func TestStoreSaveLoad(t *testing.T) {
	s := NewStore()
	mid := domain.MerchantID("m")
	p := domain.Provider("stripe")
	c := Checkpoint{
		MerchantID: mid,
		Provider:   p,
		Cursor:     paging.Cursor{RecordID: "R5"},
		Count:      5,
		SavedAt:    time.Now(),
	}
	s.Save(c)
	got, ok := s.Load(mid, p)
	if !ok {
		t.Fatal("checkpoint not found")
	}
	if got.Count != 5 || got.Cursor.RecordID != "R5" {
		t.Errorf("got = %+v", got)
	}
}

func TestStoreLoadMissing(t *testing.T) {
	s := NewStore()
	if _, ok := s.Load("m", "p"); ok {
		t.Fatal("missing checkpoint should return false")
	}
}

func TestStoreClear(t *testing.T) {
	s := NewStore()
	s.Save(Checkpoint{MerchantID: "m", Provider: "p"})
	s.Clear("m", "p")
	if _, ok := s.Load("m", "p"); ok {
		t.Fatal("checkpoint should be cleared")
	}
}

func TestStoreDifferentScopes(t *testing.T) {
	s := NewStore()
	s.Save(Checkpoint{MerchantID: "m1", Provider: "p1", Count: 1})
	s.Save(Checkpoint{MerchantID: "m1", Provider: "p2", Count: 2})
	if c, _ := s.Load("m1", "p1"); c.Count != 1 {
		t.Errorf("p1 count = %d", c.Count)
	}
	if c, _ := s.Load("m1", "p2"); c.Count != 2 {
		t.Errorf("p2 count = %d", c.Count)
	}
}

func TestStoreSaveKeepsFurthestCursorWhenWorkersFinishOutOfOrder(t *testing.T) {
	s := NewStore()
	stamp := time.Date(2026, 8, 17, 9, 30, 0, 0, time.UTC)
	newerSaved := make(chan struct{})
	done := make(chan struct{})

	go func() {
		s.Save(Checkpoint{
			MerchantID: "merchant-a",
			Provider:   "stripe",
			Cursor:     paging.Cursor{OccurredAt: stamp, RecordID: "record-003"},
			Count:      3,
		})
		close(newerSaved)
	}()
	go func() {
		<-newerSaved
		s.Save(Checkpoint{
			MerchantID: "merchant-a",
			Provider:   "stripe",
			Cursor:     paging.Cursor{OccurredAt: stamp, RecordID: "record-002"},
			Count:      2,
		})
		close(done)
	}()
	<-done

	got, ok := s.Load("merchant-a", "stripe")
	if !ok {
		t.Fatal("checkpoint not found")
	}
	if got.Cursor.RecordID != "record-003" || got.Count != 3 {
		t.Fatalf("checkpoint regressed to %+v", got)
	}
}

func TestStoreSaveDoesNotReduceCountAtSameCursor(t *testing.T) {
	s := NewStore()
	cursor := paging.Cursor{
		OccurredAt: time.Date(2026, 8, 17, 10, 0, 0, 0, time.UTC),
		RecordID:   "record-010",
	}
	s.Save(Checkpoint{MerchantID: "merchant-a", Provider: "adyen", Cursor: cursor, Count: 10})
	s.Save(Checkpoint{MerchantID: "merchant-a", Provider: "adyen", Cursor: cursor, Count: 9})

	got, ok := s.Load("merchant-a", "adyen")
	if !ok {
		t.Fatal("checkpoint not found")
	}
	if got.Count != 10 {
		t.Fatalf("checkpoint count regressed to %d", got.Count)
	}
}
