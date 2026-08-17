package summary

import (
	"strings"
	"testing"

	"reconcileflow/internal/domain"
	"reconcileflow/internal/matcher"
)

func TestFrom(t *testing.T) {
	results := []matcher.Result{
		{RecordID: "R1", OrderRef: "REF-1", Class: domain.ClassMatched, Actual: domain.Money{AmountMinor: 2500, Currency: "USD"}},
		{RecordID: "R2", OrderRef: "REF-2", Class: domain.ClassAmountMismatch, Expected: domain.Money{AmountMinor: 1000, Currency: "USD"}, Actual: domain.Money{AmountMinor: 1200, Currency: "USD"}},
		{OrderID: "O3", OrderRef: "REF-3", Class: domain.ClassMissing, Expected: domain.Money{AmountMinor: 500, Currency: "USD"}},
		{RecordID: "R4", OrderRef: "REF-4", Class: domain.ClassDuplicated, Actual: domain.Money{AmountMinor: 700, Currency: "USD"}},
		{RecordID: "R5", OrderRef: "REF-5", Class: domain.ClassUnmatched, Actual: domain.Money{AmountMinor: 300, Currency: "USD"}},
	}
	s := From(results, "m_acme", "stripe", 4, 2, 1, 3)
	if s.Matched != 1 || s.AmountMismatch != 1 || s.Missing != 1 || s.Duplicated != 1 || s.Unmatched != 1 {
		t.Errorf("counts wrong: %+v", s)
	}
	if s.Quarantined != 2 || s.Deduplicated != 1 || s.Reviewed != 3 || s.Imported != 4 {
		t.Errorf("meta counts wrong: %+v", s)
	}
	if s.NetAmount.AmountMinor != 2500 || s.NetAmount.Currency != "USD" {
		t.Errorf("net = %+v", s.NetAmount)
	}
}

func TestRender(t *testing.T) {
	s := Summary{
		MerchantID:     domain.MerchantID("m_acme"),
		Provider:       domain.Provider("stripe"),
		Imported:       5,
		Quarantined:    2,
		Deduplicated:   1,
		Matched:        3,
		AmountMismatch: 1,
		Unmatched:      1,
		Reviewed:       2,
		NetAmount:      domain.Money{AmountMinor: 9499, Currency: "USD"},
	}
	var b strings.Builder
	if err := s.Render(&b); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	for _, want := range []string{"merchant=m_acme", "provider=stripe", "imported:        5", "matched:         3", "net_amount:      94.99 USD"} {
		if !strings.Contains(out, want) {
			t.Errorf("render missing %q in:\n%s", want, out)
		}
	}
}

func TestRenderNoNetAmount(t *testing.T) {
	s := Summary{MerchantID: "m", Provider: "p"}
	var b strings.Builder
	if err := s.Render(&b); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "net_amount") {
		t.Errorf("should not render net_amount when empty:\n%s", b.String())
	}
}
