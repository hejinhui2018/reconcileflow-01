// Package dedup detects settlement records that have already been imported
// within the same (merchant, provider) scope so that retried imports do not
// double-count settlements.
package dedup

import "reconcileflow/internal/domain"

// Key identifies a unique settlement record within a scope.
type Key struct {
	MerchantID domain.MerchantID
	Provider   domain.Provider
	RecordID   domain.RecordID
}

// KeyFor builds the dedup key for a record.
func KeyFor(r domain.Record) Key {
	return Key{MerchantID: r.MerchantID, Provider: r.Provider, RecordID: r.ID}
}
