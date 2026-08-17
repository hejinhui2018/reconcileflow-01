package summary

import (
	"fmt"
	"io"
	"strings"

	"reconcileflow/internal/currency"
)

// Render writes a deterministic text report of the summary to w.
func (s Summary) Render(w io.Writer) error {
	var b strings.Builder
	fmt.Fprintf(&b, "reconcile summary: merchant=%s provider=%s\n", s.MerchantID, s.Provider)
	fmt.Fprintf(&b, "  imported:        %d\n", s.Imported)
	fmt.Fprintf(&b, "  quarantined:     %d\n", s.Quarantined)
	fmt.Fprintf(&b, "  deduplicated:    %d\n", s.Deduplicated)
	fmt.Fprintf(&b, "  matched:         %d\n", s.Matched)
	fmt.Fprintf(&b, "  missing:         %d\n", s.Missing)
	fmt.Fprintf(&b, "  duplicated:      %d\n", s.Duplicated)
	fmt.Fprintf(&b, "  amount_mismatch: %d\n", s.AmountMismatch)
	fmt.Fprintf(&b, "  unmatched:       %d\n", s.Unmatched)
	fmt.Fprintf(&b, "  review_cases:    %d\n", s.Reviewed)
	if s.NetAmount.Currency != "" {
		fmt.Fprintf(&b, "  net_amount:      %s %s\n",
			currency.FormatAmount(s.NetAmount.AmountMinor, s.NetAmount.Currency), s.NetAmount.Currency)
	}
	_, err := io.WriteString(w, b.String())
	return err
}
