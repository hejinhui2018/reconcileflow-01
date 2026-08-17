package validator

import (
	"testing"
	"time"

	"reconcileflow/internal/clock"
	"reconcileflow/internal/domain"
)

func rec() domain.Record {
	return domain.Record{
		ID:         "R1",
		MerchantID: "m",
		Provider:   "p",
		OrderRef:   "REF-1",
		Amount:     domain.Money{AmountMinor: 1000, Currency: "USD"},
		OccurredAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}
}

func TestValidateOK(t *testing.T) {
	v := New(clock.NewFake(time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)))
	if err := v.Validate(rec()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateUnknownCurrency(t *testing.T) {
	v := New(nil)
	r := rec()
	r.Amount = domain.Money{AmountMinor: 100, Currency: "XXX"}
	err := v.Validate(r)
	if err == nil {
		t.Fatal("expected error")
	}
	if reason, ok := err.(domain.Reason); !ok || reason.Code != "unknown_currency" {
		t.Fatalf("wrong error: %v", err)
	}
}

func TestValidateNonPositiveAmount(t *testing.T) {
	v := New(nil)
	r := rec()
	r.Amount = domain.Money{AmountMinor: 0, Currency: "USD"}
	if err := v.Validate(r); err == nil {
		t.Fatal("expected non-positive error")
	}
	r.Amount = domain.Money{AmountMinor: -5, Currency: "USD"}
	if err := v.Validate(r); err == nil {
		t.Fatal("expected non-positive error for negative")
	}
}

func TestValidateMissingOrderRef(t *testing.T) {
	v := New(nil)
	r := rec()
	r.OrderRef = ""
	if err := v.Validate(r); err == nil {
		t.Fatal("expected missing order_ref error")
	}
}

func TestValidateFutureTimestamp(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	v := New(clock.NewFake(now))
	r := rec()
	r.OccurredAt = now.Add(24 * time.Hour)
	err := v.Validate(r)
	if err == nil {
		t.Fatal("expected future timestamp error")
	}
	if reason, ok := err.(domain.Reason); !ok || reason.Code != "future_timestamp" {
		t.Fatalf("wrong error: %v", err)
	}
}

func TestValidateNilClockAllowsFuture(t *testing.T) {
	v := New(nil)
	r := rec()
	r.OccurredAt = time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := v.Validate(r); err != nil {
		t.Fatalf("nil clock should not reject future: %v", err)
	}
}
