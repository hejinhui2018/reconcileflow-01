package currency

import "testing"

func TestValid(t *testing.T) {
	if !Valid("USD") {
		t.Fatal("USD should be valid")
	}
	if Valid("XXX") {
		t.Fatal("XXX should be invalid")
	}
}

func TestDecimalPlaces(t *testing.T) {
	if DecimalPlaces("USD") != 2 {
		t.Fatal("USD has 2 decimals")
	}
	if DecimalPlaces("JPY") != 0 {
		t.Fatal("JPY has 0 decimals")
	}
	if DecimalPlaces("UNKNOWN") != 2 {
		t.Fatal("unknown defaults to 2")
	}
}

func TestParseAmount(t *testing.T) {
	cases := []struct {
		in   string
		code string
		want int64
	}{
		{"25.00", "USD", 2500},
		{"25", "USD", 2500},
		{"25.0", "USD", 2500},
		{"25.009", "USD", 2500}, // truncated to 2 decimals
		{"100", "JPY", 100},
		{"100.50", "JPY", 100}, // truncated to 0 decimals
		{"-12.34", "USD", -1234},
		{"+12.34", "USD", 1234},
		{"0.01", "USD", 1},
	}
	for _, c := range cases {
		got, err := ParseAmount(c.in, c.code)
		if err != nil {
			t.Fatalf("ParseAmount(%q,%q) err: %v", c.in, c.code, err)
		}
		if got != c.want {
			t.Errorf("ParseAmount(%q,%q) = %d want %d", c.in, c.code, got, c.want)
		}
	}
}

func TestParseAmountErrors(t *testing.T) {
	bad := []string{"", "abc", "1.2.3"}
	for _, b := range bad {
		if _, err := ParseAmount(b, "USD"); err == nil {
			t.Errorf("ParseAmount(%q) expected error", b)
		}
	}
}

func TestFormatAmount(t *testing.T) {
	if got := FormatAmount(2500, "USD"); got != "25.00" {
		t.Fatalf("FormatAmount(2500,USD) = %q want 25.00", got)
	}
	if got := FormatAmount(100, "JPY"); got != "100" {
		t.Fatalf("FormatAmount(100,JPY) = %q want 100", got)
	}
	if got := FormatAmount(-1234, "USD"); got != "-12.34" {
		t.Fatalf("FormatAmount(-1234,USD) = %q want -12.34", got)
	}
	if got := FormatAmount(5, "USD"); got != "0.05" {
		t.Fatalf("FormatAmount(5,USD) = %q want 0.05", got)
	}
}

func TestCodesDeterministic(t *testing.T) {
	c := Codes()
	if len(c) == 0 {
		t.Fatal("expected non-empty currency codes")
	}
	for i := 1; i < len(c); i++ {
		if c[i-1] > c[i] {
			t.Fatalf("codes not sorted: %v", c)
		}
	}
}
