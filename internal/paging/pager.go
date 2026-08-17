package paging

import (
	"sort"

	"reconcileflow/internal/domain"
)

// CursorFor returns the cursor for a record.
func CursorFor(r domain.Record) Cursor {
	return Cursor{OccurredAt: r.OccurredAt, RecordID: r.ID}
}

// Sort orders records by (occurred_at, record_id) so paging is stable.
func Sort(records []domain.Record) {
	sort.SliceStable(records, func(i, j int) bool {
		return CursorFor(records[i]).Compare(CursorFor(records[j])) < 0
	})
}

// Page returns records whose cursor is strictly after the given cursor, up to
// limit records. A zero limit returns all remaining records. The input must be
// sorted for the page to be meaningful.
func Page(records []domain.Record, c Cursor, limit int) []domain.Record {
	if limit <= 0 {
		limit = len(records)
	}
	out := make([]domain.Record, 0, min(limit, len(records)))
	for _, r := range records {
		cur := CursorFor(r)
		if !c.IsZero() && !cur.After(c) {
			continue
		}
		out = append(out, r)
		if len(out) >= limit {
			break
		}
	}
	return out
}

// LastCursor returns the cursor of the last record in the page, or false if the
// page is empty.
func LastCursor(records []domain.Record) (Cursor, bool) {
	if len(records) == 0 {
		return Cursor{}, false
	}
	return CursorFor(records[len(records)-1]), true
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
