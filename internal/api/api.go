// Package api serves the JSON API used by the React single-page app, and the
// app itself. It shares the store, the session cookie and every validation
// rule with the classic HTML interface in package web.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"exp-tracker/internal/store"
)

const sessionCookie = "sid" // same cookie as package web, so sessions carry over

type Options struct {
	// AllowSignup enables POST /api/v1/register.
	AllowSignup bool
	// App holds the built single-page app (index.html and assets). When nil,
	// only /api is served (useful with the Vite dev server).
	App fs.FS
}

type Server struct {
	store   *store.Store
	opts    Options
	mux     *http.ServeMux
	handler http.Handler
}

func New(st *store.Store, opts Options) *Server {
	s := &Server{store: st, opts: opts, mux: http.NewServeMux()}
	s.routes()
	if opts.App != nil {
		// "/" rather than "GET /": the latter conflicts with the "/api/" catch-all.
		s.mux.Handle("/", s.spa(opts.App))
	}
	s.handler = logRequests(sameOrigin(s.mux))
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.handler.ServeHTTP(w, r) }

func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/v1/config", s.config)
	s.mux.HandleFunc("POST /api/v1/login", s.login)
	s.mux.HandleFunc("POST /api/v1/register", s.register)
	s.mux.HandleFunc("GET /api/v1/reset", s.resetInfo)
	s.mux.HandleFunc("POST /api/v1/reset", s.resetPassword)

	private := func(pattern string, h http.HandlerFunc) { s.mux.HandleFunc(pattern, s.requireUser(h)) }

	private("GET /api/v1/me", s.me)
	private("POST /api/v1/logout", s.logout)
	private("POST /api/v1/account/password", s.changePassword)

	private("GET /api/v1/dashboard", s.dashboard)

	private("GET /api/v1/expenses", s.listExpenses)
	private("POST /api/v1/expenses", s.createExpense)
	private("GET /api/v1/expenses/{id}", s.getExpense)
	private("PUT /api/v1/expenses/{id}", s.updateExpense)
	private("DELETE /api/v1/expenses/{id}", s.deleteExpense)

	private("GET /api/v1/categories", s.listCategories)
	private("POST /api/v1/categories", s.createCategory)
	private("PUT /api/v1/categories/{id}", s.renameCategory)
	private("DELETE /api/v1/categories/{id}", s.deleteCategory)

	private("GET /api/v1/currencies", s.listCurrencies)
	private("PUT /api/v1/currencies", s.saveCurrency)
	private("DELETE /api/v1/currencies/{code}", s.deleteCurrency)

	private("POST /api/v1/import", s.importUpload)

	s.mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "nuk u gjet")
	})
}

// ---- helpers ----

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("json: %v", err)
	}
}

type errorBody struct {
	Error string `json:"error"`
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorBody{Error: msg})
}

func serverError(w http.ResponseWriter, err error) {
	log.Printf("gabim: %v", err)
	writeError(w, http.StatusInternalServerError, "Gabim i brendshëm: "+err.Error())
}

// readJSON decodes a small JSON body into v.
func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		writeError(w, http.StatusUnsupportedMediaType, "pritej JSON")
		return false
	}
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	if err := dec.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "JSON i pavlefshëm: "+err.Error())
		return false
	}
	return true
}

// ---- auth ----

type ctxKey struct{}

func currentUser(r *http.Request) store.User {
	u, _ := r.Context().Value(ctxKey{}).(store.User)
	return u
}

// sessionToken returns the session token from "Authorization: Bearer …"
// (mobile and other native clients) or from the session cookie (browser).
func sessionToken(r *http.Request) string {
	if h := r.Header.Get("Authorization"); h != "" {
		if t, ok := strings.CutPrefix(h, "Bearer "); ok {
			return strings.TrimSpace(t)
		}
		return ""
	}
	if c, err := r.Cookie(sessionCookie); err == nil {
		return c.Value
	}
	return ""
}

func (s *Server) requireUser(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if token := sessionToken(r); token != "" {
			u, err := s.store.UserBySession(token)
			if err == nil {
				next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, u)))
				return
			}
			if !errors.Is(err, store.ErrNotFound) {
				serverError(w, err)
				return
			}
		}
		writeError(w, http.StatusUnauthorized, "Duhet të hysh në llogari")
	}
}

// sameOrigin rejects cross-site writes that carry an Origin header from
// another host. SameSite=Lax cookies and the JSON content type already stop
// most of them.
func sameOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if origin := r.Header.Get("Origin"); origin != "" {
				if u, err := url.Parse(origin); err != nil || u.Host != r.Host {
					log.Printf("refuzuar %s %s: Origin %q, Host %q", r.Method, r.URL.Path, origin, r.Host)
					writeError(w, http.StatusForbidden, "Kërkesë nga një faqe tjetër u refuzua")
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

// session is returned to clients that ask for a token instead of a cookie.
type session struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// startSession creates a session. Browsers get it as an HttpOnly cookie, so
// page scripts never see it; native clients (wantToken) get it in the body
// and send it back as "Authorization: Bearer <token>".
func (s *Server) startSession(w http.ResponseWriter, r *http.Request, userID int64, wantToken bool) (*session, error) {
	token, expires, err := s.store.CreateSession(userID)
	if err != nil {
		return nil, err
	}
	if wantToken {
		return &session{Token: token, ExpiresAt: expires}, nil
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: token, Path: "/", Expires: expires,
		HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteLaxMode,
	})
	return nil, nil
}

func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", Expires: time.Unix(0, 0), MaxAge: -1, HttpOnly: true})
}

// ---- SPA ----

// spa serves files from the built app and falls back to index.html for
// client-side routes such as /expenses/12/edit.
func (s *Server) spa(app fs.FS) http.Handler {
	files := http.FileServerFS(app)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Metoda nuk lejohet", http.StatusMethodNotAllowed)
			return
		}
		p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if p != "" && p != "index.html" {
			if st, err := fs.Stat(app, p); err == nil && !st.IsDir() {
				if strings.HasPrefix(p, "assets/") {
					// Vite puts a content hash in every asset name.
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				}
				files.ServeHTTP(w, r)
				return
			}
		}
		index, err := fs.ReadFile(app, "index.html")
		if err != nil {
			http.Error(w, "Frontend-i nuk është ndërtuar: ekzekuto `npm run build` te frontend/", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		// Reset links carry a token in the URL; keep it off other sites' logs.
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Write(index)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// logRequests logs API requests with their status and duration. Query
// strings are left out so tokens never end up in the log.
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		if strings.HasPrefix(r.URL.Path, "/api/") {
			log.Printf("%s %s %d %s", r.Method, r.URL.Path, rec.status, time.Since(start).Round(time.Millisecond))
		}
	})
}
