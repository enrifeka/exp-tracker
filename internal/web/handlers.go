package web

import (
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"

	"exp-tracker/internal/importer"
	"exp-tracker/internal/money"
	"exp-tracker/internal/store"
)

const pageSize = 50

// filterForm feeds the shared "filters" partial.
type filterForm struct {
	Action     string
	F          store.Filter
	By         store.Granularity // only shown on the dashboard
	Categories []store.Category
	Currencies []store.Currency
	Presets    []preset
}

// preset is a one-click date range that keeps the rest of the filter.
type preset struct {
	Label  string
	URL    string
	Active bool
}

func (s *Server) filterForm(action string, f store.Filter, by store.Granularity) (filterForm, error) {
	cats, err := s.store.Categories(f.UserID)
	if err != nil {
		return filterForm{}, err
	}
	curs, err := s.store.Currencies()
	return filterForm{Action: action, F: f, By: by, Categories: cats, Currencies: curs, Presets: presets(action, f, by)}, err
}

func presets(action string, f store.Filter, by store.Granularity) []preset {
	now := time.Now()
	d := func(t time.Time) string { return t.Format("2006-01-02") }
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
	yearStart := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, time.Local)
	ranges := []struct{ label, from, to string }{
		{"30 ditët e fundit", d(now.AddDate(0, 0, -29)), d(now)},
		{"Ky muaj", d(monthStart), d(now)},
		{"Muaji i kaluar", d(monthStart.AddDate(0, -1, 0)), d(monthStart.AddDate(0, 0, -1))},
		{"3 muajt e fundit", d(monthStart.AddDate(0, -2, 0)), d(now)},
		{"Ky vit", d(yearStart), d(now)},
		{"Viti i kaluar", d(yearStart.AddDate(-1, 0, 0)), d(yearStart.AddDate(0, 0, -1))},
		{"Gjithçka", "", ""},
	}
	out := make([]preset, len(ranges))
	for i, r := range ranges {
		g := f
		g.From, g.To = r.from, r.to
		v := g.Values()
		if by != "" {
			v.Set("by", string(by))
		}
		url := action
		if len(v) > 0 {
			url += "?" + v.Encode()
		}
		out[i] = preset{Label: r.label, URL: url, Active: f.From == r.from && f.To == r.to}
	}
	return out
}

// ---- Dashboard ----

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.FilterFromQuery(q)
	f.UserID = currentUser(r).ID
	by := store.ParseGranularity(q.Get("by"))

	sum, err := s.store.Summary(f)
	if err != nil {
		s.serverError(w, err)
		return
	}
	var note string
	if by == store.Day && daysBetween(sum.First, sum.Last) > 400 {
		by = store.Month
		note = "Periudha është shumë e gjatë për grafik ditor, u shfaq sipas muajve. Ngushto datat për të parë ditët."
	}
	periods, err := s.store.TotalsByPeriod(f, by)
	if err != nil {
		s.serverError(w, err)
		return
	}
	cats, err := s.store.TotalsByCategory(f)
	if err != nil {
		s.serverError(w, err)
		return
	}
	ff, err := s.filterForm("/", f, by)
	if err != nil {
		s.serverError(w, err)
		return
	}

	var avg int64
	if len(periods) > 0 {
		avg = sum.TotalCents / int64(len(periods))
	}
	var top *store.CategoryTotal
	if len(cats) > 0 {
		top = &cats[0]
	}
	s.render(w, r, "dashboard", map[string]any{
		"Title":      "Paneli",
		"Filter":     ff,
		"Summary":    sum,
		"Average":    avg,
		"AvgLabel":   map[store.Granularity]string{store.Day: "ditë", store.Month: "muaj", store.Year: "vit"}[by],
		"Top":        top,
		"Categories": cats,
		"Note":       note,
		"CategoryURL": func(id int64) template.URL {
			v := f.Values()
			v.Set("category", strconv.FormatInt(id, 10))
			return template.URL("/expenses?" + v.Encode())
		},
		"Chart": map[string]any{
			"by":         by,
			"periods":    periods,
			"categories": foldCategories(cats, 12),
			"filter":     f.Values().Encode(),
			"from":       f.From,
			"to":         f.To,
		},
	})
}

