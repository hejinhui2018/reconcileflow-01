package normalizer

import (
	"testing"

	"reconcileflow/internal/domain"
	"reconcileflow/internal/parser"
)

func TestNormalizeOK(t *testing.T) {
	raw := parser.RawRecord{
		RecordID:   "TXN-1",
		MerchantID: "m_acme",
		Provider:   "stripe",
		OrderRef:   "ref-100",
		Amount:     "25.00",
		Currency:   "usd",
		OccurredAt: "2026-07-01T11:00:00Z",
	}
	rec, err := New().Normalize(raw)
	if err != nil {
		t.Fatal(err)
	}
	if rec.ID != "TXN-1" {
		t.Errorf("ID = %q", rec.ID)
	}
	if rec.Amount.AmountMinor != 2500 || rec.Amount.Currency != "USD" {
		t.Errorf("Amount = %+v", rec.Amount)
	}
	if rec.OrderRef != "REF-100" {
		t.Errorf("OrderRef = %q want REF-100", rec.OrderRef)
	}
	if rec.OccurredAt.IsZero() {
		t.Error("OccurredAt not set")
	}
	if rec.OccurredAt.Location().String() != "UTC" {
		t.Errorf("OccurredAt not UTC: %v", rec.OccurredAt.Location())
	}
}

func TestNormalizeErrors(t *testing.T) {
	cases := []struct {
		name string
		raw  parser.RawRecord
		code string
	}{
		{"missing id", parser.RawRecord{MerchantID: "m", Provider: "p"}, "missing_record_id"},
		{"missing merchant", parser.RawRecord{RecordID: "r", Provider: "p"}, "missing_merchant"},
		{"missing provider", parser.RawRecord{RecordID: "r", MerchantID: "m"}, "missing_provider"},
		{"missing currency", parser.RawRecord{RecordID: "r", MerchantID: "m", Provider: "p"}, "missing_currency"},
		{"bad amount", parser.RawRecord{RecordID: "r", MerchantID: "m", Provider: "p", Currency: "USD", Amount: "abc"}, "invalid_amount"},
		{"bad time", parser.RawRecord{RecordID: "r", MerchantID: "m", Provider: "p", Currency: "USD", Amount: "1.00", OccurredAt: "tomorrow"}, "invalid_timestamp"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := New().Normalize(c.raw)
			if err == nil {
				t.Fatal("expected error")
			}
			r, ok := err.(domain.Reason)
			if !ok {
				t.Fatalf("error should be a Reason, got %T", err)
			}
			if r.Code != c.code {
				t.Errorf("code = %q want %q", r.Code, c.code)
			}
		})
	}
}
