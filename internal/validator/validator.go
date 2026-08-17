// Package validator applies business rules to normalized records and returns
// actionable reasons for any record that should be quarantined.
package validator

import (
	"reconcileflow/internal/clock"
	"reconcileflow/internal/domain"
)

// Validator checks normalized records against business rules.
type Validator struct {
	now func() int64
}

// New returns a Validator that uses the given clock to detect future-dated
// records. A nil clock disables that check.
func New(c clock.Clock) *Validator {
	if c == nil {
		return &Validator{now: func() int64 { return maxUnix }}
	}
	return &Validator{now: func() int64 { return c.Now().Unix() }}
}

const maxUnix = 1<<63 - 1

// Validate returns a domain.Reason if the record violates a business rule.
func (v *Validator) Validate(r domain.Record) error {
	for _, rule := range v.rules(r) {
		if err := rule; err != nil {
			return err
		}
	}
	return nil
}

// rules collects the rule results for a record in evaluation order.
func (v *Validator) rules(r domain.Record) []error {
	return []error{
		requireKnownCurrency(r),
		requirePositiveAmount(r),
		requireOrderRef(r),
		requireFutureTimestamp(r, v.now()),
	}
}
