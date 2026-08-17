// Package domain defines the core business types for ReconcileFlow.
//
// These types describe settlement records, merchant orders, money and the
// reconciliation classifications produced by the matching pipeline. The
// package depends only on the standard library so that it can be reused by
// every other package without introducing cycles.
package domain

// MerchantID identifies the merchant scope of a batch or order.
type MerchantID string

// Provider identifies the payment provider scope of a batch.
type Provider string

// RecordID identifies a settlement record within a provider batch.
type RecordID string

// OrderID identifies a merchant order.
type OrderID string

// String returns the underlying string value of the identifiers. The methods
// keep the typed identifiers usable in formatting and string-keyed maps while
// remaining distinct from plain strings at the type level.
func (m MerchantID) String() string { return string(m) }
func (p Provider) String() string   { return string(p) }
func (r RecordID) String() string   { return string(r) }
func (o OrderID) String() string     { return string(o) }

// Scope identifies a (merchant, provider) boundary used by deduplication and
// checkpointing so that retried imports never cross merchant or provider lines.
type Scope struct {
	MerchantID MerchantID
	Provider   Provider
}
