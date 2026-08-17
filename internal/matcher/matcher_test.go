package matcher

import (
	"testing"
	"time"

	"reconcileflow/internal/domain"
)

func money(minor int64) domain.Money { return domain.Money{AmountMinor: minor, Currency: "USD"} }

func order(id, ref string, minor int64) domain.Order {
	return domain.Order{
		ID:         domain.OrderID(id),
		MerchantID: "m",
		OrderRef:   ref,
		Amount:     money(minor),
		CreatedAt:  time.Now(),
	}
}

func record(id, ref string, minor int64) domain.Record {
	return domain.Record{
		ID:         domain.RecordID(id),
		MerchantID: "m",
		Provider:   "p",
		OrderRef:   ref,
		Amount:     money(minor),
		OccurredAt: time.Now(),
	}
}

func TestMatchAllMatched(t *testing.T) {
	records := []domain.Record{record("R1", "REF-1", 100), record("R2", "REF-2", 200)}
	orders := []domain.Order{order("O1", "REF-1", 100), order("O2", "REF-2", 200)}
	results := New().Match(records, orders)
	counts := CountByClass(results)
	if counts[domain.ClassMatched] != 2 {
		t.Errorf("matched = %d want 2", counts[domain.ClassMatched])
	}
}

func TestMatchMissingOrder(t *testing.T) {
	records := []domain.Record{record("R1", "REF-1", 100)}
	orders := []domain.Order{order("O1", "REF-1", 100), order("O2", "REF-2", 200)}
	results := New().Match(records, orders)
	counts := CountByClass(results)
	if counts[domain.ClassMissing] != 1 {
		t.Errorf("missing = %d want 1", counts[domain.ClassMissing])
	}
}

func TestMatchUnmatchedRecord(t *testing.T) {
	records := []domain.Record{record("R1", "REF-1", 100), record("R2", "REF-X", 50)}
	orders := []domain.Order{order("O1", "REF-1", 100)}
	results := New().Match(records, orders)
	counts := CountByClass(results)
	if counts[domain.ClassUnmatched] != 1 {
		t.Errorf("unmatched = %d want 1", counts[domain.ClassUnmatched])
	}
}

func TestMatchAmountMismatch(t *testing.T) {
	records := []domain.Record{record("R1", "REF-1", 100)}
	orders := []domain.Order{order("O1", "REF-1", 200)}
	results := New().Match(records, orders)
	counts := CountByClass(results)
	if counts[domain.ClassAmountMismatch] != 1 {
		t.Errorf("amount_mismatch = %d want 1", counts[domain.ClassAmountMismatch])
	}
}

func TestMatchDuplicated(t *testing.T) {
	records := []domain.Record{
		record("R1", "REF-1", 100),
		record("R2", "REF-1", 100),
	}
	orders := []domain.Order{order("O1", "REF-1", 100)}
	results := New().Match(records, orders)
	counts := CountByClass(results)
	if counts[domain.ClassDuplicated] != 2 {
		t.Errorf("duplicated = %d want 2", counts[domain.ClassDuplicated])
	}
}

func TestMatchResultsSorted(t *testing.T) {
	records := []domain.Record{
		record("R2", "REF-2", 100),
		record("R1", "REF-1", 100),
	}
	orders := []domain.Order{order("O1", "REF-1", 100), order("O2", "REF-2", 100)}
	results := New().Match(records, orders)
	if len(results) < 2 {
		t.Fatalf("too few results")
	}
	for i := 1; i < len(results); i++ {
		prev := results[i-1].OrderRef + ":" + string(results[i-1].RecordID)
		cur := results[i].OrderRef + ":" + string(results[i].RecordID)
		if prev > cur {
			t.Errorf("results not sorted at %d: %q > %q", i, prev, cur)
		}
	}
}

func TestMatchEmpty(t *testing.T) {
	results := New().Match(nil, nil)
	if len(results) != 0 {
		t.Errorf("expected no results, got %d", len(results))
	}
}
