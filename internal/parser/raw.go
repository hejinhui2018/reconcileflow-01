package parser

import "strings"

// canonicalKey lowercases and trims a field name and normalizes hyphens to
// underscores so that "Record-ID" and "record_id" map to the same field.
func canonicalKey(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	return strings.ReplaceAll(s, "-", "_")
}

// fromFields builds a RawRecord from a lowercased field map. Missing keys are
// treated as empty strings.
func fromFields(m map[string]string) RawRecord {
	return RawRecord{
		RecordID:   m["record_id"],
		MerchantID: m["merchant_id"],
		Provider:   m["provider"],
		OrderRef:   m["order_ref"],
		Amount:     m["amount"],
		Currency:   m["currency"],
		OccurredAt: m["occurred_at"],
		Raw:        m,
	}
}

// lowerKeys builds a map keyed by lowercased, trimmed field names from a slice
// of header/name strings paired with values. Hyphens are normalized to
// underscores so that "Record-ID" and "record_id" map to the same field.
func lowerKeys(names, values []string) map[string]string {
	m := make(map[string]string, len(names))
	for i, n := range names {
		key := strings.ToLower(strings.TrimSpace(n))
		key = strings.ReplaceAll(key, "-", "_")
		if i < len(values) {
			m[key] = strings.TrimSpace(values[i])
		}
	}
	return m
}
