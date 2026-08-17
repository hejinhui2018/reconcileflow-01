// Package paging provides stable, resumable paging over settlement records using
// an (occurred_at, record_id) cursor.
package paging

import (
	"time"

	"reconcileflow/internal/domain"
)

// Cursor identifies a position in the ordered stream of records by
// (occurred_at, record_id).
type Cursor struct {
	OccurredAt time.Time
	RecordID   domain.RecordID
}

// IsZero reports whether the cursor is unset.
func (c Cursor) IsZero() bool {
	return c.OccurredAt.IsZero() && c.RecordID == ""
}

// Compare returns -1, 0 or 1 according to the (occurred_at, record_id) order.
func (c Cursor) Compare(o Cursor) int {
	if !c.OccurredAt.Equal(o.OccurredAt) {
		if c.OccurredAt.Before(o.OccurredAt) {
			return -1
		}
		return 1
	}
	switch {
	case c.RecordID < o.RecordID:
		return -1
	case c.RecordID > o.RecordID:
		return 1
	default:
		return 0
	}
}

// After reports whether this cursor is strictly greater than o.
func (c Cursor) After(o Cursor) bool {
	return c.Compare(o) > 0
}
