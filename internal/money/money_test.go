package money

import "testing"

func TestParseAmount(t *testing.T) {
	cases := map[string]int64{
		"1234":      123400,
		"1234.5":    123450,
		"1234,50":   123450,
		"1,234.50":  123450,
		"1.234,50":  123450,
		"1 234,50":  123450,
		"1.500":     150000,
		"2,000":     200000,
		"1.234.567": 123456700,
		"12,5":      1250,
		"0.99":      99,
		",5":        50,
		"-20":       -2000,
	}
	for in, want := range cases {
		got, err := ParseAmount(in)
		if err != nil {
			t.Errorf("ParseAmount(%q) error: %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("ParseAmount(%q) = %d, want %d", in, got, want)
		}
	}
	for _, bad := range []string{"", "abc", "1.2345", "12a"} {
		if _, err := ParseAmount(bad); err == nil {
			t.Errorf("ParseAmount(%q) expected error", bad)
		}
	}
}

func TestFormat(t *testing.T) {
	cases := map[int64]string{
		123400:    "1 234 ALL",
		123450:    "1 234,50 ALL",
		99:        "0,99 ALL",
		100000000: "1 000 000 ALL",
		-5000:     "-50 ALL",
	}
	for in, want := range cases {
		if got := Format(in, "ALL"); got != want {
			t.Errorf("Format(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestParseDate(t *testing.T) {
	cases := map[string]string{
		"2024-03-31":          "2024-03-31",
		"31/03/2024":          "2024-03-31",
		"1.3.2024":            "2024-03-01",
		"31-03-2024":          "2024-03-31",
		"2024-03-01 14:22:00": "2024-03-01",
	}
	for in, want := range cases {
		got, err := ParseDate(in)
		if err != nil || got != want {
			t.Errorf("ParseDate(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := ParseDate("31/13/2024"); err == nil {
		t.Error("expected error for invalid month")
	}
}
