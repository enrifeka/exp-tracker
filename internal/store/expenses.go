package store

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"exp-tracker/internal/money"
)

type Expense struct {
	ID           int64
	UserID       int64
	Date         string // YYYY-MM-DD
	AmountCents  int64
	Currency     string
	RateToAll    float64
	CategoryID   int64
	CategoryName string
	Description  string
}

// AllCents is the amount converted to ALL using the rate stored with the expense.
func (e Expense) AllCents() int64 { return money.ToBase(e.AmountCents, e.RateToAll) }

// Filter narrows expenses for lists and charts. UserID is mandatory: every
// query is scoped to one account. Other zero values mean "no filter".
type Filter struct {
	UserID     int64
	Query      string // free text, matched against description and category name
	CategoryID int64
	Currency   string
	From, To   string // inclusive, YYYY-MM-DD
}

// FilterFromQuery reads a Filter from URL query parameters.
func FilterFromQuery(v url.Values) Filter {
	f := Filter{
		Query:    strings.TrimSpace(v.Get("q")),
		Currency: v.Get("currency"),
	}
	f.CategoryID, _ = strconv.ParseInt(v.Get("category"), 10, 64)
	if d, err := money.ParseDate(v.Get("from")); err == nil {
		f.From = d
	}
	if d, err := money.ParseDate(v.Get("to")); err == nil {
		f.To = d
	}
	return f
}

// Values is the inverse of FilterFromQuery, used to build links that keep the filter.
func (f Filter) Values() url.Values {
	v := url.Values{}
	set := func(k, val string) {
		if val != "" {
			v.Set(k, val)
		}
	}
	set("q", f.Query)
	set("currency", f.Currency)
	set("from", f.From)
	set("to", f.To)
	if f.CategoryID > 0 {
		v.Set("category", strconv.FormatInt(f.CategoryID, 10))
	}
	return v
}

// IsZero reports whether no user-visible filter is set.
func (f Filter) IsZero() bool { return f == Filter{UserID: f.UserID} }

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func (f Filter) where() (string, []any) {
	conds := []string{`e.user_id = ?`}
	args := []any{f.UserID}
	// Every word must match somewhere, so "ushqim tirane" narrows rather than widens.
	for _, word := range strings.Fields(f.Query) {
		like := "%" + likeEscaper.Replace(word) + "%"
		conds = append(conds, `(e.description LIKE ? ESCAPE '\' OR c.name LIKE ? ESCAPE '\')`)
		args = append(args, like, like)
	}
	if f.CategoryID > 0 {
		conds = append(conds, `e.category_id = ?`)
		args = append(args, f.CategoryID)
	}
	if f.Currency != "" {
		conds = append(conds, `e.currency = ?`)
		args = append(args, f.Currency)
	}
	if f.From != "" {
		conds = append(conds, `e.date >= ?`)
		args = append(args, f.From)
	}
	if f.To != "" {
		conds = append(conds, `e.date <= ?`)
		args = append(args, f.To)
	}
	return "WHERE " + strings.Join(conds, " AND "), args
}

const expenseCols = `e.id, e.date, e.amount_cents, e.currency, e.rate_to_all, e.category_id, c.name, e.description`
const expenseFrom = `FROM expenses e JOIN categories c ON c.id = e.category_id`

func scanExpense(sc interface{ Scan(...any) error }) (Expense, error) {
	var e Expense
	err := sc.Scan(&e.ID, &e.Date, &e.AmountCents, &e.Currency, &e.RateToAll, &e.CategoryID, &e.CategoryName, &e.Description)
	return e, err
}

