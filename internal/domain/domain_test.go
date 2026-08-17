package domain

import "testing"

func TestMoneyEqual(t *testing.T) {
	a := Money{AmountMinor: 2500, Currency: "USD"}
	b := Money{AmountMinor: 2500, Currency: "USD"}
	c := Money{AmountMinor: 2500, Currency: "EUR"}
	d := Money{AmountMinor: 2501, Currency: "USD"}
	if !a.Equal(b) {
		t.Fatal("equal money should be equal")
	}
	if a.Equal(c) {
		t.Fatal("different currency should not be equal")
	}
	if a.Equal(d) {
		t.Fatal("different amount should not be equal")
	}
}

func TestMoneyAddCurrencyMismatch(t *testing.T) {
	a := Money{AmountMinor: 100, Currency: "USD"}
	b := Money{AmountMinor: 200, Currency: "EUR"}
	if _, err := a.Add(b); err == nil {
		t.Fatal("expected currency mismatch error")
	}
}

func TestMoneyAddOK(t *testing.T) {
	a := Money{AmountMinor: 100, Currency: "USD"}
	b := Money{AmountMinor: 200, Currency: "USD"}
	sum, err := a.Add(b)
	if err != nil {
		t.Fatal(err)
	}
	if sum.AmountMinor != 300 {
		t.Fatalf("got %d want 300", sum.AmountMinor)
	}
}

func TestReasonError(t *testing.T) {
	r := NewReason("missing_field", "field x is required")
	if r.Code != "missing_field" {
		t.Fatalf("code = %q", r.Code)
	}
	if r.Error() != "missing_field: field x is required" {
		t.Fatalf("error = %q", r.Error())
	}
}

func TestClassificationIsResolved(t *testing.T) {
	cases := map[Classification]bool{
		ClassMatched:        true,
		ClassMissing:        true,
		ClassDuplicated:     false,
		ClassAmountMismatch: false,
		ClassUnmatched:      false,
	}
	for c, want := range cases {
		if got := c.IsResolved(); got != want {
			t.Errorf("%s: got %v want %v", c, got, want)
		}
	}
}

func TestBatchScope(t *testing.T) {
	b := Batch{MerchantID: "m1", Provider: "stripe"}
	s := b.Scope()
	if s.MerchantID != "m1" || s.Provider != "stripe" {
		t.Fatalf("scope = %+v", s)
	}
	if !b.Empty() {
		b.Records = []Record{{ID: "x"}}
		if b.Empty() {
			t.Fatal("batch with records should not be empty")
		}
	}
}
