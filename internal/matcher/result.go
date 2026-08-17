// Package matcher reconciles settlement records against merchant orders and
// classifies the outcome of each comparison.
package matcher

import "reconcileflow/internal/domain"

// Result is the reconciliation outcome for a record or order.
type Result struct {
	// RecordID is the settlement record, empty for missing orders.
	RecordID domain.RecordID
	// OrderID is the matched order, empty for unmatched records.
	OrderID domain.OrderID
	// OrderRef is the external reference shared by the record and order.
	OrderRef string
	// Class is the reconciliation classification.
	Class domain.Classification
	// Expected is the order amount where applicable.
	Expected domain.Money
	// Actual is the settlement amount where applicable.
	Actual domain.Money
}