// Expenses returns a page of matching expenses, newest first.
func (s *Store) Expenses(f Filter, limit, offset int) ([]Expense, error) {
	where, args := f.where()
	rows, err := s.db.Query(`SELECT `+expenseCols+` `+expenseFrom+` `+where+`
		ORDER BY e.date DESC, e.id DESC LIMIT ? OFFSET ?`, append(args, limit, offset)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Expense
	for rows.Next() {
		e, err := scanExpense(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

type Summary struct {
	Count       int
	TotalCents  int64 // in ALL
	First, Last string
}

func (s *Store) Summary(f Filter) (Summary, error) {
	where, args := f.where()
	var sum Summary
	var first, last sql.NullString
	err := s.db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(CAST(ROUND(e.amount_cents * e.rate_to_all) AS INTEGER)), 0), MIN(e.date), MAX(e.date) `+
		expenseFrom+` `+where, args...).Scan(&sum.Count, &sum.TotalCents, &first, &last)
	sum.First, sum.Last = first.String, last.String
	return sum, err
}

func (s *Store) Expense(userID, id int64) (Expense, error) {
	e, err := scanExpense(s.db.QueryRow(`SELECT `+expenseCols+` `+expenseFrom+` WHERE e.id = ? AND e.user_id = ?`, id, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return e, ErrNotFound
	}
	return e, err
}

func (s *Store) validateExpense(e *Expense) error {
	if _, err := time.Parse("2006-01-02", e.Date); err != nil {
		return errors.New("data nuk është e vlefshme")
	}
	if e.AmountCents <= 0 {
		return errors.New("shuma duhet të jetë më e madhe se 0")
	}
	if e.CategoryID <= 0 {
		return errors.New("zgjidh një kategori")
	}
	if ok, err := s.ownsCategory(e.UserID, e.CategoryID); err != nil {
		return err
	} else if !ok {
		return errors.New("kategoria nuk ekziston")
	}
	if e.Currency == "" {
		e.Currency = money.BaseCurrency
	}
	e.Description = strings.TrimSpace(e.Description)
	return nil
}

// CreateExpense stores a new expense, snapshotting the currency's current rate.
func (s *Store) CreateExpense(e Expense) (int64, error) {
	if err := s.validateExpense(&e); err != nil {
		return 0, err
	}
	cur, err := s.Currency(e.Currency)
	if err != nil {
		return 0, err
	}
	res, err := s.db.Exec(`INSERT INTO expenses (user_id, date, amount_cents, currency, rate_to_all, category_id, description)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, e.UserID, e.Date, e.AmountCents, cur.Code, cur.RateToAll, e.CategoryID, e.Description)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// UpdateExpense keeps the original rate unless the currency changed.
func (s *Store) UpdateExpense(e Expense) error {
	if err := s.validateExpense(&e); err != nil {
		return err
	}
	old, err := s.Expense(e.UserID, e.ID)
	if err != nil {
		return err
	}
	rate := old.RateToAll
	if old.Currency != e.Currency {
		cur, err := s.Currency(e.Currency)
		if err != nil {
			return err
		}
		rate = cur.RateToAll
	}
	_, err = s.db.Exec(`UPDATE expenses SET date = ?, amount_cents = ?, currency = ?, rate_to_all = ?, category_id = ?, description = ?
		WHERE id = ? AND user_id = ?`, e.Date, e.AmountCents, e.Currency, rate, e.CategoryID, e.Description, e.ID, e.UserID)
	return err
}

func (s *Store) DeleteExpense(userID, id int64) error {
	res, err := s.db.Exec(`DELETE FROM expenses WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// ImportRow is one parsed line of a historical file.
type ImportRow struct {
	Line        int
	Date        string
	AmountCents int64
	Currency    string  // empty means ALL
	Rate        float64 // 0 means use the currency's current rate
	Category    string  // created if it doesn't exist
	Description string
}

// CheckImport reports rows whose currency doesn't exist, so a file's
// problems can be listed all at once before anything is written.
func (s *Store) CheckImport(rows []ImportRow) ([]error, error) {
	currencies, err := s.Currencies()
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, c := range currencies {
		known[c.Code] = true
	}
	var errs []error
	for _, r := range rows {
		if r.Currency != "" && !known[strings.ToUpper(r.Currency)] {
			errs = append(errs, fmt.Errorf("rreshti %d: monedha %q nuk ekziston, shtoje te faqja Monedhat", r.Line, r.Currency))
		}
	}
	return errs, nil
}

type ImportResult struct {
	Inserted      int
	NewCategories []string
}

// Import inserts all rows for one user in a single transaction: either every
// row goes in or none does.
func (s *Store) Import(userID int64, rows []ImportRow) (ImportResult, error) {
	var res ImportResult
	currencies, err := s.Currencies()
	if err != nil {
		return res, err
	}
	rates := map[string]float64{}
	for _, c := range currencies {
		rates[c.Code] = c.RateToAll
	}
	cats, err := s.Categories(userID)
	if err != nil {
		return res, err
	}
	catIDs := map[string]int64{}
	for _, c := range cats {
		catIDs[strings.ToLower(c.Name)] = c.ID
	}

	tx, err := s.db.Begin()
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(`INSERT INTO expenses (user_id, date, amount_cents, currency, rate_to_all, category_id, description)
		VALUES (?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return res, err
	}
	defer stmt.Close()

	for _, r := range rows {
		code := strings.ToUpper(r.Currency)
		if code == "" {
			code = money.BaseCurrency
		}
		current, ok := rates[code]
		if !ok {
			return res, fmt.Errorf("rreshti %d: monedha %q nuk ekziston, shtoje te faqja Monedhat", r.Line, code)
		}
		rate := r.Rate
		if rate == 0 {
			rate = current
		}
		catName := strings.TrimSpace(r.Category)
		if catName == "" {
			catName = "Të tjera"
		}
		catID, ok := catIDs[strings.ToLower(catName)]
		if !ok {
			if catID, err = createCategory(tx, userID, catName); err != nil {
				return res, fmt.Errorf("rreshti %d: %w", r.Line, err)
			}
			catIDs[strings.ToLower(catName)] = catID
			res.NewCategories = append(res.NewCategories, catName)
		}
		if _, err := stmt.Exec(userID, r.Date, r.AmountCents, code, rate, catID, strings.TrimSpace(r.Description)); err != nil {
			return res, fmt.Errorf("rreshti %d: %w", r.Line, err)
		}
		res.Inserted++
	}
	return res, tx.Commit()
}
