package currency

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseAmount converts a decimal amount string into minor units for the given
// currency. For example, ParseAmount("12.34", "USD") returns 1234.
//
// The fraction part is padded or truncated to the currency's decimal places.
// Truncation is used (not rounding) so the conversion is predictable.
func ParseAmount(s string, code string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty amount")
	}
	neg := false
	switch {
	case strings.HasPrefix(s, "-"):
		neg = true
		s = s[1:]
	case strings.HasPrefix(s, "+"):
		s = s[1:]
	}
	parts := strings.SplitN(s, ".", 2)
	whole := parts[0]
	frac := ""
	if len(parts) == 2 {
		frac = parts[1]
	}
	if whole == "" && frac == "" {
		return 0, fmt.Errorf("invalid amount %q", s)
	}
	dp := DecimalPlaces(code)
	if len(frac) > dp {
		frac = frac[:dp]
	}
	for len(frac) < dp {
		frac += "0"
	}
	combined := whole + frac
	if combined == "" {
		return 0, fmt.Errorf("invalid amount %q", s)
	}
	v, err := strconv.ParseInt(combined, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid amount %q: %w", s, err)
	}
	if neg {
		v = -v
	}
	return v, nil
}

// FormatAmount renders minor units as a decimal string for the given currency.
// It is the inverse of ParseAmount for non-negative semantics and keeps output
// deterministic.
func FormatAmount(minor int64, code string) string {
	dp := DecimalPlaces(code)
	if dp == 0 {
		return strconv.FormatInt(minor, 10)
	}
	neg := minor < 0
	if neg {
		minor = -minor
	}
	div := int64(1)
	for i := 0; i < dp; i++ {
		div *= 10
	}
	whole := minor / div
	frac := minor % div
	out := strconv.FormatInt(whole, 10) + "." + padInt(frac, dp)
	if neg {
		out = "-" + out
	}
	return out
}

func padInt(v int64, width int) string {
	s := strconv.FormatInt(v, 10)
	for len(s) < width {
		s = "0" + s
	}
	return s
}

// sortStrings sorts a slice in place using insertion sort. It avoids pulling in
// the sort package in this small helper while remaining deterministic.
func sortStrings(a []string) {
	for i := 1; i < len(a); i++ {
		j := i
		for j > 0 && a[j-1] > a[j] {
			a[j-1], a[j] = a[j], a[j-1]
			j--
		}
	}
}
