package store

import (
	"errors"
	"path/filepath"
	"testing"
)

func mustUser(t *testing.T, s *Store, email string) int64 {
	t.Helper()
	u, err := s.CreateUser(email, "fjalekalim-i-gjate")
	if err != nil {
		t.Fatal(err)
	}
	return u.ID
}

func openTest(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestExpensesFlow(t *testing.T) {
	s := openTest(t)
	uid := mustUser(t, s, "a@example.com")
	food, err := s.CreateCategory(uid, "Kafe")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateCategory(uid, "kafe"); err == nil {
		t.Error("expected duplicate category (case-insensitive) to fail")
	}
	if err := s.SaveCurrency(Currency{Code: "EUR", Name: "Euro", RateToAll: 100}); err != nil {
		t.Fatal(err)
	}

	mustCreate := func(e Expense) {
		t.Helper()
		if _, err := s.CreateExpense(e); err != nil {
			t.Fatal(err)
		}
	}
	mustCreate(Expense{UserID: uid, Date: "2024-01-05", AmountCents: 20000, CategoryID: food, Description: "Kafe me shokët"})
	mustCreate(Expense{UserID: uid, Date: "2024-03-10", AmountCents: 1050, Currency: "EUR", CategoryID: food, Description: "Espresso Romë"})

	// A later rate change must not alter existing expenses.
	if err := s.SaveCurrency(Currency{Code: "EUR", Name: "Euro", RateToAll: 50}); err != nil {
		t.Fatal(err)
	}
	sum, err := s.Summary(Filter{UserID: uid})
	if err != nil {
		t.Fatal(err)
	}
	if sum.Count != 2 || sum.TotalCents != 20000+105000 {
		t.Errorf("summary = %+v", sum)
	}

	got, err := s.Expenses(Filter{UserID: uid, Query: "espresso"}, 10, 0)
	if err != nil || len(got) != 1 || got[0].Currency != "EUR" {
		t.Fatalf("search: %v %+v", err, got)
	}
	if got, _ := s.Expenses(Filter{UserID: uid, Query: "kafe shok"}, 10, 0); len(got) != 1 {
		t.Errorf("multi-word search returned %d rows", len(got))
	}
	if got, _ := s.Expenses(Filter{UserID: uid, From: "2024-02-01"}, 10, 0); len(got) != 1 {
		t.Errorf("date filter returned %d rows", len(got))
	}

	periods, err := s.TotalsByPeriod(Filter{UserID: uid}, Month)
	if err != nil {
		t.Fatal(err)
	}
	if len(periods) != 3 || periods[1].Label != "2024-02" || periods[1].Cents != 0 {
		t.Errorf("periods should be gap-filled: %+v", periods)
	}

	if err := s.DeleteCategory(uid, food); !errors.Is(err, ErrInUse) {
		t.Errorf("deleting used category: %v", err)
	}
	if err := s.DeleteCurrency("ALL"); err == nil {
		t.Error("deleting ALL should fail")
	}
}

func TestImportIsAllOrNothing(t *testing.T) {
	s := openTest(t)
	uid := mustUser(t, s, "a@example.com")
	rows := []ImportRow{
		{Line: 2, Date: "2023-01-01", AmountCents: 100, Category: "Kategori e Re"},
		{Line: 3, Date: "2023-01-02", AmountCents: 100, Currency: "XYZ"},
	}
	if _, err := s.Import(uid, rows); err == nil {
		t.Fatal("expected error for unknown currency")
	}
	if sum, _ := s.Summary(Filter{UserID: uid}); sum.Count != 0 {
		t.Errorf("failed import left %d rows", sum.Count)
	}

	res, err := s.Import(uid, rows[:1])
	if err != nil {
		t.Fatal(err)
	}
	if res.Inserted != 1 || len(res.NewCategories) != 1 {
		t.Errorf("result = %+v", res)
	}
}

func TestUsersAreIsolated(t *testing.T) {
	s := openTest(t)
	alice := mustUser(t, s, "alice@example.com")
	bob := mustUser(t, s, "bob@example.com")

	aliceCat, _ := s.CreateCategory(alice, "Ushqim")
	if _, err := s.CreateCategory(bob, "Ushqim"); err != nil {
		t.Errorf("same category name for another user should be allowed: %v", err)
	}
	id, err := s.CreateExpense(Expense{UserID: alice, Date: "2024-01-01", AmountCents: 500, CategoryID: aliceCat})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := s.CreateExpense(Expense{UserID: bob, Date: "2024-01-01", AmountCents: 500, CategoryID: aliceCat}); err == nil {
		t.Error("bob used alice's category")
	}
	if _, err := s.Expense(bob, id); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob read alice's expense: %v", err)
	}
	if err := s.UpdateExpense(Expense{ID: id, UserID: bob, Date: "2024-01-01", AmountCents: 1, CategoryID: aliceCat}); err == nil {
		t.Error("bob updated alice's expense")
	}
	if err := s.DeleteExpense(bob, id); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob deleted alice's expense: %v", err)
	}
	if err := s.RenameCategory(bob, aliceCat, "X"); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob renamed alice's category: %v", err)
	}
	if err := s.DeleteCategory(bob, aliceCat); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob deleted alice's category: %v", err)
	}
	if sum, _ := s.Summary(Filter{UserID: bob}); sum.Count != 0 {
		t.Errorf("bob sees %d of alice's expenses", sum.Count)
	}
	if cats, _ := s.Categories(bob); len(cats) != 1 {
		t.Errorf("bob sees %d categories, want 1", len(cats))
	}
}

