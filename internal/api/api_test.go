package api

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"exp-tracker/internal/store"
)

func newTestServer(t *testing.T, opts Options) (*httptest.Server, *store.Store) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "api.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	ts := httptest.NewServer(New(st, opts))
	t.Cleanup(ts.Close)
	return ts, st
}

// client makes API calls like a browser (cookies, Origin header) or, with a
// token, like a native mobile app (Bearer, no Origin, no cookies).
type client struct {
	t      *testing.T
	base   string
	http   *http.Client
	token  string
	origin string
}

func browser(t *testing.T, ts *httptest.Server) *client {
	jar, _ := cookiejar.New(nil)
	return &client{t: t, base: ts.URL, http: &http.Client{Jar: jar}, origin: ts.URL}
}

func mobile(t *testing.T, ts *httptest.Server) *client {
	return &client{t: t, base: ts.URL, http: &http.Client{}}
}

func (c *client) do(method, path string, body any) (int, map[string]any) {
	c.t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, c.base+path, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return c.send(req)
}

func (c *client) send(req *http.Request) (int, map[string]any) {
	c.t.Helper()
	if c.origin != "" {
		req.Header.Set("Origin", c.origin)
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	out := map[string]any{}
	if len(raw) > 0 && raw[0] == '{' {
		json.Unmarshal(raw, &out)
	} else if len(raw) > 0 && raw[0] == '[' {
		var list []any
		json.Unmarshal(raw, &list)
		out["list"] = list
	}
	return resp.StatusCode, out
}

func num(v any) int64 { f, _ := v.(float64); return int64(f) }
func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func TestBrowserAndMobileFlows(t *testing.T) {
	ts, _ := newTestServer(t, Options{AllowSignup: true})

	anon := browser(t, ts)
	if code, _ := anon.do("GET", "/api/v1/expenses", nil); code != http.StatusUnauthorized {
		t.Fatalf("anonymous: %d", code)
	}
	if code, body := anon.do("GET", "/api/v1/config", nil); code != 200 || body["signup"] != true || len(body["presets"].([]any)) != 7 {
		t.Fatalf("config: %d %v", code, body)
	}

	// Browser: register sets a cookie and never exposes the token.
	alice := browser(t, ts)
	code, body := alice.do("POST", "/api/v1/register", map[string]any{"email": "alice@example.com", "password": "sekret-i-gjate", "confirm": "sekret-i-gjate"})
	if code != http.StatusCreated || body["session"] != nil {
		t.Fatalf("register: %d %v", code, body)
	}
	code, cat := alice.do("POST", "/api/v1/categories", map[string]any{"name": "Kafe"})
	if code != http.StatusCreated {
		t.Fatalf("create category: %d %v", code, cat)
	}
	catID := num(cat["id"])
	code, exp := alice.do("POST", "/api/v1/expenses", map[string]any{
		"amount": "1 234,50", "currency": "EUR", "categoryId": catID, "date": "31/05/2024", "description": "Sekreti i Alices",
	})
	if code != http.StatusCreated || num(exp["amountCents"]) != 123450 || exp["date"] != "2024-05-31" || num(exp["allCents"]) != 12098100 {
		t.Fatalf("create expense: %d %v", code, exp)
	}
	expID := itoa(num(exp["id"]))

	if code, body := alice.do("POST", "/api/v1/expenses", map[string]any{"amount": "0", "categoryId": catID, "date": "2024-05-01"}); code != 422 || body["error"] == "" {
		t.Errorf("invalid amount: %d %v", code, body)
	}
	if code, _ := alice.do("DELETE", "/api/v1/categories/"+itoa(catID), nil); code != http.StatusConflict {
		t.Errorf("delete used category: %d", code)
	}

	code, list := alice.do("GET", "/api/v1/expenses?q=sekreti&from=2024-05-01", nil)
	if code != 200 || num(list["summary"].(map[string]any)["count"]) != 1 || len(list["items"].([]any)) != 1 {
		t.Fatalf("list: %d %v", code, list)
	}
	code, dash := alice.do("GET", "/api/v1/dashboard?by=day", nil)
	if code != 200 || dash["by"] != "day" || len(dash["categories"].([]any)) != 1 {
		t.Fatalf("dashboard: %d %v", code, dash)
	}

	// Mobile: login with issueToken gets a bearer token, no cookie.
	bob := mobile(t, ts)
	browser(t, ts).do("POST", "/api/v1/register", map[string]any{"email": "bob@example.com", "password": "fjalekalimi-bob", "confirm": "fjalekalimi-bob"})
	if code, _ := bob.do("POST", "/api/v1/login", map[string]any{"email": "bob@example.com", "password": "gabim-gabim", "issueToken": true}); code != http.StatusUnauthorized {
		t.Errorf("wrong password: %d", code)
	}
	code, login := bob.do("POST", "/api/v1/login", map[string]any{"email": "bob@example.com", "password": "fjalekalimi-bob", "issueToken": true})
	sess, _ := login["session"].(map[string]any)
	if code != 200 || sess == nil || sess["token"] == "" {
		t.Fatalf("mobile login: %d %v", code, login)
	}
	bob.token = sess["token"].(string)
	if code, me := bob.do("GET", "/api/v1/me", nil); code != 200 || me["email"] != "bob@example.com" {
		t.Fatalf("me with bearer: %d %v", code, me)
	}

	// Isolation: bob can't see or touch alice's data.
	if _, l := bob.do("GET", "/api/v1/expenses", nil); num(l["summary"].(map[string]any)["count"]) != 0 {
		t.Error("bob sees alice's expenses")
	}
	if code, _ := bob.do("GET", "/api/v1/expenses/"+expID, nil); code != http.StatusNotFound {
		t.Errorf("bob read alice's expense: %d", code)
	}
	if code, _ := bob.do("PUT", "/api/v1/expenses/"+expID, map[string]any{"amount": "1", "categoryId": catID, "date": "2024-01-01"}); code == 200 {
		t.Error("bob edited alice's expense")
	}
	if code, _ := bob.do("DELETE", "/api/v1/expenses/"+expID, nil); code != http.StatusNotFound {
		t.Errorf("bob deleted alice's expense: %d", code)
	}

	// Bearer logout ends that session only.
	if code, _ := bob.do("POST", "/api/v1/logout", nil); code != http.StatusNoContent {
		t.Errorf("mobile logout: %d", code)
	}
	if code, _ := bob.do("GET", "/api/v1/me", nil); code != http.StatusUnauthorized {
		t.Errorf("token still valid after logout: %d", code)
	}
	bob.token = "not-a-token"
	if code, _ := bob.do("GET", "/api/v1/me", nil); code != http.StatusUnauthorized {
		t.Errorf("bad token: %d", code)
	}

	// Cross-site writes with a valid cookie are refused.
	evil := *alice
	evil.origin = "https://evil.example"
	if code, _ := evil.do("POST", "/api/v1/categories", map[string]any{"name": "X"}); code != http.StatusForbidden {
		t.Errorf("cross-origin write: %d", code)
	}
	// Form posts (no JSON) can't create data either.
	req, _ := http.NewRequest("POST", ts.URL+"/api/v1/categories", strings.NewReader("name=X"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if code, _ := alice.send(req); code != http.StatusUnsupportedMediaType {
		t.Errorf("form post: %d", code)
	}

	// Edit, then delete.
	code, upd := alice.do("PUT", "/api/v1/expenses/"+expID, map[string]any{"amountCents": 500, "currency": "ALL", "categoryId": catID, "date": "2024-06-01"})
	if code != 200 || num(upd["amountCents"]) != 500 || upd["currency"] != "ALL" {
		t.Fatalf("update: %d %v", code, upd)
	}
	if code, _ := alice.do("DELETE", "/api/v1/expenses/"+expID, nil); code != http.StatusNoContent {
		t.Errorf("delete: %d", code)
	}
	if code, _ := alice.do("DELETE", "/api/v1/categories/"+itoa(catID), nil); code != http.StatusNoContent {
		t.Errorf("delete empty category: %d", code)
	}

	// Browser logout clears the cookie session.
	alice.do("POST", "/api/v1/logout", nil)
	if code, _ := alice.do("GET", "/api/v1/me", nil); code != http.StatusUnauthorized {
		t.Errorf("still logged in after logout: %d", code)
	}
}

func TestCurrencies(t *testing.T) {
	ts, _ := newTestServer(t, Options{AllowSignup: true})
	c := browser(t, ts)
	c.do("POST", "/api/v1/register", map[string]any{"email": "c@example.com", "password": "12345678", "confirm": "12345678"})
	if code, b := c.do("PUT", "/api/v1/currencies", map[string]any{"code": "chf", "name": "Frank", "rateToAll": "105,5"}); code != 200 || b["code"] != "CHF" || b["rateToAll"] != 105.5 {
		t.Fatalf("save: %d %v", code, b)
	}
	if code, _ := c.do("PUT", "/api/v1/currencies", map[string]any{"code": "XX", "rateToAll": 1}); code != 422 {
		t.Errorf("bad code: %d", code)
	}
	if code, _ := c.do("DELETE", "/api/v1/currencies/ALL", nil); code != 422 {
		t.Errorf("delete base: %d", code)
	}
	if code, _ := c.do("DELETE", "/api/v1/currencies/CHF", nil); code != http.StatusNoContent {
		t.Errorf("delete: %d", code)
	}
}

func TestImport(t *testing.T) {
	ts, _ := newTestServer(t, Options{AllowSignup: true})
	c := browser(t, ts)
	c.do("POST", "/api/v1/register", map[string]any{"email": "i@example.com", "password": "12345678", "confirm": "12345678"})

	upload := func(csv string, dry bool) (int, map[string]any) {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		fw, _ := mw.CreateFormFile("file", "h.csv")
		fw.Write([]byte(csv))
		if dry {
			mw.WriteField("dry", "1")
		}
		mw.Close()
		req, _ := http.NewRequest("POST", ts.URL+"/api/v1/import", &buf)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		return c.send(req)
	}

	good := "data;shuma;monedha;kategoria;pershkrimi\n31/03/2024;1500;;Ushqim;Market\n01/04/2024;12,50;EUR;Transport;Taksi\n"
	code, b := upload(good, true)
	if p, _ := b["preview"].(map[string]any); code != 200 || num(p["count"]) != 2 || p["first"] != "2024-03-31" {
		t.Fatalf("dry run: %d %v", code, b)
	}
	if _, l := c.do("GET", "/api/v1/expenses", nil); num(l["summary"].(map[string]any)["count"]) != 0 {
		t.Fatal("dry run imported rows")
	}
	code, b = upload(good, false)
	if code != 200 || num(b["inserted"]) != 2 || len(b["newCategories"].([]any)) != 2 {
		t.Fatalf("import: %d %v", code, b)
	}
	code, b = upload("data;shuma;monedha\n2024-01-01;10;XYZ\nbad;1;\n", false)
	if code != 422 || len(b["errors"].([]any)) != 2 {
		t.Fatalf("bad import: %d %v", code, b)
	}
}

func TestSignupDisabledAndSPA(t *testing.T) {
	app := fstest.MapFS{
		"index.html":        {Data: []byte("<div id=root></div>")},
		"assets/app-123.js": {Data: []byte("console.log(1)")},
	}
	ts, _ := newTestServer(t, Options{AllowSignup: false, App: app})
	c := browser(t, ts)
	if code, _ := c.do("POST", "/api/v1/register", map[string]any{"email": "x@example.com", "password": "12345678", "confirm": "12345678"}); code != http.StatusNotFound {
		t.Errorf("register when disabled: %d", code)
	}
	for _, p := range []string{"/", "/expenses/12/edit", "/reset?token=abc"} {
		resp, err := http.Get(ts.URL + p)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 || !strings.Contains(string(b), "root") {
			t.Errorf("SPA fallback %s: %d %q", p, resp.StatusCode, b)
		}
	}
	resp, _ := http.Get(ts.URL + "/assets/app-123.js")
	if resp.StatusCode != 200 || !strings.Contains(resp.Header.Get("Cache-Control"), "immutable") {
		t.Errorf("asset: %d %q", resp.StatusCode, resp.Header.Get("Cache-Control"))
	}
	if code, _ := c.do("GET", "/api/v1/nope", nil); code != http.StatusNotFound {
		t.Errorf("unknown API path: %d", code)
	}
}