// foldCategories keeps the chart readable: beyond max bars the smallest
// categories are merged into a single bar.
func foldCategories(cats []store.CategoryTotal, max int) []store.CategoryTotal {
	if len(cats) <= max {
		return cats
	}
	out := append([]store.CategoryTotal{}, cats[:max-1]...)
	rest := store.CategoryTotal{}
	for _, c := range cats[max-1:] {
		rest.Count += c.Count
		rest.Cents += c.Cents
		rest.Share += c.Share
	}
	rest.Name = fmt.Sprintf("%d kategori të tjera", len(cats)-max+1)
	return append(out, rest)
}

func daysBetween(a, b string) int {
	ta, err1 := time.Parse("2006-01-02", a)
	tb, err2 := time.Parse("2006-01-02", b)
	if err1 != nil || err2 != nil {
		return 0
	}
	return int(tb.Sub(ta).Hours() / 24)
}

// ---- Expenses ----

func (s *Server) listExpenses(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.FilterFromQuery(q)
	f.UserID = currentUser(r).ID
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	sum, err := s.store.Summary(f)
	if err != nil {
		s.serverError(w, err)
		return
	}
	items, err := s.store.Expenses(f, pageSize, (page-1)*pageSize)
	if err != nil {
		s.serverError(w, err)
		return
	}
	ff, err := s.filterForm("/expenses", f, "")
	if err != nil {
		s.serverError(w, err)
		return
	}
	pages := (sum.Count + pageSize - 1) / pageSize
	pageURL := func(n int) string {
		if n < 1 || n > pages {
			return ""
		}
		v := f.Values()
		v.Set("page", strconv.Itoa(n))
		return "/expenses?" + v.Encode()
	}
	s.render(w, r, "expenses", map[string]any{
		"Title":     "Shpenzimet",
		"Filter":    ff,
		"Summary":   sum,
		"Expenses":  items,
		"Page":      page,
		"Pages":     pages,
		"PrevURL":   pageURL(page - 1),
		"NextURL":   pageURL(page + 1),
		"ChartURL":  "/?" + f.Values().Encode(),
		"Filtering": !f.IsZero(),
	})
}

// expenseForm holds the raw form values so they survive a validation error.
type expenseForm struct {
	ID          int64
	Date        string
	Amount      string
	Currency    string
	CategoryID  int64
	Description string
}

func (s *Server) renderExpenseForm(w http.ResponseWriter, r *http.Request, form expenseForm, errMsg string) {
	cats, err := s.store.Categories(currentUser(r).ID)
	if err != nil {
		s.serverError(w, err)
		return
	}
	curs, err := s.store.Currencies()
	if err != nil {
		s.serverError(w, err)
		return
	}
	title := "Shto shpenzim"
	if form.ID > 0 {
		title = "Ndrysho shpenzimin"
	}
	s.render(w, r, "expense_form", map[string]any{
		"Title":      title,
		"Form":       form,
		"Categories": cats,
		"Currencies": curs,
		"Error":      errMsg,
	})
}

func (s *Server) newExpense(w http.ResponseWriter, r *http.Request) {
	// After saving we come back here with the previous choices pre-filled,
	// which makes entering several receipts in a row quick.
	q := r.URL.Query()
	form := expenseForm{Date: q.Get("date"), Currency: q.Get("currency")}
	form.CategoryID, _ = strconv.ParseInt(q.Get("category"), 10, 64)
	if form.Date == "" {
		form.Date = time.Now().Format("2006-01-02")
	}
	if form.Currency == "" {
		form.Currency = money.BaseCurrency
	}
	s.renderExpenseForm(w, r, form, "")
}

