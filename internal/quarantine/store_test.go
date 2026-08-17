package quarantine

import (
	"testing"

	"reconcileflow/internal/domain"
	"reconcileflow/internal/parser"
)

func TestStoreAddAll(t *testing.T) {
	s := NewStore()
	s.Add(Entry{Index: 0, Raw: parser.RawRecord{RecordID: "A"}, Reason: domain.NewReason("c", "m")})
	s.Add(Entry{Index: 1, Raw: parser.RawRecord{RecordID: "B"}, Reason: domain.NewReason("c", "m")})
	all := s.All()
	if len(all) != 2 {
		t.Fatalf("len = %d want 2", len(all))
	}
	if all[0].Raw.RecordID != "A" || all[1].Raw.RecordID != "B" {
		t.Errorf("order wrong: %+v", all)
	}
	if s.Len() != 2 {
		t.Errorf("Len = %d", s.Len())
	}
}

func TestStoreAllIsCopy(t *testing.T) {
	s := NewStore()
	s.Add(Entry{Index: 0, Raw: parser.RawRecord{RecordID: "A"}, Reason: domain.NewReason("c", "m")})
	all := s.All()
	all[0].Index = 99
	if s.All()[0].Index == 99 {
		t.Fatal("All() should return a copy")
	}
}
