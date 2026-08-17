// Package checkpoint persists the last-processed cursor for a (merchant,
// provider) scope so that interrupted imports can resume without loss or
// duplication.
package checkpoint

import (
	"time"

	"reconcileflow/internal/domain"
	"reconcileflow/internal/paging"
)

// Checkpoint records the resume position for a scope.
type Checkpoint struct {
	MerchantID domain.MerchantID
	Provider   domain.Provider
	Cursor     paging.Cursor
	Count      int
	SavedAt    time.Time
}
