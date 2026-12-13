// Package store owns the SQLite database: schema migrations and all queries.
package store

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"

	_ "modernc.org/sqlite"
)

// Store wraps the database handle.
type Store struct {
	db *sql.DB
}

// Open opens (creating if needed) the SQLite database at path and applies
// any pending migrations.
func Open(path string) (*Store, error) {
	q := url.Values{}
	q.Add("_pragma", "foreign_keys(1)")
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "busy_timeout(5000)")
	db, err := sql.Open("sqlite", "file:"+path+"?"+q.Encode())
	if err != nil {
		return nil, err
	}
	// SQLite allows a single writer; one connection avoids "database is locked".
	db.SetMaxOpenConns(1)
	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrimi dështoi: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

// migrations are applied in order; PRAGMA user_version records how many ran.
// Never edit an existing entry — append a new one instead.
var migrations = []string{
	`
	CREATE TABLE currencies (
		code        TEXT PRIMARY KEY,
		name        TEXT NOT NULL,
		symbol      TEXT NOT NULL DEFAULT '',
		rate_to_all REAL NOT NULL DEFAULT 1 CHECK (rate_to_all > 0)
	);

	CREATE TABLE categories (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		name       TEXT NOT NULL UNIQUE COLLATE NOCASE,
		created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE expenses (
		id           INTEGER PRIMARY KEY AUTOINCREMENT,
		date         TEXT    NOT NULL,                -- YYYY-MM-DD
		amount_cents INTEGER NOT NULL,                -- amount in the expense's currency, minor units
		currency     TEXT    NOT NULL DEFAULT 'ALL' REFERENCES currencies(code) ON UPDATE CASCADE,
		rate_to_all  REAL    NOT NULL DEFAULT 1,      -- rate snapshot at the time of the expense
		category_id  INTEGER NOT NULL REFERENCES categories(id),
		description  TEXT    NOT NULL DEFAULT '',
		created_at   TEXT    NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX idx_expenses_date     ON expenses(date);
	CREATE INDEX idx_expenses_category ON expenses(category_id);

	-- Approximate rates; edit them from the Monedhat page.
	INSERT INTO currencies (code, name, symbol, rate_to_all) VALUES
		('ALL', 'Lek shqiptar',      'L', 1),
		('EUR', 'Euro',              '€', 98),
		('USD', 'Dollar amerikan',   '$', 85),
		('GBP', 'Paund britanik',    '£', 113);
	`,
	`
	CREATE TABLE users (
		id            INTEGER PRIMARY KEY AUTOINCREMENT,
		email         TEXT NOT NULL UNIQUE COLLATE NOCASE,
		password_hash TEXT NOT NULL DEFAULT '',  -- bcrypt; empty means no login until a password is set
		created_at    TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE sessions (
		token_hash TEXT PRIMARY KEY,             -- sha256 of the cookie value
		user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		expires_at TEXT NOT NULL,                -- RFC 3339, UTC
		created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX idx_sessions_user ON sessions(user_id);

	-- Data recorded before accounts existed goes to a placeholder owner.
	-- Claim it with: exp-tracker user email pronari@localhost <email>
	INSERT INTO users (id, email) SELECT 1, 'pronari@localhost' WHERE EXISTS (SELECT 1 FROM categories);

	CREATE TABLE categories_new (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		name       TEXT NOT NULL COLLATE NOCASE,
		created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UNIQUE (user_id, name)
	);
	INSERT INTO categories_new (id, user_id, name, created_at) SELECT id, 1, name, created_at FROM categories;
	DROP TABLE categories;
	ALTER TABLE categories_new RENAME TO categories;

	CREATE TABLE expenses_new (
		id           INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		date         TEXT    NOT NULL,
		amount_cents INTEGER NOT NULL,
		currency     TEXT    NOT NULL DEFAULT 'ALL' REFERENCES currencies(code) ON UPDATE CASCADE,
		rate_to_all  REAL    NOT NULL DEFAULT 1,
		category_id  INTEGER NOT NULL REFERENCES categories(id),
		description  TEXT    NOT NULL DEFAULT '',
		created_at   TEXT    NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	INSERT INTO expenses_new (id, user_id, date, amount_cents, currency, rate_to_all, category_id, description, created_at)
		SELECT id, 1, date, amount_cents, currency, rate_to_all, category_id, description, created_at FROM expenses;
	DROP TABLE expenses;
	ALTER TABLE expenses_new RENAME TO expenses;
	CREATE INDEX idx_expenses_user_date ON expenses(user_id, date);
	CREATE INDEX idx_expenses_category  ON expenses(category_id);
	`,
	`
	CREATE TABLE password_resets (
		token_hash TEXT PRIMARY KEY,             -- sha256 of the token in the link
		user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		expires_at TEXT NOT NULL                 -- RFC 3339, UTC
	);
	`,
}

// migrate runs pending migrations on a single pinned connection with foreign
// keys switched off, so migrations can rebuild tables (SQLite's way to change
// constraints). Each one is checked with foreign_key_check before commit.
func migrate(db *sql.DB) error {
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	var version int
	if err := conn.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&version); err != nil {
		return err
	}
	if version >= len(migrations) {
		return nil
	}
	if _, err := conn.ExecContext(ctx, `PRAGMA foreign_keys = OFF`); err != nil {
		return err
	}
	defer conn.ExecContext(ctx, `PRAGMA foreign_keys = ON`)

	for i := version; i < len(migrations); i++ {
		tx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(migrations[i]); err != nil {
			tx.Rollback()
			return fmt.Errorf("migrimi %d: %w", i+1, err)
		}
		var violations int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM pragma_foreign_key_check`).Scan(&violations); err != nil || violations > 0 {
			tx.Rollback()
			return fmt.Errorf("migrimi %d: %d shkelje të çelësave të huaj (%v)", i+1, violations, err)
		}
		if _, err := tx.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, i+1)); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}
