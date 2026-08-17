package parser

import (
	"encoding/csv"
	"errors"
	"io"
	"strings"
)

// CSVParser parses comma-separated settlement batches. The first line is the
// header row; column names are matched case-insensitively after trimming
// surrounding whitespace.
type CSVParser struct {
	// Delimiter overrides the default comma. A zero value means comma.
	Delimiter rune
}

// Parse decodes the CSV payload into raw records.
func (p CSVParser) Parse(data []byte) ([]RawRecord, error) {
	delim := p.Delimiter
	if delim == 0 {
		delim = ','
	}
	r := csv.NewReader(strings.NewReader(string(data)))
	r.Comma = delim
	r.FieldsPerRecord = -1 // allow variable trailing fields, handled per-row
	r.TrimLeadingSpace = true

	header, err := r.Read()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, errors.New("csv: empty input")
		}
		return nil, err
	}
	var out []RawRecord
	for {
		row, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		m := lowerKeys(header, row)
		out = append(out, fromFields(m))
	}
	return out, nil
}

// Format reports the parser's format.
func (CSVParser) Format() Format { return FormatCSV }