func parseExpenseForm(r *http.Request) (store.Expense, expenseForm, error) {
	form := expenseForm{
		Date:        strings.TrimSpace(r.FormValue("date")),
		Amount:      strings.TrimSpace(r.FormValue("amount")),
		Currency:    r.FormValue("currency"),
		Description: r.FormValue("description"),
	}
	form.CategoryID, _ = strconv.ParseInt(r.FormValue("category"), 10, 64)
	e := store.Expense{UserID: currentUser(r).ID, Currency: form.Currency, CategoryID: form.CategoryID, Description: form.Description}
	var err error
	if e.Date, err = money.ParseDate(form.Date); err != nil {
		return e, form, err
	}
	if e.AmountCents, err = money.ParseAmount(form.Amount); err != nil {
		return e, form, err
	}
	return e, form, nil
}

func (s *Server) createExpense(w http.ResponseWriter, r *http.Request) {
	e, form, err := parseExpenseForm(r)
	if err == nil {
		_, err = s.store.CreateExpense(e)
	}
	if err != nil {
		s.renderExpenseForm(w, r, form, err.Error())
		return
	}
	msg := fmt.Sprintf("U shtua: %s", money.Format(e.AmountCents, e.Currency))
	redirectMsg(w, r, fmt.Sprintf("/expenses/new?date=%s&currency=%s&category=%d", e.Date, e.Currency, e.CategoryID), msg)
}

func pathID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil && id > 0
}

func (s *Server) editExpense(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	e, err := s.store.Expense(currentUser(r).ID, id)
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	} else if err != nil {
		s.serverError(w, err)
		return
	}
	s.renderExpenseForm(w, r, expenseForm{
		ID: e.ID, Date: e.Date, Amount: money.InputValue(e.AmountCents),
		Currency: e.Currency, CategoryID: e.CategoryID, Description: e.Description,
	}, "")
}

func (s *Server) updateExpense(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	e, form, err := parseExpenseForm(r)
	form.ID, e.ID = id, id
	if err == nil {
		err = s.store.UpdateExpense(e)
	}
	if err != nil {
		s.renderExpenseForm(w, r, form, err.Error())
		return
	}
	redirectMsg(w, r, "/expenses", "Shpenzimi u ndryshua")
}

func (s *Server) deleteExpense(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := s.store.DeleteExpense(currentUser(r).ID, id); errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	} else if err != nil {
		s.serverError(w, err)
		return
	}
	redirectMsg(w, r, "/expenses", "Shpenzimi u fshi")
}

// ---- Categories ----

func (s *Server) listCategories(w http.ResponseWriter, r *http.Request) {
	s.renderCategories(w, r, r.URL.Query().Get("err"))
}

func (s *Server) renderCategories(w http.ResponseWriter, r *http.Request, errMsg string) {
	cats, err := s.store.Categories(currentUser(r).ID)
	if err != nil {
		s.serverError(w, err)
		return
	}
	s.render(w, r, "categories", map[string]any{"Title": "Kategoritë", "Categories": cats, "Error": errMsg})
}

func (s *Server) createCategory(w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("name")
	if _, err := s.store.CreateCategory(currentUser(r).ID, name); err != nil {
		s.renderCategories(w, r, err.Error())
		return
	}
	redirectMsg(w, r, "/categories", "Kategoria u shtua")
}

func (s *Server) renameCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := s.store.RenameCategory(currentUser(r).ID, id, r.FormValue("name")); err != nil {
		s.renderCategories(w, r, err.Error())
		return
	}
	redirectMsg(w, r, "/categories", "Kategoria u riemërtua")
}

func (s *Server) deleteCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := s.store.DeleteCategory(currentUser(r).ID, id); err != nil {
		s.renderCategories(w, r, "Kategoria nuk u fshi: "+err.Error())
		return
	}
	redirectMsg(w, r, "/categories", "Kategoria u fshi")
}

// ---- Currencies ----

func (s *Server) renderCurrencies(w http.ResponseWriter, r *http.Request, errMsg string) {
	curs, err := s.store.Currencies()
	if err != nil {
		s.serverError(w, err)
		return
	}
	s.render(w, r, "currencies", map[string]any{"Title": "Monedhat", "Currencies": curs, "Error": errMsg})
}

