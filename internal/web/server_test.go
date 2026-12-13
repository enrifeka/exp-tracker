package web

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"exp-tracker/internal/store"
)

func newTestServer(t *testing.T, opts Options) (*httptest.Server, *store.Store) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "web.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	srv, err := New(st, opts)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)
	return ts, st
}

// client is a browser-like client: keeps cookies, doesn't follow redirects.
func client(t *testing.T) *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

// post submits a form the way a browser does, including the Origin header.
func post(t *testing.T, c *http.Client, u string, form url.Values) *http.Response {
	t.Helper()
	req, _ := http.NewRequest("POST", u, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if p, err := url.Parse(u); err == nil {
		req.Header.Set("Origin", p.Scheme+"://"+p.Host)
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp
}

func get(t *testing.T, c *http.Client, u string) (*http.Response, string) {
	t.Helper()
	resp, err := c.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

func TestAuthFlowAndIsolation(t *testing.T) {
	ts, st := newTestServer(t, Options{AllowSignup: true})

	anon := client(t)
	if resp, _ := get(t, anon, ts.URL+"/expenses?q=x"); resp.StatusCode != http.StatusSeeOther ||
		resp.Header.Get("Location") != "/login?next=%2Fexpenses%3Fq%3Dx" {
		t.Fatalf("anonymous request: %d %s", resp.StatusCode, resp.Header.Get("Location"))
	}

	alice := client(t)
	resp := post(t, alice, ts.URL+"/register", url.Values{"email": {"alice@example.com"}, "password": {"sekret-i-gjate"}, "confirm": {"sekret-i-gjate"}})
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("register: %d", resp.StatusCode)
	}
	resp = post(t, alice, ts.URL+"/categories", url.Values{"name": {"Kafe"}})
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("create category: %d", resp.StatusCode)
	}
	a, _ := st.UserByEmail("alice@example.com")
	cats, _ := st.Categories(a.ID)
	resp = post(t, alice, ts.URL+"/expenses", url.Values{
		"amount": {"150"}, "currency": {"ALL"}, "category": {itoa(cats[0].ID)}, "date": {"2024-05-01"}, "description": {"Sekreti i Alices"},
	})
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("create expense: %d", resp.StatusCode)
	}
	exps, _ := st.Expenses(store.Filter{UserID: a.ID}, 10, 0)
	expID := itoa(exps[0].ID)

	if _, err := st.CreateUser("bob@example.com", "fjalekalimi-bob"); err != nil {
		t.Fatal(err)
	}
	bob := client(t)
	if resp := post(t, bob, ts.URL+"/login", url.Values{"email": {"bob@example.com"}, "password": {"gabim-gabim"}}); resp.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("wrong password: %d", resp.StatusCode)
	}
	if resp := post(t, bob, ts.URL+"/login", url.Values{"email": {"bob@example.com"}, "password": {"fjalekalimi-bob"}, "next": {"//evil.example"}}); resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/" {
		t.Fatalf("login: %d %s", resp.StatusCode, resp.Header.Get("Location"))
	}

	if _, body := get(t, bob, ts.URL+"/expenses"); strings.Contains(body, "Sekreti i Alices") {
		t.Error("bob sees alice's expense in the list")
	}
	if resp, _ := get(t, bob, ts.URL+"/expenses/"+expID+"/edit"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("bob opened alice's expense: %d", resp.StatusCode)
	}
	if resp := post(t, bob, ts.URL+"/expenses/"+expID+"/delete", nil); resp.StatusCode != http.StatusNotFound {
		t.Errorf("bob deleted alice's expense: %d", resp.StatusCode)
	}
	if n, _ := st.Summary(store.Filter{UserID: a.ID}); n.Count != 1 {
		t.Error("alice's expense is gone")
	}

	// Cross-site form posts are refused even with a valid session.
	req, _ := http.NewRequest("POST", ts.URL+"/categories", strings.NewReader("name=X"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", "https://evil.example")
	if resp, err := alice.Do(req); err != nil || resp.StatusCode != http.StatusForbidden {
		t.Errorf("cross-origin post: %v %v", resp.StatusCode, err)
	}

	// Logging out invalidates the session.
	post(t, alice, ts.URL+"/logout", nil)
	if resp, _ := get(t, alice, ts.URL+"/"); resp.StatusCode != http.StatusSeeOther {
		t.Errorf("still logged in after logout: %d", resp.StatusCode)
	}
}

func TestSignupCanBeDisabled(t *testing.T) {
	ts, _ := newTestServer(t, Options{AllowSignup: false})
	c := client(t)
	if resp, _ := get(t, c, ts.URL+"/register"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("GET /register: %d", resp.StatusCode)
	}
	if resp := post(t, c, ts.URL+"/register", url.Values{"email": {"x@example.com"}, "password": {"12345678"}, "confirm": {"12345678"}}); resp.StatusCode != http.StatusNotFound {
		t.Errorf("POST /register: %d", resp.StatusCode)
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func TestResetLinkFlow(t *testing.T) {
	ts, st := newTestServer(t, Options{})
	u, _ := st.CreateUser("owner@example.com", "")
	token, _ := st.CreatePasswordReset(u.ID)
	c := client(t)

	resp, body := get(t, c, ts.URL+"/reset?token="+token)
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, "owner@example.com") {
		t.Fatalf("reset page: %d", resp.StatusCode)
	}
	// The token must not leak to other sites, but "no-referrer" would make
	// browsers post the form with "Origin: null", which sameOrigin rejects.
	if p := resp.Header.Get("Referrer-Policy"); p != "same-origin" {
		t.Errorf("reset page Referrer-Policy = %q, want same-origin", p)
	}
	resp = post(t, c, ts.URL+"/reset", url.Values{"token": {token}, "password": {"fjalekalim-i-ri"}, "confirm": {"fjalekalim-i-ri"}})
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("reset: %d", resp.StatusCode)
	}
	if resp, _ := get(t, c, ts.URL+"/"); resp.StatusCode != http.StatusOK {
		t.Errorf("not logged in after reset: %d", resp.StatusCode)
	}
	if resp, body := get(t, client(t), ts.URL+"/reset?token="+token); resp.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(body, "pavlefshëm") {
		t.Errorf("used link still works: %d", resp.StatusCode)
	}
}

func TestSameOriginRejectsNullOrigin(t *testing.T) {
	ts, _ := newTestServer(t, Options{AllowSignup: true})
	for _, origin := range []string{"null", "https://evil.example"} {
		req, _ := http.NewRequest("POST", ts.URL+"/login", strings.NewReader("email=a&password=b"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Origin", origin)
		resp, err := client(t).Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("Origin %q: status %d, want 403", origin, resp.StatusCode)
		}
	}
}
