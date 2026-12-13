package store

import (
	"time"
)

// Granularity is the bucket size for the over-time chart.
type Granularity string

const (
	Day   Granularity = "day"
	Month Granularity = "month"
	Year  Granularity = "year"
)

func ParseGranularity(s string) Granularity {
	switch Granularity(s) {
	case Day, Year:
		return Granularity(s)
	}
	return Month
}

// layout is the Go time layout matching the bucket label produced in SQL.
func (g Granularity) layout() string {
	switch g {
	case Day:
		return "2006-01-02"
	case Year:
		return "2006"
	}
	return "2006-01"
}

func (g Granularity) sqlExpr() string {
	switch g {
	case Day:
		return "e.date"
	case Year:
		return "substr(e.date, 1, 4)"
	}
	return "substr(e.date, 1, 7)"
}

func (g Granularity) next(t time.Time) time.Time {
	switch g {
	case Day:
		return t.AddDate(0, 0, 1)
	case Year:
		return t.AddDate(1, 0, 0)
	}
	return t.AddDate(0, 1, 0)
}

type Point struct {
	Label string `json:"label"`
	Cents int64  `json:"cents"`
}

// TotalsByPeriod sums matching expenses (in ALL) per day/month/year. Empty
// periods between the first and last are filled with zero so gaps are visible.
func (s *Store) TotalsByPeriod(f Filter, g Granularity) ([]Point, error) {
	where, args := f.where()
	rows, err := s.db.Query(`SELECT `+g.sqlExpr()+` AS bucket, SUM(CAST(ROUND(e.amount_cents * e.rate_to_all) AS INTEGER)) `+
		expenseFrom+` `+where+` GROUP BY bucket ORDER BY bucket`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var raw []Point
	for rows.Next() {
		var p Point
		if err := rows.Scan(&p.Label, &p.Cents); err != nil {
			return nil, err
		}
		raw = append(raw, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return fillGaps(raw, g), nil
}

func fillGaps(raw []Point, g Granularity) []Point {
	if len(raw) < 2 {
		return raw
	}
	start, err1 := time.Parse(g.layout(), raw[0].Label)
	end, err2 := time.Parse(g.layout(), raw[len(raw)-1].Label)
	if err1 != nil || err2 != nil {
		return raw
	}
	byLabel := make(map[string]int64, len(raw))
	for _, p := range raw {
		byLabel[p.Label] = p.Cents
	}
	var out []Point
	for t := start; !t.After(end); t = g.next(t) {
		label := t.Format(g.layout())
		out = append(out, Point{Label: label, Cents: byLabel[label]})
	}
	return out
}

type CategoryTotal struct {
	ID    int64   `json:"id"`
	Name  string  `json:"name"`
	Count int     `json:"count"`
	Cents int64   `json:"cents"`
	Share float64 `json:"share"` // 0..1 of the filtered total
}

// TotalsByCategory sums matching expenses (in ALL) per category, largest first.
func (s *Store) TotalsByCategory(f Filter) ([]CategoryTotal, error) {
	where, args := f.where()
	rows, err := s.db.Query(`SELECT c.id, c.name, COUNT(*), SUM(CAST(ROUND(e.amount_cents * e.rate_to_all) AS INTEGER)) AS total `+
		expenseFrom+` `+where+` GROUP BY c.id ORDER BY total DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CategoryTotal
	var sum int64
	for rows.Next() {
		var c CategoryTotal
		if err := rows.Scan(&c.ID, &c.Name, &c.Count, &c.Cents); err != nil {
			return nil, err
		}
		sum += c.Cents
		out = append(out, c)
	}
	if sum > 0 {
		for i := range out {
			out[i].Share = float64(out[i].Cents) / float64(sum)
		}
	}
	return out, rows.Err()
}
