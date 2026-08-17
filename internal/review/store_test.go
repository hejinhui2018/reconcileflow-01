package review

import (
	"testing"
	"time"

	"reconcileflow/internal/domain"
	"reconcileflow/internal/matcher"
)

func TestFromResults(t *testing.T) {
	results := []matcher.Result{
		{RecordID: "R1", OrderRef: "REF-1", Class: domain.ClassMatched},
		{RecordID: "R2", OrderRef: "REF-2", Class: domain.ClassAmountMismatch},
		{RecordID: "R3", OrderRef: "REF-3", Class: domain.ClassUnmatched},
		{OrderID: "O4", OrderRef: "REF-4", Class: domain.ClassMissing},
		{RecordID: "R5", OrderRef: "REF-5", Class: domain.ClassDuplicated},
	}
	now := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	cases := FromResults(results, now)
	if len(cases) != 3 {
		t.Fatalf("len = %d want 3", len(cases))
	}
	if cases[0].ID != "RC-00001" || cases[0].Class != domain.ClassAmountMismatch {
		t.Errorf("case 0 = %+v", cases[0])
	}
	if cases[1].Class != domain.ClassUnmatched {
		t.Errorf("case 1 = %+v", cases[1])
	}
	if cases[2].Class != domain.ClassDuplicated {
		t.Errorf("case 2 = %+v", cases[2])
	}
	for _, c := range cases {
		if !c.CreatedAt.Equal(now) {
			t.Errorf("created at = %v want %v", c.CreatedAt, now)
		}
	}
}

func TestStoreAddAll(t *testing.T) {
	s := NewStore()
	s.Add(Case{ID: "RC-00001"}, Case{ID: "RC-00002"})
	if s.Len() != 2 {
		t.Fatalf("Len = %d want 2", s.Len())
	}
	all := s.All()
	if all[0].ID != "RC-00001" || all[1].ID != "RC-00002" {
		t.Errorf("order = %+v", all)
	}
}
