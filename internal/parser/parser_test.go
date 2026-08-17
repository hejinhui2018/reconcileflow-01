package parser

import (
	"reflect"
	"testing"
)

func TestCSVParser(t *testing.T) {
	data := []byte("record_id,merchant_id,provider,order_ref,amount,currency,occurred_at\n" +
		"R1,M1,stripe,ref-1,10.00,USD,2026-01-01T00:00:00Z\n" +
		"R2,M1,stripe,ref-2,20.00,EUR,2026-01-02T00:00:00Z\n")
	p := CSVParser{}
	records, err := p.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 {
		t.Fatalf("got %d records want 2", len(records))
	}
	if records[0].RecordID != "R1" || records[0].Amount != "10.00" {
		t.Errorf("record 0 = %+v", records[0])
	}
	if records[1].Currency != "EUR" {
		t.Errorf("record 1 currency = %q", records[1].Currency)
	}
	if p.Format() != FormatCSV {
		t.Errorf("format = %q", p.Format())
	}
}

func TestCSVParserCaseInsensitive(t *testing.T) {
	data := []byte("Record-ID, Amount\nR1, 10\n")
	records, err := CSVParser{}.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if records[0].RecordID != "R1" {
		t.Errorf("RecordID = %q", records[0].RecordID)
	}
	if records[0].Amount != "10" {
		t.Errorf("Amount = %q", records[0].Amount)
	}
}

func TestCSVParserEmpty(t *testing.T) {
	p := CSVParser{}
	if _, err := p.Parse([]byte("")); err == nil {
		t.Fatal("expected error on empty input")
	}
}

func TestJSONParserArray(t *testing.T) {
	data := []byte(`[{"record_id":"R1","amount":"10.00"}]`)
	records, err := JSONParser{}.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("got %d want 1", len(records))
	}
	if records[0].RecordID != "R1" || records[0].Amount != "10.00" {
		t.Errorf("record = %+v", records[0])
	}
}

func TestJSONParserObjectWithRecords(t *testing.T) {
	data := []byte(`{"records":[{"record_id":"R2","amount":"5"}]}`)
	records, err := JSONParser{}.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].RecordID != "R2" {
		t.Fatalf("records = %+v", records)
	}
	jp := JSONParser{}
	if jp.Format() != FormatJSON {
		t.Error("format mismatch")
	}
}

func TestJSONParserInvalid(t *testing.T) {
	jp := JSONParser{}
	if _, err := jp.Parse([]byte(`{"foo":"bar"}`)); err == nil {
		t.Fatal("expected error for object without records")
	}
	if _, err := jp.Parse([]byte(`not json`)); err == nil {
		t.Fatal("expected error for invalid json")
	}
}

func TestSelect(t *testing.T) {
	if _, err := Select(FormatCSV); err != nil {
		t.Fatal(err)
	}
	if _, err := Select(FormatJSON); err != nil {
		t.Fatal(err)
	}
	if _, err := Select(Format("xml")); err == nil {
		t.Fatal("expected error for unknown format")
	}
}

func TestStringify(t *testing.T) {
	cases := []struct {
		in   interface{}
		want string
	}{
		{"hello", "hello"},
		{float64(12), "12"},
		{float64(12.5), "12.5"},
		{true, "true"},
		{false, "false"},
		{nil, ""},
	}
	for _, c := range cases {
		if got := stringify(c.in); got != c.want {
			t.Errorf("stringify(%v) = %q want %q", c.in, got, c.want)
		}
	}
}

func TestFromFieldsDefaults(t *testing.T) {
	r := fromFields(map[string]string{"record_id": "X"})
	if r.RecordID != "X" || r.Amount != "" || r.OrderRef != "" {
		t.Fatalf("unexpected record: %+v", r)
	}
	if !reflect.DeepEqual(r.Raw, map[string]string{"record_id": "X"}) {
		t.Errorf("raw = %v", r.Raw)
	}
}
