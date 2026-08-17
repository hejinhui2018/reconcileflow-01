// Package normalizer converts raw parsed records into normalized domain
// records, applying currency, amount, timestamp and reference normalization.
package normalizer

import (
	"fmt"
	"strings"

	"reconcileflow/internal/currency"
	"reconcileflow/internal/domain"
	"reconcileflow/internal/parser"
)

// Normalizer converts RawRecords into domain.Records.
type Normalizer struct{}

// New returns a Normalizer.
func New() *Normalizer { return &Normalizer{} }

// Normalize converts a raw record into a domain Record or returns a domain.Reason
// describing why the row is malformed and should be quarantined.
func (Normalizer) Normalize(raw parser.RawRecord) (domain.Record, error) {
	id := strings.TrimSpace(raw.RecordID)
	if id == "" {
		return domain.Record{}, domain.NewReason("missing_record_id", "record_id is required")
	}
	merchant := strings.TrimSpace(raw.MerchantID)
	if merchant == "" {
		return domain.Record{}, domain.NewReason("missing_merchant", "merchant_id is required")
	}
	prov := strings.TrimSpace(raw.Provider)
	if prov == "" {
		return domain.Record{}, domain.NewReason("missing_provider", "provider is required")
	}
	code := strings.ToUpper(strings.TrimSpace(raw.Currency))
	if code == "" {
		return domain.Record{}, domain.NewReason("missing_currency", "currency is required")
	}
	amount, err := currency.ParseAmount(raw.Amount, code)
	if err != nil {
		return domain.Record{}, domain.NewReason("invalid_amount", err.Error())
	}
	occ, err := parseTime(strings.TrimSpace(raw.OccurredAt))
	if err != nil {
		return domain.Record{}, domain.NewReason("invalid_timestamp", err.Error())
	}
	return domain.Record{
		ID:         domain.RecordID(id),
		MerchantID: domain.MerchantID(merchant),
		Provider:   domain.Provider(prov),
		OrderRef:   normalizeRef(raw.OrderRef),
		Amount:     domain.Money{AmountMinor: amount, Currency: code},
		OccurredAt: occ.UTC(),
		Raw:        raw.Raw,
	}, nil
}

// normalizeRef trims and uppercases the external reference so that matching is
// insensitive to incidental casing or whitespace differences.
func normalizeRef(s string) string {
	return strings.ToUpper(strings.TrimSpace(s))
}

func timeParseError(s string) error {
	return fmt.Errorf("unparseable timestamp %q", s)
}
