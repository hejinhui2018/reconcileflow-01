// Package quarantine stores settlement rows that could not be imported because
// they were malformed or violated business rules, together with the actionable
// reason for their rejection.
package quarantine

import (
	"reconcileflow/internal/domain"
	"reconcileflow/internal/parser"
)

// Entry is a quarantined raw record and the reason it was rejected.
type Entry struct {
	// Index is the position of the row within its batch, for stable reference.
	Index int
	// Raw is the original parsed record.
	Raw parser.RawRecord
	// Reason explains why the record was rejected.
	Reason domain.Reason
}