func TestAuthAndSessions(t *testing.T) {
	s := openTest(t)
	if _, err := s.CreateUser("x@example.com", "short"); err == nil {
		t.Error("short password accepted")
	}
	if _, err := s.CreateUser("not-an-email", "fjalekalim-i-gjate"); err == nil {
		t.Error("invalid email accepted")
	}
	u, err := s.CreateUser("  Ana@Example.com ", "fjalekalim-i-gjate")
	if err != nil {
		t.Fatal(err)
	}
	if u.Email != "ana@example.com" {
		t.Errorf("email not normalized: %q", u.Email)
	}
	if _, err := s.CreateUser("ANA@example.com", "fjalekalim-i-gjate"); !errors.Is(err, ErrEmailTaken) {
		t.Errorf("duplicate email: %v", err)
	}

	if _, err := s.Authenticate("ana@example.com", "gabim-gabim"); !errors.Is(err, ErrBadCredentials) {
		t.Errorf("wrong password: %v", err)
	}
	if _, err := s.Authenticate("nobody@example.com", "fjalekalim-i-gjate"); !errors.Is(err, ErrBadCredentials) {
		t.Errorf("unknown user: %v", err)
	}
	if got, err := s.Authenticate("ANA@example.com", "fjalekalim-i-gjate"); err != nil || got.ID != u.ID {
		t.Fatalf("login failed: %v", err)
	}

	token, _, err := s.CreateSession(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := s.UserBySession(token); err != nil || got.ID != u.ID {
		t.Fatalf("session lookup: %v", err)
	}
	if _, err := s.UserBySession(token + "x"); !errors.Is(err, ErrNotFound) {
		t.Errorf("forged token accepted: %v", err)
	}

	// Changing the password ends all sessions.
	if err := s.SetPassword(u.ID, "fjalekalim-i-ri-123"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UserBySession(token); !errors.Is(err, ErrNotFound) {
		t.Error("session survived password change")
	}
	if _, err := s.Authenticate("ana@example.com", "fjalekalim-i-ri-123"); err != nil {
		t.Errorf("new password rejected: %v", err)
	}

	// An account without a password can't log in.
	if _, err := s.CreateUser("nopw@example.com", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate("nopw@example.com", ""); !errors.Is(err, ErrBadCredentials) {
		t.Errorf("passwordless login: %v", err)
	}
}

func TestMigrationAssignsExistingDataToOwner(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	// Simulate a database created before accounts existed.
	old := migrations
	migrations = migrations[:1]
	s, err := Open(path)
	migrations = old
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`INSERT INTO categories (name) VALUES ('Kafe')`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`INSERT INTO expenses (date, amount_cents, category_id) VALUES ('2024-01-01', 100, 1)`); err != nil {
		t.Fatal(err)
	}
	s.Close()

	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	owner, err := s.UserByEmail("pronari@localhost")
	if err != nil {
		t.Fatal(err)
	}
	if sum, _ := s.Summary(Filter{UserID: owner.ID}); sum.Count != 1 {
		t.Errorf("owner has %d expenses, want 1", sum.Count)
	}
	if cats, _ := s.Categories(owner.ID); len(cats) != 1 {
		t.Errorf("owner has %d categories, want 1", len(cats))
	}
	var fk int
	s.db.QueryRow(`PRAGMA foreign_keys`).Scan(&fk)
	if fk != 1 {
		t.Error("foreign keys not re-enabled after migration")
	}
}

func TestPasswordReset(t *testing.T) {
	s := openTest(t)
	u, err := s.CreateUser("owner@example.com", "") // no password yet, like a migrated owner
	if err != nil {
		t.Fatal(err)
	}
	first, _ := s.CreatePasswordReset(u.ID)
	token, err := s.CreatePasswordReset(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.PasswordResetUser(first); !errors.Is(err, ErrBadResetToken) {
		t.Errorf("older token still valid: %v", err)
	}
	if _, err := s.ResetPassword(token, "short"); err == nil {
		t.Error("short password accepted")
	}
	if _, err := s.ResetPassword(token, "fjalekalim-i-ri"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ResetPassword(token, "fjalekalim-tjeter"); !errors.Is(err, ErrBadResetToken) {
		t.Errorf("token reused: %v", err)
	}
	if _, err := s.Authenticate("owner@example.com", "fjalekalim-i-ri"); err != nil {
		t.Errorf("login after reset: %v", err)
	}

	expired, _ := s.CreatePasswordReset(u.ID)
	s.db.Exec(`UPDATE password_resets SET expires_at = '2000-01-01T00:00:00Z'`)
	if _, err := s.PasswordResetUser(expired); !errors.Is(err, ErrBadResetToken) {
		t.Errorf("expired token accepted: %v", err)
	}
}
