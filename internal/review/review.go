// Package review creates review cases for reconciliation outcomes that could not
// be resolved automatically, such as amount mismatches, duplicates and
// unmatched settlements.
package review

import (
	"fmt"
	"time"

	"reconcileflow/internal/domain"
	"reconcileflow/internal/matcher"
)

// Case is an unresolved reconciliation difference requiring manual review.
type Case struct {
	ID        string
	RecordID  domain.RecordID
	OrderID   domain.OrderID
	OrderRef  string
	Class     domain.Classification
	Expected  domain.Money
	Actual    domain.Money
	CreatedAt time.Time
}

// FromResults builds review cases for unresolved results, preserving the input
// order. The idStart seeds case identifiers so they are deterministic.
func FromResults(rs []matcher.Result, now time.Time) []Case {
	var cases []Case
	seq := 1
	for _, r := range rs {
		if r.Class.IsResolved() {
			continue
		}
		cases = append(cases, Case{
			ID:        fmt.Sprintf("RC-%05d", seq),
			RecordID:  r.RecordID,
			OrderID:   r.OrderID,
			OrderRef:  r.OrderRef,
			Class:     r.Class,
			Expected:  r.Expected,
			Actual:    r.Actual,
			CreatedAt: now,
		})
		seq++
	}
	return cases
}
