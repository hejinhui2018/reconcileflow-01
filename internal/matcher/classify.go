package matcher

import (
	"sort"

	"reconcileflow/internal/domain"
)

// SortResults orders results deterministically by (order_ref, record_id).
func SortResults(rs []Result) {
	sort.SliceStable(rs, func(i, j int) bool {
		if rs[i].OrderRef != rs[j].OrderRef {
			return rs[i].OrderRef < rs[j].OrderRef
		}
		return string(rs[i].RecordID) < string(rs[j].RecordID)
	})
}

// CountByClass returns a map of classification to count.
func CountByClass(rs []Result) map[domain.Classification]int {
	counts := make(map[domain.Classification]int)
	for _, r := range rs {
		counts[r.Class]++
	}
	return counts
}
