package paging

import (
	"testing"
	"time"

	"reconcileflow/internal/domain"
)

func rec(id string, ts string) domain.Record {
	t, _ := time.Parse(time.RFC3339, ts)
	return domain.Record{ID: domain.RecordID(id), OccurredAt: t}
}

func TestCursorCompare(t *testing.T) {
	t1, _ := time.Parse(time.RFC3339, "2026-01-01T00:00:00Z")
	t2, _ := time.Parse(time.RFC3339, "2026-01-02T00:00:00Z")
	a := Cursor{OccurredAt: t1, RecordID: "A"}
	b := Cursor{OccurredAt: t1, RecordID: "B"}
	c := Cursor{OccurredAt: t2, RecordID: "A"}
	if a.Compare(a) != 0 {
		t.Error("equal cursors should compare 0")
	}
	if a.Compare(b) >= 0 {
		t.Error("A < B by id")
	}
	if a.Compare(c) >= 0 {
		t.Error("earlier time first")
	}
	if !c.After(a) {
		t.Error("c after a")
	}
	if a.After(c) {
		t.Error("a not after c")
	}
}

func TestSort(t *testing.T) {
	records := []domain.Record{
		rec("B", "2026-01-01T00:00:00Z"),
		rec("A", "2026-01-01T00:00:00Z"),
		rec("C", "2025-12-31T00:00:00Z"),
	}
	Sort(records)
	if records[0].ID != "C" || records[1].ID != "A" || records[2].ID != "B" {
		t.Errorf("order: %v", records)
	}
}

func TestPageAll(t *testing.T) {
	records := []domain.Record{
		rec("A", "2026-01-01T00:00:00Z"),
		rec("B", "2026-01-02T00:00:00Z"),
		rec("C", "2026-01-03T00:00:00Z"),
	}
	page := Page(records, Cursor{}, 0)
	if len(page) != 3 {
		t.Fatalf("len = %d want 3", len(page))
	}
}

func TestPageAfterCursor(t *testing.T) {
	records := []domain.Record{
		rec("A", "2026-01-01T00:00:00Z"),
		rec("B", "2026-01-02T00:00:00Z"),
		rec("C", "2026-01-03T00:00:00Z"),
	}
	after := CursorFor(records[0])
	page := Page(records, after, 0)
	if len(page) != 2 {
		t.Fatalf("len = %d want 2", len(page))
	}
	if page[0].ID != "B" || page[1].ID != "C" {
		t.Errorf("page = %v", page)
	}
}

func TestPageLimit(t *testing.T) {
	records := []domain.Record{
		rec("A", "2026-01-01T00:00:00Z"),
		rec("B", "2026-01-02T00:00:00Z"),
		rec("C", "2026-01-03T00:00:00Z"),
	}
	page := Page(records, Cursor{}, 2)
	if len(page) != 2 || page[0].ID != "A" || page[1].ID != "B" {
		t.Errorf("page = %v", page)
	}
}

func TestLastCursor(t *testing.T) {
	if _, ok := LastCursor(nil); ok {
		t.Fatal("empty should return false")
	}
	records := []domain.Record{rec("A", "2026-01-01T00:00:00Z")}
	c, ok := LastCursor(records)
	if !ok || c.RecordID != "A" {
		t.Fatalf("cursor = %+v ok=%v", c, ok)
	}
}

func TestCursorIsZero(t *testing.T) {
	var c Cursor
	if !c.IsZero() {
		t.Fatal("zero cursor should be zero")
	}
	c.RecordID = "X"
	if c.IsZero() {
		t.Fatal("non-zero record id should not be zero")
	}
}
