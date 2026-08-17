package domain

import "time"

// Order is a merchant order against which settlement records are reconciled.
type Order struct {
	// ID is the merchant-assigned order identifier.
	ID OrderID
	// MerchantID is the merchant that owns the order.
	MerchantID MerchantID
	// OrderRef is the external reference used to link settlements to the order.
	OrderRef string
	// Amount is the expected settlement amount in minor units.
	Amount Money
	// CreatedAt is when the order was created.
	CreatedAt time.Time
}
