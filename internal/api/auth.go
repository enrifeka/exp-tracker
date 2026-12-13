package api

import (
	"errors"
	"net/http"
	"time"

	"exp-tracker/internal/store"
)

type userDTO struct {
	ID        int64  `json:"id"`
	Email     string `json:"email"`
	CreatedAt string `json:"createdAt"`
}

func toUser(u store.User) userDTO { return userDTO{ID: u.ID, Email: u.Email, CreatedAt: u.CreatedAt} }

// authResponse answers login, register and reset. Session is only set for
// clients that asked for a token (issueToken); browsers get a cookie.
type authResponse struct {
	User    userDTO  `json:"user"`
	Session *session `json:"session,omitempty"`
}

type presetDTO struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	From  string `json:"from"`
	To    string `json:"to"`
}

// presets are the quick date ranges, computed here so every client (web,
// mobile) shows the same ranges.
func presets(now time.Time) []presetDTO {
	d := func(t time.Time) string { return t.Format("2006-01-02") }
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
	yearStart := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, time.Local)
	return []presetDTO{
		{"last30", "30 ditët e fundit", d(now.AddDate(0, 0, -29)), d(now)},
		{"thisMonth", "Ky muaj", d(monthStart), d(now)},
		{"lastMonth", "Muaji i kaluar", d(monthStart.AddDate(0, -1, 0)), d(monthStart.AddDate(0, 0, -1))},
		{"last3Months", "3 muajt e fundit", d(monthStart.AddDate(0, -2, 0)), d(now)},
		{"thisYear", "Ky vit", d(yearStart), d(now)},
		{"lastYear", "Viti i kaluar", d(yearStart.AddDate(-1, 0, 0)), d(yearStart.AddDate(0, 0, -1))},
		{"all", "Gjithçka", "", ""},
	}
}

// config tells clients what the server allows before anyone logs in.
func (s *Server) config(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"apiVersion":     1,
		"signup":         s.opts.AllowSignup,
		"minPasswordLen": store.MinPasswordLen,
		"baseCurrency":   "ALL",
		"presets":        presets(time.Now()),
	})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, toUser(currentUser(r)))
}

func (s *Server) finishAuth(w http.ResponseWriter, r *http.Request, status int, u store.User, wantToken bool) {
	sess, err := s.startSession(w, r, u.ID, wantToken)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, status, authResponse{User: toUser(u), Session: sess})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email      string `json:"email"`
		Password   string `json:"password"`
		IssueToken bool   `json:"issueToken"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	u, err := s.store.Authenticate(in.Email, in.Password)
	if errors.Is(err, store.ErrBadCredentials) {
		writeError(w, http.StatusUnauthorized, err.Error())
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	s.finishAuth(w, r, http.StatusOK, u, in.IssueToken)
}

// logout ends the session used for this request, cookie or bearer token.
func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DeleteSession(sessionToken(r)); err != nil {
		serverError(w, err)
		return
	}
	clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

type newPassword struct {
	Password   string `json:"password"`
	Confirm    string `json:"confirm"`
	IssueToken bool   `json:"issueToken"`
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	if !s.opts.AllowSignup {
		writeError(w, http.StatusNotFound, "Regjistrimi është i mbyllur")
		return
	}
	var in struct {
		Email string `json:"email"`
		newPassword
	}
	if !readJSON(w, r, &in) {
		return
	}
	if in.Password != in.Confirm {
		writeError(w, http.StatusUnprocessableEntity, "Fjalëkalimet nuk përputhen")
		return
	}
	u, err := s.store.CreateUser(in.Email, in.Password)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	s.finishAuth(w, r, http.StatusCreated, u, in.IssueToken)
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Current string `json:"current"`
		newPassword
	}
	if !readJSON(w, r, &in) {
		return
	}
	u := currentUser(r)
	if _, err := s.store.Authenticate(u.Email, in.Current); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "Fjalëkalimi aktual është i gabuar")
		return
	}
	if in.Password != in.Confirm {
		writeError(w, http.StatusUnprocessableEntity, "Fjalëkalimet e reja nuk përputhen")
		return
	}
	// SetPassword ends every session, including this one, so start a fresh one.
	if err := s.store.SetPassword(u.ID, in.Password); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	s.finishAuth(w, r, http.StatusOK, u, in.IssueToken)
}

// resetInfo checks a reset link (made with `exp-tracker user reset-link`)
// and returns the account's email.
func (s *Server) resetInfo(w http.ResponseWriter, r *http.Request) {
	u, err := s.store.PasswordResetUser(r.URL.Query().Get("token"))
	if errors.Is(err, store.ErrBadResetToken) {
		writeError(w, http.StatusGone, err.Error())
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"email": u.Email})
}

func (s *Server) resetPassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token string `json:"token"`
		newPassword
	}
	if !readJSON(w, r, &in) {
		return
	}
	if in.Password != in.Confirm {
		writeError(w, http.StatusUnprocessableEntity, "Fjalëkalimet nuk përputhen")
		return
	}
	u, err := s.store.ResetPassword(in.Token, in.Password)
	if errors.Is(err, store.ErrBadResetToken) {
		writeError(w, http.StatusGone, err.Error())
		return
	} else if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	s.finishAuth(w, r, http.StatusOK, u, in.IssueToken)
}
