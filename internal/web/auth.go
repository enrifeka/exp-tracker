package web

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"exp-tracker/internal/store"
)

const sessionCookie = "sid"

type ctxKey struct{}

// currentUser returns the logged-in user; only valid behind requireUser.
func currentUser(r *http.Request) store.User {
	u, _ := r.Context().Value(ctxKey{}).(store.User)
	return u
}

// requireUser lets the request through only with a valid session cookie,
// otherwise it sends the browser to the login page.
func (s *Server) requireUser(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(sessionCookie)
		if err == nil {
			if u, err := s.store.UserBySession(c.Value); err == nil {
				next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, u)))
				return
			} else if !errors.Is(err, store.ErrNotFound) {
				s.serverError(w, err)
				return
			}
		}
		target := "/login"
		if r.Method == http.MethodGet && r.URL.Path != "/" {
			target += "?next=" + url.QueryEscape(r.URL.RequestURI())
		}
		http.Redirect(w, r, target, http.StatusSeeOther)
	}
}

// sameOrigin rejects cross-site form posts. SameSite=Lax cookies already stop
// most of them; this also covers older browsers that send an Origin header.
func sameOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if origin := r.Header.Get("Origin"); origin != "" {
				if u, err := url.Parse(origin); err != nil || u.Host != r.Host {
					log.Printf("refuzuar %s %s: Origin %q, Host %q", r.Method, r.URL.Path, origin, r.Host)
					http.Error(w, "Kërkesë nga një faqe tjetër u refuzua", http.StatusForbidden)
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) startSession(w http.ResponseWriter, r *http.Request, userID int64) error {
	token, expires, err := s.store.CreateSession(userID)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
	return nil
}

func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", Expires: time.Unix(0, 0), MaxAge: -1, HttpOnly: true})
}

// safeNext only allows redirects to local paths, never to another site.
func safeNext(next string) string {
	if !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.HasPrefix(next, "/\\") {
		return "/"
	}
	return next
}

func (s *Server) loginPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "login", map[string]any{
		"Title":  "Hyr",
		"Next":   r.URL.Query().Get("next"),
		"Signup": s.opts.AllowSignup,
	})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	email, next := r.FormValue("email"), safeNext(r.FormValue("next"))
	u, err := s.store.Authenticate(email, r.FormValue("password"))
	if err != nil {
		if !errors.Is(err, store.ErrBadCredentials) {
			s.serverError(w, err)
			return
		}
		s.render(w, r, "login", map[string]any{
			"Title": "Hyr", "Error": err.Error(), "Email": email, "Next": next, "Signup": s.opts.AllowSignup,
		})
		return
	}
	if err := s.startSession(w, r, u.ID); err != nil {
		s.serverError(w, err)
		return
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		s.store.DeleteSession(c.Value)
	}
	clearSessionCookie(w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (s *Server) registerPage(w http.ResponseWriter, r *http.Request) {
	if !s.opts.AllowSignup {
		http.NotFound(w, r)
		return
	}
	s.render(w, r, "register", map[string]any{"Title": "Krijo llogari", "MinLen": store.MinPasswordLen})
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	if !s.opts.AllowSignup {
		http.NotFound(w, r)
		return
	}
	email, pw := r.FormValue("email"), r.FormValue("password")
	fail := func(msg string) {
		s.render(w, r, "register", map[string]any{
			"Title": "Krijo llogari", "Error": msg, "Email": email, "MinLen": store.MinPasswordLen,
		})
	}
	if pw != r.FormValue("confirm") {
		fail("Fjalëkalimet nuk përputhen")
		return
	}
	u, err := s.store.CreateUser(email, pw)
	if err != nil {
		fail(err.Error())
		return
	}
	if err := s.startSession(w, r, u.ID); err != nil {
		s.serverError(w, err)
		return
	}
	redirectMsg(w, r, "/categories", "Llogaria u krijua. Fillo duke shtuar kategoritë e tua.")
}

func (s *Server) accountPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "account", map[string]any{"Title": "Llogaria", "MinLen": store.MinPasswordLen})
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	fail := func(msg string) {
		s.render(w, r, "account", map[string]any{"Title": "Llogaria", "Error": msg, "MinLen": store.MinPasswordLen})
	}
	if _, err := s.store.Authenticate(u.Email, r.FormValue("current")); err != nil {
		fail("Fjalëkalimi aktual është i gabuar")
		return
	}
	pw := r.FormValue("password")
	if pw != r.FormValue("confirm") {
		fail("Fjalëkalimet e reja nuk përputhen")
		return
	}
	// SetPassword ends every session, including this one, so start a fresh one.
	if err := s.store.SetPassword(u.ID, pw); err != nil {
		fail(err.Error())
		return
	}
	if err := s.startSession(w, r, u.ID); err != nil {
		s.serverError(w, err)
		return
	}
	redirectMsg(w, r, "/account", "Fjalëkalimi u ndryshua. Pajisjet e tjera u nxorën nga llogaria.")
}

// resetPage shows the "choose a new password" form for a link made with
// `exp-tracker user reset-link`.
func (s *Server) resetPage(w http.ResponseWriter, r *http.Request) {
	// The token is in the URL; don't leak it to other sites via Referer.
	// Not "no-referrer": that makes browsers send "Origin: null" on the form
	// post, which sameOrigin rightly rejects.
	w.Header().Set("Referrer-Policy", "same-origin")
	token := r.URL.Query().Get("token")
	data := map[string]any{"Title": "Vendos fjalëkalimin", "Token": token, "MinLen": store.MinPasswordLen}
	u, err := s.store.PasswordResetUser(token)
	if errors.Is(err, store.ErrBadResetToken) {
		data["Error"] = err.Error()
		data["Invalid"] = true
	} else if err != nil {
		s.serverError(w, err)
		return
	}
	data["Email"] = u.Email
	s.render(w, r, "reset", data)
}

func (s *Server) resetPassword(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Referrer-Policy", "same-origin")
	token, pw := r.FormValue("token"), r.FormValue("password")
	data := map[string]any{"Title": "Vendos fjalëkalimin", "Token": token, "MinLen": store.MinPasswordLen}
	if u, err := s.store.PasswordResetUser(token); err == nil {
		data["Email"] = u.Email
	}
	if pw != r.FormValue("confirm") {
		data["Error"] = "Fjalëkalimet nuk përputhen"
		s.render(w, r, "reset", data)
		return
	}
	u, err := s.store.ResetPassword(token, pw)
	if err != nil {
		data["Error"] = err.Error()
		data["Invalid"] = errors.Is(err, store.ErrBadResetToken)
		s.render(w, r, "reset", data)
		return
	}
	if err := s.startSession(w, r, u.ID); err != nil {
		s.serverError(w, err)
		return
	}
	redirectMsg(w, r, "/", "Fjalëkalimi u vendos. Mirë se erdhe!")
}
