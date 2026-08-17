package validator

import (
	"reconcileflow/internal/currency"
	"reconcileflow/internal/domain"
)

// requireKnownCurrency rejects records whose currency is not recognized.
func requireKnownCurrency(r domain.Record) error {
	if !currency.Valid(r.Amount.Currency) {
		return domain.NewReason("unknown_currency", "currency not recognized: "+r.Amount.Currency)
	}
	return nil
}

// requirePositiveAmount rejects non-positive settlement amounts.
func requirePositiveAmount(r domain.Record) error {
	if r.Amount.AmountMinor <= 0 {
		return domain.NewReason("non_positive_amount", "amount must be greater than zero")
	}
	return nil
}

// requireOrderRef rejects records that cannot be matched to an order.
func requireOrderRef(r domain.Record) error {
	if r.OrderRef == "" {
		return domain.NewReason("missing_order_ref", "order_ref is required for matching")
	}
	return nil
}

// requireFutureTimestamp rejects records whose timestamp is after the provided
// ceiling (the import time), which would indicate a data error.
func requireFutureTimestamp(r domain.Record, ceiling int64) error {
	if r.OccurredAt.Unix() > ceiling {
		return domain.NewReason("future_timestamp", "occurred_at is in the future")
	}
	return nil
}