func (s *Server) listCurrencies(w http.ResponseWriter, r *http.Request) {
	s.renderCurrencies(w, r, "")
}

func (s *Server) saveCurrency(w http.ResponseWriter, r *http.Request) {
	rate, err := strconv.ParseFloat(strings.Replace(strings.TrimSpace(r.FormValue("rate")), ",", ".", 1), 64)
	if err != nil {
		s.renderCurrencies(w, r, "Kursi nuk është numër i vlefshëm")
		return
	}
	c := store.Currency{Code: r.FormValue("code"), Name: r.FormValue("name"), Symbol: r.FormValue("symbol"), RateToAll: rate}
	if err := s.store.SaveCurrency(c); err != nil {
		s.renderCurrencies(w, r, err.Error())
		return
	}
	redirectMsg(w, r, "/currencies", "Monedha u ruajt")
}

func (s *Server) deleteCurrency(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DeleteCurrency(r.PathValue("code")); err != nil {
		s.renderCurrencies(w, r, "Monedha nuk u fshi: "+err.Error())
		return
	}
	redirectMsg(w, r, "/currencies", "Monedha u fshi")
}

// ---- Import ----

func (s *Server) importPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "import", map[string]any{"Title": "Importo"})
}

func (s *Server) importUpload(w http.ResponseWriter, r *http.Request) {
	data := map[string]any{"Title": "Importo"}
	fail := func(errs ...error) {
		const maxShown = 50
		data["Errors"] = errs
		if len(errs) > maxShown {
			data["Errors"] = errs[:maxShown]
			data["MoreErrors"] = len(errs) - maxShown
		}
		s.render(w, r, "import", data)
	}

	if err := r.ParseMultipartForm(32 << 20); err != nil {
		fail(fmt.Errorf("skedari nuk u lexua: %w", err))
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		fail(errors.New("zgjidh një skedar CSV"))
		return
	}
	defer file.Close()
	data["FileName"] = header.Filename

	parsed, errs := importer.ParseCSV(file)
	rows := parsed.Rows
	data["Income"] = parsed.Income
	currencyErrs, err := s.store.CheckImport(rows)
	if err != nil {
		s.serverError(w, err)
		return
	}
	if errs = append(errs, currencyErrs...); len(errs) > 0 {
		fail(errs...)
		return
	}
	if len(rows) == 0 {
		fail(errors.New("skedari nuk ka asnjë rresht me të dhëna"))
		return
	}

	if r.FormValue("dry") != "" {
		data["Preview"] = previewOf(rows)
		s.render(w, r, "import", data)
		return
	}
	res, err := s.store.Import(currentUser(r).ID, rows)
	if err != nil {
		fail(err)
		return
	}
	msg := fmt.Sprintf("U importuan %d shpenzime nga %s", res.Inserted, header.Filename)
	if n := len(parsed.Income); n > 0 {
		msg += fmt.Sprintf(" · %d rreshta të ardhurash u kapërcyen", n)
	}
	if n := len(res.NewCategories); n > 0 {
		msg += fmt.Sprintf(" · %d kategori të reja: %s", n, strings.Join(res.NewCategories, ", "))
	}
	redirectMsg(w, r, "/expenses", msg)
}

type importPreview struct {
	Count       int
	First, Last string
	ByCurrency  map[string]int64
	Sample      []store.ImportRow
}

func previewOf(rows []store.ImportRow) importPreview {
	p := importPreview{Count: len(rows), First: rows[0].Date, Last: rows[0].Date, ByCurrency: map[string]int64{}}
	for _, r := range rows {
		p.First = min(p.First, r.Date)
		p.Last = max(p.Last, r.Date)
		code := r.Currency
		if code == "" {
			code = money.BaseCurrency
		}
		p.ByCurrency[code] += r.AmountCents
	}
	p.Sample = rows[:min(len(rows), 15)]
	return p
}
