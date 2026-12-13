// Package web serves the HTML interface.
package web

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"strings"

	"exp-tracker/internal/money"
	"exp-tracker/internal/store"
)

//go:embed templates static
var assets embed.FS

type Server struct {
	store   *store.Store
	opts    Options
	pages   map[string]*template.Template
	mux     *http.ServeMux
	handler http.Handler
}

type Options struct {
	// AllowSignup shows the registration page; when false, accounts are
	// created only with the CLI.
	AllowSignup bool
}

var funcs = template.FuncMap{
	"all":     func(cents int64) string { return money.Format(cents, money.BaseCurrency) },
	"amount":  money.Format,
	"number":  money.FormatNumber,
	"input":   money.InputValue,
	"percent": func(f float64) string { return strings.Replace(fmt.Sprintf("%.1f%%", f*100), ".", ",", 1) },
}

func New(st *store.Store, opts Options) (*Server, error) {
	s := &Server{store: st, opts: opts, pages: map[string]*template.Template{}, mux: http.NewServeMux()}
	pages, err := fs.Glob(assets, "templates/pages/*.html")
	if err != nil {
		return nil, err
	}
	for _, p := range pages {
		t, err := template.New("layout.html").Funcs(funcs).ParseFS(assets, "templates/layout.html", "templates/partials/*.html", p)
		if err != nil {
			return nil, err
		}
		s.pages[strings.TrimSuffix(p[len("templates/pages/"):], ".html")] = t
	}
	static, _ := fs.Sub(assets, "static")
	s.mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(static)))
	s.routes()
	s.handler = logRequests(sameOrigin(s.mux))
	return s, nil
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /login", s.loginPage)
	s.mux.HandleFunc("POST /login", s.login)
	s.mux.HandleFunc("GET /register", s.registerPage)
	s.mux.HandleFunc("POST /register", s.register)
	s.mux.HandleFunc("GET /reset", s.resetPage)
	s.mux.HandleFunc("POST /reset", s.resetPassword)

	// Everything below requires a logged-in user.
	private := func(pattern string, h http.HandlerFunc) { s.mux.HandleFunc(pattern, s.requireUser(h)) }

	private("POST /logout", s.logout)
	private("GET /account", s.accountPage)
	private("POST /account/password", s.changePassword)

	private("GET /{$}", s.dashboard)

	private("GET /expenses", s.listExpenses)
	private("GET /expenses/new", s.newExpense)
	private("POST /expenses", s.createExpense)
	private("GET /expenses/{id}/edit", s.editExpense)
	private("POST /expenses/{id}", s.updateExpense)
	private("POST /expenses/{id}/delete", s.deleteExpense)

	private("GET /categories", s.listCategories)
	private("POST /categories", s.createCategory)
	private("POST /categories/{id}", s.renameCategory)
	private("POST /categories/{id}/delete", s.deleteCategory)

	private("GET /currencies", s.listCurrencies)
	private("POST /currencies", s.saveCurrency)
	private("POST /currencies/{code}/delete", s.deleteCurrency)

	private("GET /import", s.importPage)
	private("POST /import", s.importUpload)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.handler.ServeHTTP(w, r)
}

// render executes a page inside the layout. data may set "Error"; the flash
// message comes from the ?msg= parameter set by redirectMsg.
func (s *Server) render(w http.ResponseWriter, r *http.Request, page string, data map[string]any) {
	t, ok := s.pages[page]
	if !ok {
		http.Error(w, "faqja mungon: "+page, http.StatusInternalServerError)
		return
	}
	if data == nil {
		data = map[string]any{}
	}
	data["Nav"] = page
	if u := currentUser(r); u.ID != 0 {
		data["User"] = u
	}
	if _, set := data["Flash"]; !set {
		data["Flash"] = r.URL.Query().Get("msg")
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		s.serverError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if msg, _ := data["Error"].(string); msg != "" || data["Errors"] != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
	}
	buf.WriteTo(w)
}

func (s *Server) serverError(w http.ResponseWriter, err error) {
	log.Printf("gabim: %v", err)
	http.Error(w, "Gabim i brendshëm: "+err.Error(), http.StatusInternalServerError)
}

// redirectMsg redirects after a POST and shows msg as a flash on the next page.
func redirectMsg(w http.ResponseWriter, r *http.Request, path, msg string) {
	if msg != "" {
		sep := "?"
		if strings.Contains(path, "?") {
			sep = "&"
		}
		path += sep + "msg=" + url.QueryEscape(msg)
	}
	http.Redirect(w, r, path, http.StatusSeeOther)
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// logRequests logs every non-static request with its status. Query strings
// are left out so tokens never end up in the log.
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		if !strings.HasPrefix(r.URL.Path, "/static/") {
			log.Printf("%s %s %d", r.Method, r.URL.Path, rec.status)
		}
	})
}
