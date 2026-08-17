package parser

import (
	"encoding/json"
	"errors"
	"strconv"
)

// JSONParser parses settlement batches encoded as a JSON array of objects, or
// as an object containing a "records" array. Object keys are matched
// case-insensitively.
type JSONParser struct{}

// Parse decodes the JSON payload into raw records.
func (JSONParser) Parse(data []byte) ([]RawRecord, error) {
	rows, err := decodeRows(data)
	if err != nil {
		return nil, err
	}
	out := make([]RawRecord, 0, len(rows))
	for _, r := range rows {
		m := make(map[string]string, len(r))
		for k, v := range r {
			m[canonicalKey(k)] = stringify(v)
		}
		out = append(out, fromFields(m))
	}
	return out, nil
}

// Format reports the parser's format.
func (JSONParser) Format() Format { return FormatJSON }

// decodeRows accepts either a top-level JSON array of objects or an object with
// a "records" array.
func decodeRows(data []byte) ([]map[string]interface{}, error) {
	var arr []map[string]interface{}
	if err := json.Unmarshal(data, &arr); err == nil {
		return arr, nil
	}
	var obj map[string]interface{}
	if err := json.Unmarshal(data, &obj); err != nil {
		return nil, errors.New("json: payload is neither an array nor an object with records")
	}
	raw, ok := obj["records"]
	if !ok {
		return nil, errors.New("json: object has no \"records\" field")
	}
	list, ok := raw.([]interface{})
	if !ok {
		return nil, errors.New("json: \"records\" is not an array")
	}
	rows := make([]map[string]interface{}, 0, len(list))
	for _, item := range list {
		rm, ok := item.(map[string]interface{})
		if !ok {
			return nil, errors.New("json: record is not an object")
		}
		rows = append(rows, rm)
	}
	return rows, nil
}

// stringify renders a JSON value as a trimmed string for normalization.
func stringify(v interface{}) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		if t {
			return "true"
		}
		return "false"
	case nil:
		return ""
	default:
		b, err := json.Marshal(t)
		if err != nil {
			return ""
		}
		return string(b)
	}
}
