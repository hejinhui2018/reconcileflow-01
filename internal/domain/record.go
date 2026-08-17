package domain

import "time"

// Record is a normalized settlement record imported from a provider batch.
type Record struct {
	// ID is the provider-assigned identifier for the settlement record.
	ID RecordID
	// MerchantID is the merchant the settlement applies to.
	MerchantID MerchantID
	// Provider is the source payment provider.
	Provider Provider
	// OrderRef is the external reference linking the settlement to an order.
	OrderRef string
	// Amount is the settled amount in minor units.
	Amount Money
	// OccurredAt is when the settlement occurred, normalized to UTC.
	OccurredAt time.Time
	// Raw preserves the original parsed fields for auditing.
	Raw map[string]string
}
