package audit

import (
	"testing"
	"time"

	"reconcileflow/internal/domain"
)

func TestAppendSequence(t *testing.T) {
	s := NewStore()
	e1 := s.Append(Entry{Action: ActionImported, Scope: domain.Scope{MerchantID: "m", Provider: "p"}, RecordedAt: time.Now()})
	e2 := s.Append(Entry{Action: ActionMatched, Scope: domain.Scope{MerchantID: "m", Provider: "p"}, RecordedAt: time.Now()})
	if e1.Sequence != 1 || e2.Sequence != 2 {
		t.Fatalf("sequences = %d, %d", e1.Sequence, e2.Sequence)
	}
	all := s.All()
	if all[0].Sequence != 1 || all[1].Sequence != 2 {
		t.Errorf("stored sequences wrong: %+v", all)
	}
}

func TestByAction(t *testing.T) {
	s := NewStore()
	s.Append(Entry{Action: ActionImported})
	s.Append(Entry{Action: ActionMatched})
	s.Append(Entry{Action: ActionImported})
	imported := s.ByAction(ActionImported)
	if len(imported) != 2 {
		t.Fatalf("imported = %d want 2", len(imported))
	}
	matched := s.ByAction(ActionMatched)
	if len(matched) != 1 {
		t.Fatalf("matched = %d want 1", len(matched))
	}
	if s.ByAction(ActionReviewed) != nil {
		t.Error("reviewed should be empty")
	}
}

func TestLen(t *testing.T) {
	s := NewStore()
	if s.Len() != 0 {
		t.Fatal("expected 0")
	}
	s.Append(Entry{})
	if s.Len() != 1 {
		t.Fatalf("Len = %d", s.Len())
	}
}

func TestAllIsCopy(t *testing.T) {
	s := NewStore()
	s.Append(Entry{Detail: "x"})
	all := s.All()
	all[0].Detail = "y"
	if s.All()[0].Detail == "y" {
		t.Fatal("All() should return a copy")
	}
}
