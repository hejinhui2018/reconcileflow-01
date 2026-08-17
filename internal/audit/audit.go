// Package audit records an append-only trail of import actions so that every
// step of the reconciliation workflow is traceable.
package audit

import (
	"time"

	"reconcileflow/internal/domain"
)

// Action names the kind of event recorded in the audit trail.
type Action string

const (
	ActionImported     Action = "imported"
	ActionQuarantined   Action = "quarantined"
	ActionDeduplicated  Action = "deduplicated"
	ActionMatched       Action = "matched"
	ActionReviewed      Action = "reviewed"
	ActionCheckpointed  Action = "checkpointed"
	ActionSummarized    Action = "summarized"
)

// Entry is a single audit record.
type Entry struct {
	// Sequence is the monotonic position of the entry in the trail.
	Sequence int
	// Action is the kind of event.
	Action Action
	// Scope identifies the affected merchant and provider.
	Scope domain.Scope
	// RecordID is the affected settlement record, if any.
	RecordID domain.RecordID
	// OccurredAt is the event time of the underlying record.
	OccurredAt time.Time
	// RecordedAt is when the entry was written.
	RecordedAt time.Time
	// Detail is a free-form, deterministic description.
	Detail string
}
