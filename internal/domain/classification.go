package domain

// Classification describes the reconciliation outcome for a record or order.
type Classification string

const (
	// ClassMatched means a settlement record matches an order in reference and
	// amount.
	ClassMatched Classification = "matched"
	// ClassMissing means an order has no corresponding settlement record.
	ClassMissing Classification = "missing"
	// ClassDuplicated means more than one settlement record references the same
	// order.
	ClassDuplicated Classification = "duplicated"
	// ClassAmountMismatch means a settlement record references an order but the
	// amounts differ.
	ClassAmountMismatch Classification = "amount_mismatch"
	// ClassUnmatched means a settlement record references no known order.
	ClassUnmatched Classification = "unmatched"
)

// IsResolved reports whether the classification represents a clean outcome that
// needs no further review.
func (c Classification) IsResolved() bool {
	return c == ClassMatched || c == ClassMissing
}
