// Package parser reads settlement batches in CSV or JSON form and produces
// raw, untyped records for downstream normalization.
package parser

// RawRecord is an unparsed settlement row whose fields are still strings. The
// Raw map preserves every original field so that malformed rows can be audited
// verbatim.
type RawRecord struct {
	RecordID   string
	MerchantID string
	Provider   string
	OrderRef   string
	Amount     string
	Currency   string
	OccurredAt string
	Raw        map[string]string
}

// Format identifies the input encoding of a batch.
type Format string

const (
	// FormatCSV is comma-separated input with a header row.
	FormatCSV Format = "csv"
	// FormatJSON is a JSON array (or object with a "records" array).
	FormatJSON Format = "json"
)

// Parser parses a batch payload into raw records.
type Parser interface {
	Parse(data []byte) ([]RawRecord, error)
	Format() Format
}

// Select returns the parser for the given format, or an error if it is unknown.
func Select(f Format) (Parser, error) {
	switch f {
	case FormatCSV:
		return CSVParser{}, nil
	case FormatJSON:
		return JSONParser{}, nil
	default:
		return nil, errUnknownFormat(f)
	}
}
