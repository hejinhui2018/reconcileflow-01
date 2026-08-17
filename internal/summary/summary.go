// Package summary aggregates reconciliation outcomes into deterministic counts
// and net amounts and renders them as text.
package summary

import (
	"reconcileflow/internal/domain"
	"reconcileflow/internal/matcher"
)

// Summary aggregates the outcome of a single import call. The classification
// counts (Matched, Missing, ...) describe the records reconciled in this call,
// while Imported, Quarantined, Deduplicated and Reviewed describe the call's
// commit progress.
type Summary struct {
	MerchantID     domain.MerchantID
	Provider       domain.Provider
	Imported       int
	Quarantined    int
	Deduplicated   int
	Matched        int
	Missing        int
	Duplicated     int
	AmountMismatch int
	Unmatched      int
	Reviewed       int
	NetAmount      domain.Money
}

// From builds a Summary from reconciliation results and explicit progress
// counters. Classification counts and the net amount are derived from results.
func From(rs []matcher.Result, mid domain.MerchantID, p domain.Provider, imported, quarantined, deduplicated, reviewed int) Summary {
	s := Summary{
		MerchantID:   mid,
		Provider:     p,
		Imported:     imported,
		Quarantined:  quarantined,
		Deduplicated: deduplicated,
		Reviewed:     reviewed,
	}
	var net int64
	netCurrency := ""
	for _, r := range rs {
		switch r.Class {
		case domain.ClassMatched:
			s.Matched++
			net += r.Actual.AmountMinor
			netCurrency = r.Actual.Currency
		case domain.ClassMissing:
			s.Missing++
		case domain.ClassDuplicated:
			s.Duplicated++
		case domain.ClassAmountMismatch:
			s.AmountMismatch++
		case domain.ClassUnmatched:
			s.Unmatched++
		}
	}
	s.NetAmount = domain.Money{AmountMinor: net, Currency: netCurrency}
	return s
}
