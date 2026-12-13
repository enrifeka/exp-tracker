// Package importer reads historical expense files into store.ImportRow values.
//
// Expected CSV layout (header names are case-insensitive, English or Albanian,
// column order doesn't matter; separator , ; or tab is detected automatically):
//
//	date/data, amount/shuma, currency/monedha, category/kategoria, description/pershkrimi, rate/kursi
//
// Only date and amount are required. Currency defaults to ALL, category to "Të tjera".
//
// Signed exports (e.g. Monefy) are supported too: when a file contains negative
// amounts, negatives are expenses and positives are income, which is skipped.
package importer

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"exp-tracker/internal/money"
	"exp-tracker/internal/store"
)

var headerAliases = map[string][]string{
	"date":        {"date", "data", "dita"},
	"amount":      {"amount", "shuma", "vlera", "shpenzimi", "cmimi", "çmimi"},
	"currency":    {"currency", "monedha", "valuta"},
	"category":    {"category", "kategoria", "kategori"},
	"description": {"description", "pershkrimi", "përshkrimi", "pershkrim", "përshkrim", "shenim", "shënim", "note", "notes"},
	"rate":        {"rate", "kursi", "exchange_rate"},
}

// RowError describes a problem with a specific line of the input.
type RowError struct {
	Line int
	Err  error
}

func (e RowError) Error() string { return fmt.Sprintf("rreshti %d: %v", e.Line, e.Err) }

// Result is the outcome of parsing a file.
type Result struct {
	Rows   []store.ImportRow // expenses to import, amounts always positive
	Income []store.ImportRow // positive rows of a signed file, not imported
}

// ParseCSV parses the whole file. It returns every row that parsed and a
// list of per-row errors; callers should refuse to import if errs is non-empty.
func ParseCSV(r io.Reader) (res Result, errs []error) {
	br := bufio.NewReader(r)
	if b, _ := br.Peek(3); bytes.Equal(b, []byte{0xEF, 0xBB, 0xBF}) {
		br.Discard(3) // UTF-8 BOM written by Excel
	}
	firstLine, _ := br.Peek(4096)
	cr := csv.NewReader(br)
	cr.Comma = detectSeparator(firstLine)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true

	header, err := cr.Read()
	if err != nil {
		return res, []error{fmt.Errorf("nuk lexohet koka e skedarit: %w", err)}
	}
	cols := mapColumns(header)
	if _, ok := cols["date"]; !ok {
		return res, []error{errors.New(`mungon kolona e datës ("date" ose "data")`)}
	}
	if _, ok := cols["amount"]; !ok {
		return res, []error{errors.New(`mungon kolona e shumës ("amount" ose "shuma")`)}
	}

	var rows []store.ImportRow
	signed := false
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			var pe *csv.ParseError
			if errors.As(err, &pe) {
				errs = append(errs, RowError{pe.StartLine, pe.Err})
				continue
			}
			return res, append(errs, err)
		}
		line, _ := cr.FieldPos(0) // real line number; the reader skips blank lines
		get := func(name string) string {
			if i, ok := cols[name]; ok && i < len(rec) {
				return strings.TrimSpace(rec[i])
			}
			return ""
		}
		if isBlank(rec) {
			continue
		}
		row := store.ImportRow{
			Line:        line,
			Currency:    strings.ToUpper(get("currency")),
			Category:    get("category"),
			Description: get("description"),
		}
		if row.Date, err = money.ParseDate(get("date")); err != nil {
			errs = append(errs, RowError{line, err})
			continue
		}
		if row.AmountCents, err = money.ParseAmount(get("amount")); err != nil {
			errs = append(errs, RowError{line, err})
			continue
		}
		if row.AmountCents == 0 {
			errs = append(errs, RowError{line, errors.New("shuma është 0")})
			continue
		}
		signed = signed || row.AmountCents < 0
		if s := get("rate"); s != "" {
			if row.Rate, err = strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64); err != nil || row.Rate <= 0 {
				errs = append(errs, RowError{line, fmt.Errorf("kursi %q nuk është i vlefshëm", s)})
				continue
			}
		}
		rows = append(rows, row)
	}

	for _, row := range rows {
		switch {
		case !signed:
			res.Rows = append(res.Rows, row)
		case row.AmountCents < 0:
			row.AmountCents = -row.AmountCents
			res.Rows = append(res.Rows, row)
		default:
			res.Income = append(res.Income, row)
		}
	}
	return res, errs
}

func detectSeparator(sample []byte) rune {
	if i := bytes.IndexByte(sample, '\n'); i >= 0 {
		sample = sample[:i]
	}
	best, bestN := ',', bytes.Count(sample, []byte{','})
	for _, sep := range []rune{';', '\t'} {
		if n := bytes.Count(sample, []byte(string(sep))); n > bestN {
			best, bestN = sep, n
		}
	}
	return best
}

func mapColumns(header []string) map[string]int {
	cols := map[string]int{}
	for i, h := range header {
		h = strings.ToLower(strings.TrimSpace(h))
		for field, aliases := range headerAliases {
			for _, a := range aliases {
				if h == a {
					if _, seen := cols[field]; !seen {
						cols[field] = i
					}
				}
			}
		}
	}
	return cols
}

func isBlank(rec []string) bool {
	for _, f := range rec {
		if strings.TrimSpace(f) != "" {
			return false
		}
	}
	return true
}
