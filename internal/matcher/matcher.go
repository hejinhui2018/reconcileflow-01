package matcher

import "reconcileflow/internal/domain"

// Matcher reconciles settlement records against orders for a single merchant.
type Matcher struct{}

// New returns a Matcher.
func New() *Matcher { return &Matcher{} }

// Match classifies each record against the provided orders and reports any
// orders that have no corresponding settlement.
func (Matcher) Match(records []domain.Record, orders []domain.Order) []Result {
	orderByRef := make(map[string][]domain.Order)
	for _, o := range orders {
		orderByRef[o.OrderRef] = append(orderByRef[o.OrderRef], o)
	}
	recordsByRef := make(map[string][]domain.Record)
	for _, r := range records {
		recordsByRef[r.OrderRef] = append(recordsByRef[r.OrderRef], r)
	}

	results := make([]Result, 0, len(records)+len(orders))

	for _, r := range records {
		ord, ok := orderByRef[r.OrderRef]
		if !ok || len(ord) == 0 {
			results = append(results, Result{
				RecordID: r.ID,
				OrderRef: r.OrderRef,
				Class:    domain.ClassUnmatched,
				Actual:   r.Amount,
			})
			continue
		}
		o := ord[0]
		if len(recordsByRef[r.OrderRef]) > 1 {
			results = append(results, Result{
				RecordID: r.ID,
				OrderID:  o.ID,
				OrderRef: r.OrderRef,
				Class:    domain.ClassDuplicated,
				Expected: o.Amount,
				Actual:   r.Amount,
			})
			continue
		}
		if !o.Amount.Equal(r.Amount) {
			results = append(results, Result{
				RecordID: r.ID,
				OrderID:  o.ID,
				OrderRef: r.OrderRef,
				Class:    domain.ClassAmountMismatch,
				Expected: o.Amount,
				Actual:   r.Amount,
			})
			continue
		}
		results = append(results, Result{
			RecordID: r.ID,
			OrderID:  o.ID,
			OrderRef: r.OrderRef,
			Class:    domain.ClassMatched,
			Expected: o.Amount,
			Actual:   r.Amount,
		})
	}

	// Orders without any settlement record are missing.
	refsForOrdersWithRecords := make(map[string]bool)
	for _, r := range records {
		if _, ok := orderByRef[r.OrderRef]; ok {
			refsForOrdersWithRecords[r.OrderRef] = true
		}
	}
	for _, o := range orders {
		if !refsForOrdersWithRecords[o.OrderRef] {
			results = append(results, Result{
				OrderID:  o.ID,
				OrderRef: o.OrderRef,
				Class:    domain.ClassMissing,
				Expected: o.Amount,
			})
		}
	}

	SortResults(results)
	return results
}
