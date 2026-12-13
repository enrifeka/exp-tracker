package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"exp-tracker/internal/money"
)

var (
	ErrNotFound = errors.New("nuk u gjet")
	ErrInUse    = errors.New("përdoret nga shpenzime ekzistuese")
)

type Currency struct {
	Code      string
	Name      string
	Symbol    string
	RateToAll float64
	InUse     int // number of expenses in this currency
}

func (c Currency) IsBase() bool { return c.Code == money.BaseCurrency }

type Category struct {
	ID         int64
	Name       string
	Count      int
	TotalCents int64 // in ALL
}

func (s *Store) Currencies() ([]Currency, error) {
	rows, err := s.db.Query(`
		SELECT c.code, c.name, c.symbol, c.rate_to_all,
		       (SELECT COUNT(*) FROM expenses e WHERE e.currency = c.code)
		FROM currencies c
		ORDER BY c.code = 'ALL' DESC, c.code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Currency
	for rows.Next() {
		var c Currency
		if err := rows.Scan(&c.Code, &c.Name, &c.Symbol, &c.RateToAll, &c.InUse); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) Currency(code string) (Currency, error) {
	var c Currency
	err := s.db.QueryRow(`SELECT code, name, symbol, rate_to_all FROM currencies WHERE code = ?`, code).
		Scan(&c.Code, &c.Name, &c.Symbol, &c.RateToAll)
	if errors.Is(err, sql.ErrNoRows) {
		return c, fmt.Errorf("monedha %q: %w", code, ErrNotFound)
	}
	return c, err
}

// SaveCurrency inserts or updates a currency. The base currency's rate is
// always 1. Changing a rate affects only new expenses; existing ones keep
// the rate they were recorded with.
func (s *Store) SaveCurrency(c Currency) error {
	c.Code = strings.ToUpper(strings.TrimSpace(c.Code))
	c.Name = strings.TrimSpace(c.Name)
	if len(c.Code) != 3 {
		return errors.New("kodi i monedhës duhet të ketë 3 shkronja (p.sh. EUR)")
	}
	if c.Name == "" {
		c.Name = c.Code
	}
	if c.Code == money.BaseCurrency {
		c.RateToAll = 1
	}
	if c.RateToAll <= 0 {
		return errors.New("kursi duhet të jetë më i madh se 0")
	}
	_, err := s.db.Exec(`
		INSERT INTO currencies (code, name, symbol, rate_to_all) VALUES (?, ?, ?, ?)
		ON CONFLICT(code) DO UPDATE SET name = excluded.name, symbol = excluded.symbol, rate_to_all = excluded.rate_to_all`,
		c.Code, c.Name, strings.TrimSpace(c.Symbol), c.RateToAll)
	return err
}

func (s *Store) DeleteCurrency(code string) error {
	if code == money.BaseCurrency {
		return errors.New("monedha bazë ALL nuk mund të fshihet")
	}
	return s.deleteUnused(`SELECT COUNT(*) FROM expenses WHERE currency = ?`, `DELETE FROM currencies WHERE code = ?`, code)
}

func (s *Store) Categories(userID int64) ([]Category, error) {
	rows, err := s.db.Query(`
		SELECT c.id, c.name, COUNT(e.id), COALESCE(SUM(CAST(ROUND(e.amount_cents * e.rate_to_all) AS INTEGER)), 0)
		FROM categories c
		LEFT JOIN expenses e ON e.category_id = c.id
		WHERE c.user_id = ?
		GROUP BY c.id
		ORDER BY c.name COLLATE NOCASE`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Count, &c.TotalCents); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) CreateCategory(userID int64, name string) (int64, error) {
	return createCategory(s.db, userID, name)
}

type execer interface {
	Exec(query string, args ...any) (sql.Result, error)
}

func createCategory(db execer, userID int64, name string) (int64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, errors.New("emri i kategorisë është bosh")
	}
	res, err := db.Exec(`INSERT INTO categories (user_id, name) VALUES (?, ?)`, userID, name)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return 0, fmt.Errorf("kategoria %q ekziston", name)
		}
		return 0, err
	}
	return res.LastInsertId()
}

// ownsCategory reports whether the category exists and belongs to the user.
func (s *Store) ownsCategory(userID, categoryID int64) (bool, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM categories WHERE id = ? AND user_id = ?`, categoryID, userID).Scan(&n)
	return n > 0, err
}

func (s *Store) RenameCategory(userID, id int64, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("emri i kategorisë është bosh")
	}
	res, err := s.db.Exec(`UPDATE categories SET name = ? WHERE id = ? AND user_id = ?`, name, id, userID)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return fmt.Errorf("kategoria %q ekziston", name)
		}
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeleteCategory(userID, id int64) error {
	if ok, err := s.ownsCategory(userID, id); err != nil {
		return err
	} else if !ok {
		return ErrNotFound
	}
	return s.deleteUnused(`SELECT COUNT(*) FROM expenses WHERE category_id = ?`, `DELETE FROM categories WHERE id = ?`, id)
}

func (s *Store) deleteUnused(countQuery, deleteQuery string, key any) error {
	var n int
	if err := s.db.QueryRow(countQuery, key).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return fmt.Errorf("%w (%d)", ErrInUse, n)
	}
	_, err := s.db.Exec(deleteQuery, key)
	return err
}
