// Package currency provides ISO 4217 currency validation and minor-unit amount
// parsing so that monetary values can be handled exactly as integers.
package currency

// decimals maps ISO 4217 currency codes to the number of decimal places in
// their minor units. The set covers common settlement currencies.
var decimals = map[string]int{
	"USD": 2,
	"EUR": 2,
	"GBP": 2,
	"JPY": 0,
	"CHF": 2,
	"AUD": 2,
	"CAD": 2,
	"CNY": 2,
	"SGD": 2,
	"HKD": 2,
	"NZD": 2,
	"SEK": 2,
	"NOK": 2,
	"DKK": 2,
	"PLN": 2,
	"INR": 2,
	"BRL": 2,
	"MXN": 2,
	"ZAR": 2,
	"KRW": 0,
}

// Valid reports whether code is a recognized ISO 4217 currency.
func Valid(code string) bool {
	_, ok := decimals[code]
	return ok
}

// DecimalPlaces returns the number of minor-unit decimal places for code. For
// unknown codes it defaults to 2, the most common case.
func DecimalPlaces(code string) int {
	if d, ok := decimals[code]; ok {
		return d
	}
	return 2
}

// Codes returns the supported currency codes. The result is deterministic and
// sorted, making it suitable for documentation and tests.
func Codes() []string {
	out := make([]string, 0, len(decimals))
	for k := range decimals {
		out = append(out, k)
	}
	// Simple deterministic ordering without importing sort would require a
	// manual approach; sort is available in the standard library.
	sortStrings(out)
	return out
}
