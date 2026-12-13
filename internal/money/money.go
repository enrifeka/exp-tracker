// Package money handles parsing and formatting of amounts stored as integer
// cents (minor units), so that sums never suffer from float rounding.
package money

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// BaseCurrency is the default currency; all exchange rates are expressed
// relative to it and reports are totalled in it.
const BaseCurrency = "ALL"

// ParseAmount parses a user-entered amount into cents. It accepts both
// "1234.50" and "1234,50", as well as thousands separators such as
// "1,234.50", "1.234,50" or "1 234,50". A single separator followed by
// exactly three digits ("1.500", "2,000") is treated as a thousands separator.
func ParseAmount(s string) (int64, error) {
	s = strings.NewReplacer(" ", "", " ", "", " ", "", "'", "").Replace(strings.TrimSpace(s))
	if s == "" {
		return 0, errors.New("shuma është bosh")
	}
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")

	lastComma, lastDot := strings.LastIndex(s, ","), strings.LastIndex(s, ".")
	var intPart, fracPart string
	switch {
	case lastComma >= 0 && lastDot >= 0:
		// Both present: whichever comes last is the decimal separator.
		dec, thou := ",", "."
		if lastDot > lastComma {
			dec, thou = ".", ","
		}
		s = strings.ReplaceAll(s, thou, "")
		intPart, fracPart, _ = strings.Cut(s, dec)
	case lastComma >= 0 || lastDot >= 0:
		sep := ","
		if lastDot >= 0 {
			sep = "."
		}
		parts := strings.Split(s, sep)
		if len(parts) > 2 || len(parts[1]) == 3 {
			intPart = strings.Join(parts, "")
		} else {
			intPart, fracPart = parts[0], parts[1]
		}
	default:
		intPart = s
	}

	if intPart == "" {
		intPart = "0"
	}
	if len(fracPart) > 2 {
		return 0, fmt.Errorf("shuma %q ka më shumë se 2 shifra dhjetore", s)
	}
	fracPart += strings.Repeat("0", 2-len(fracPart))
	units, err := strconv.ParseInt(intPart, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("shuma %q nuk është numër i vlefshëm", s)
	}
	cents, err := strconv.ParseInt(fracPart, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("shuma %q nuk është numër i vlefshëm", s)
	}
	total := units*100 + cents
	if neg {
		total = -total
	}
	return total, nil
}

// Format renders cents in Albanian style: "1 234,50 EUR". Trailing ",00" is
// dropped since Lek amounts are almost always whole.
func Format(cents int64, code string) string {
	s := FormatNumber(cents)
	if code != "" {
		s += " " + code
	}
	return s
}

// FormatNumber renders cents as "1 234,50" without a currency code.
func FormatNumber(cents int64) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	units, frac := cents/100, cents%100
	digits := strconv.FormatInt(units, 10)
	var b strings.Builder
	for i, r := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteRune(' ')
		}
		b.WriteRune(r)
	}
	if frac != 0 {
		fmt.Fprintf(&b, ",%02d", frac)
	}
	return sign + b.String()
}

// InputValue renders cents for an <input> field: "1234.5" style, no grouping.
func InputValue(cents int64) string {
	if cents%100 == 0 {
		return strconv.FormatInt(cents/100, 10)
	}
	return strconv.FormatFloat(float64(cents)/100, 'f', 2, 64)
}

// ToBase converts cents in some currency to base-currency cents.
func ToBase(cents int64, rate float64) int64 {
	return int64(math.Round(float64(cents) * rate))
}

var dateLayouts = []string{
	"2006-01-02", "2006/01/02",
	"02/01/2006", "2/1/2006",
	"02.01.2006", "2.1.2006",
	"02-01-2006", "2-1-2006",
	"02/01/06", "02.01.06",
}

// ParseDate accepts ISO dates and the day-first formats common in Albania
// (dd/mm/yyyy, dd.mm.yyyy, dd-mm-yyyy). It returns the date as YYYY-MM-DD.
func ParseDate(s string) (string, error) {
	s = strings.TrimSpace(s)
	// Tolerate a time component, e.g. "2024-03-01 14:22:00".
	if i := strings.IndexAny(s, " T"); i > 0 {
		s = s[:i]
	}
	for _, layout := range dateLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Format("2006-01-02"), nil
		}
	}
	return "", fmt.Errorf("data %q nuk njihet (përdor p.sh. 2024-03-31 ose 31/03/2024)", s)
}
