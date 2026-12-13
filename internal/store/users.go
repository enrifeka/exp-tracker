package store

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrBadResetToken  = errors.New("linku për fjalëkalimin është i pavlefshëm ose ka skaduar")
	ErrBadCredentials = errors.New("email ose fjalëkalim i gabuar")
	ErrEmailTaken     = errors.New("ky email ka tashmë llogari")
)

const (
	MinPasswordLen = 8
	maxPasswordLen = 72 // bcrypt ignores anything longer
	SessionTTL     = 30 * 24 * time.Hour
	ResetTTL       = time.Hour
)

type User struct {
	ID          int64
	Email       string
	HasPassword bool
	CreatedAt   string
}

// NormalizeEmail validates an address and returns it trimmed and lower-cased.
func NormalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || !strings.Contains(email, "@") {
		return "", fmt.Errorf("email %q nuk është i vlefshëm", email)
	}
	return email, nil
}

func ValidatePassword(pw string) error {
	if len(pw) < MinPasswordLen {
		return fmt.Errorf("fjalëkalimi duhet të ketë të paktën %d karaktere", MinPasswordLen)
	}
	if len(pw) > maxPasswordLen {
		return fmt.Errorf("fjalëkalimi duhet të ketë më së shumti %d bajte", maxPasswordLen)
	}
	return nil
}

func hashPassword(pw string) (string, error) {
	if err := ValidatePassword(pw); err != nil {
		return "", err
	}
	h, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	return string(h), err
}

// CreateUser registers a new account. An empty password creates an account
// that can't log in until SetPassword is called (used by the CLI).
func (s *Store) CreateUser(email, password string) (User, error) {
	email, err := NormalizeEmail(email)
	if err != nil {
		return User{}, err
	}
	hash := ""
	if password != "" {
		if hash, err = hashPassword(password); err != nil {
			return User{}, err
		}
	}
	res, err := s.db.Exec(`INSERT INTO users (email, password_hash) VALUES (?, ?)`, email, hash)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return User{}, ErrEmailTaken
		}
		return User{}, err
	}
	id, _ := res.LastInsertId()
	return s.User(id)
}

const userCols = `id, email, password_hash != '', created_at`

func scanUser(sc interface{ Scan(...any) error }) (User, error) {
	var u User
	err := sc.Scan(&u.ID, &u.Email, &u.HasPassword, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return u, ErrNotFound
	}
	return u, err
}

func (s *Store) User(id int64) (User, error) {
	return scanUser(s.db.QueryRow(`SELECT `+userCols+` FROM users WHERE id = ?`, id))
}

func (s *Store) UserByEmail(email string) (User, error) {
	return scanUser(s.db.QueryRow(`SELECT `+userCols+` FROM users WHERE email = ?`, strings.TrimSpace(email)))
}

func (s *Store) Users() ([]User, error) {
	rows, err := s.db.Query(`SELECT ` + userCols + ` FROM users ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// dummyHash is compared against when the email doesn't exist, so a login
// attempt takes the same time whether or not the account exists.
var dummyHash = sync.OnceValue(func() []byte {
	h, _ := bcrypt.GenerateFromPassword([]byte("dummy-password"), bcrypt.DefaultCost)
	return h
})

// Authenticate checks an email/password pair.
func (s *Store) Authenticate(email, password string) (User, error) {
	var u User
	var hash string
	err := s.db.QueryRow(`SELECT id, email, password_hash, created_at FROM users WHERE email = ?`, strings.TrimSpace(email)).
		Scan(&u.ID, &u.Email, &hash, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) || hash == "" {
		bcrypt.CompareHashAndPassword(dummyHash(), []byte(password))
		return User{}, ErrBadCredentials
	}
	if err != nil {
		return User{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return User{}, ErrBadCredentials
	}
	u.HasPassword = true
	return u, nil
}

// SetPassword replaces the password and signs the user out everywhere.
func (s *Store) SetPassword(userID int64, password string) error {
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	res, err := s.db.Exec(`UPDATE users SET password_hash = ? WHERE id = ?`, hash, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	_, err = s.db.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
	return err
}

func (s *Store) ChangeEmail(userID int64, email string) error {
	email, err := NormalizeEmail(email)
	if err != nil {
		return err
	}
	if _, err := s.db.Exec(`UPDATE users SET email = ? WHERE id = ?`, email, userID); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return ErrEmailTaken
		}
		return err
	}
	return nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func nowUTC() string { return time.Now().UTC().Format(time.RFC3339) }

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// CreatePasswordReset returns a single-use token that lets the user choose a
// new password within ResetTTL. Older tokens for the same user stop working.
func (s *Store) CreatePasswordReset(userID int64) (string, error) {
	token, err := newToken()
	if err != nil {
		return "", err
	}
	if _, err := s.db.Exec(`DELETE FROM password_resets WHERE user_id = ? OR expires_at <= ?`, userID, nowUTC()); err != nil {
		return "", err
	}
	_, err = s.db.Exec(`INSERT INTO password_resets (token_hash, user_id, expires_at) VALUES (?, ?, ?)`,
		hashToken(token), userID, time.Now().Add(ResetTTL).UTC().Format(time.RFC3339))
	return token, err
}

// PasswordResetUser returns the user a still-valid reset token belongs to.
func (s *Store) PasswordResetUser(token string) (User, error) {
	u, err := scanUser(s.db.QueryRow(`SELECT u.id, u.email, u.password_hash != '', u.created_at
		FROM password_resets r JOIN users u ON u.id = r.user_id
		WHERE r.token_hash = ? AND r.expires_at > ?`, hashToken(token), nowUTC()))
	if errors.Is(err, ErrNotFound) {
		return u, ErrBadResetToken
	}
	return u, err
}

// ResetPassword sets a new password using a reset token and burns the token.
func (s *Store) ResetPassword(token, password string) (User, error) {
	if err := ValidatePassword(password); err != nil {
		return User{}, err
	}
	u, err := s.PasswordResetUser(token)
	if err != nil {
		return u, err
	}
	if err := s.SetPassword(u.ID, password); err != nil {
		return u, err
	}
	_, err = s.db.Exec(`DELETE FROM password_resets WHERE user_id = ?`, u.ID)
	u.HasPassword = true
	return u, err
}

// CreateSession starts a login session and returns the token for the cookie.
// Only its hash is stored, so a leaked database doesn't leak live sessions.
func (s *Store) CreateSession(userID int64) (token string, expires time.Time, err error) {
	if token, err = newToken(); err != nil {
		return "", time.Time{}, err
	}
	expires = time.Now().Add(SessionTTL).UTC()
	if _, err := s.db.Exec(`DELETE FROM sessions WHERE expires_at <= ?`, nowUTC()); err != nil {
		return "", time.Time{}, err
	}
	_, err = s.db.Exec(`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES (?, ?, ?)`,
		hashToken(token), userID, expires.Format(time.RFC3339))
	return token, expires, err
}

// UserBySession returns the user owning a valid, unexpired session token.
func (s *Store) UserBySession(token string) (User, error) {
	if token == "" {
		return User{}, ErrNotFound
	}
	return scanUser(s.db.QueryRow(`SELECT u.id, u.email, u.password_hash != '', u.created_at
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ? AND s.expires_at > ?`, hashToken(token), nowUTC()))
}

func (s *Store) DeleteSession(token string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE token_hash = ?`, hashToken(token))
	return err
}
