package domain

import "fmt"

// Money is a monetary amount stored as signed minor units together with an ISO
// 4217 currency code. Storing minor units keeps arithmetic exact and avoids the
// rounding pitfalls of floating point.
type Money struct {
	AmountMinor int64
	Currency    string
}

// Equal reports whether two money values match in both amount and currency.
func (m Money) Equal(o Money) bool {
	return m.AmountMinor == o.AmountMinor && m.Currency == o.Currency
}

// IsZero reports whether the amount is zero.
func (m Money) IsZero() bool { return m.AmountMinor == 0 }

// Add returns the sum of m and o. Both values must share a currency.
func (m Money) Add(o Money) (Money, error) {
	if m.Currency != o.Currency {
		return Money{}, fmt.Errorf("currency mismatch: %s vs %s", m.Currency, o.Currency)
	}
	return Money{AmountMinor: m.AmountMinor + o.AmountMinor, Currency: m.Currency}, nil
}

// Negate returns the additive inverse of m.
func (m Money) Negate() Money {
	return Money{AmountMinor: -m.AmountMinor, Currency: m.Currency}
}
