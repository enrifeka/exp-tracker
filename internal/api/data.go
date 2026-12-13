package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"exp-tracker/internal/importer"
	"exp-tracker/internal/money"
	"exp-tracker/internal/store"
)

const (
	defaultPageSize = 50
	maxPageSize     = 200
)

// ---- DTOs: amounts are integer cents, dates YYYY-MM-DD; clients format. ----

type expenseDTO struct {
	ID           int64   `json:"id"`
	Date         string  `json:"date"`
	AmountCents  int64   `json:"amountCents"`
	Currency     string  `json:"currency"`
	RateToAll    float64 `json:"rateToAll"`
	AllCents     int64   `json:"allCents"`
	CategoryID   int64   `json:"categoryId"`
	CategoryName string  `json:"categoryName"`
	Description  string  `json:"description"`
}

func toExpense(e store.Expense) expenseDTO {
	return expenseDTO{
		ID: e.ID, Date: e.Date, AmountCents: e.AmountCents, Currency: e.Currency, RateToAll: e.RateToAll,
		AllCents: e.AllCents(), CategoryID: e.CategoryID, CategoryName: e.CategoryName, Description: e.Description,
	}
}

type categoryDTO struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Count      int    `json:"count"`
	TotalCents int64  `json:"totalCents"`
}

type currencyDTO struct {
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Symbol    string  `json:"symbol"`
	RateToAll float64 `json:"rateToAll"`
	InUse     int     `json:"inUse"`
	IsBase    bool    `json:"isBase"`
}

type summaryDTO struct {
	Count      int    `json:"count"`
	TotalCents int64  `json:"totalCents"`
	First      string `json:"first"`
	Last       string `json:"last"`
}

func toSummary(s store.Summary) summaryDTO {
	return summaryDTO{Count: s.Count, TotalCents: s.TotalCents, First: s.First, Last: s.Last}
}

type filterDTO struct {
	Q        string `json:"q"`
	Category int64  `json:"category"`
	Currency string `json:"currency"`
	From     string `json:"from"`
	To       string `json:"to"`
}

func toFilter(f store.Filter) filterDTO {
	return filterDTO{Q: f.Query, Category: f.CategoryID, Currency: f.Currency, From: f.From, To: f.To}
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusNotFound, "nuk u gjet")
		return 0, false
	}
	return id, true
}

// storeError maps store errors to HTTP statuses: not found → 404, in use →
// 409, anything else is a validation message → 422.
func storeError(w http.ResponseWriter, err error, prefix string) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, prefix+err.Error())
	case errors.Is(err, store.ErrInUse):
		writeError(w, http.StatusConflict, prefix+err.Error())
	default:
		writeError(w, http.StatusUnprocessableEntity, prefix+err.Error())
	}
}

// ---- Dashboard ----

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.FilterFromQuery(q)
	f.UserID = currentUser(r).ID
	by := store.ParseGranularity(q.Get("by"))

	sum, err := s.store.Summary(f)
	if err != nil {
		serverError(w, err)
		return
	}
	var note string
	if by == store.Day && daysBetween(sum.First, sum.Last) > 400 {
		by = store.Month
		note = "Periudha është shumë e gjatë për grafik ditor, u shfaq sipas muajve. Ngushto datat për të parë ditët."
	}
	periods, err := s.store.TotalsByPeriod(f, by)
	if err != nil {
		serverError(w, err)
		return
	}
	cats, err := s.store.TotalsByCategory(f)
	if err != nil {
		serverError(w, err)
		return
	}
	var avg int64
	if len(periods) > 0 {
		avg = sum.TotalCents / int64(len(periods))
	}
	if periods == nil {
		periods = []store.Point{}
	}
	if cats == nil {
		cats = []store.CategoryTotal{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"filter":       toFilter(f),
		"by":           by, // may differ from the request, see note
		"note":         note,
		"summary":      toSummary(sum),
		"averageCents": avg,
		"periods":      periods,
		"categories":   cats,
		// The chart folds the smallest categories into one bar (id 0).
		"chartCategories": foldCategories(cats, 12),
	})
}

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
	page = max(page, 1)
	size, _ := strconv.Atoi(q.Get("pageSize"))
	if size <= 0 {
		size = defaultPageSize
	}
	size = min(size, maxPageSize)

	sum, err := s.store.Summary(f)
	if err != nil {
		serverError(w, err)
		return
	}
	items, err := s.store.Expenses(f, size, (page-1)*size)
	if err != nil {
		serverError(w, err)
		return
	}
	out := make([]expenseDTO, len(items))
	for i, e := range items {
		out[i] = toExpense(e)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"filter":   toFilter(f),
		"summary":  toSummary(sum),
		"items":    out,
		"page":     page,
		"pageSize": size,
		"pages":    (sum.Count + size - 1) / size,
	})
}

func (s *Server) getExpense(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	e, err := s.store.Expense(currentUser(r).ID, id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Shpenzimi nuk u gjet")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toExpense(e))
}

// expenseInput accepts the amount either as typed by a person ("1 234,50",
// parsed the same way as the classic form) or as integer cents.
type expenseInput struct {
	Date        string `json:"date"`
	Amount      string `json:"amount"`
	AmountCents *int64 `json:"amountCents"`
	Currency    string `json:"currency"`
	CategoryID  int64  `json:"categoryId"`
	Description string `json:"description"`
}

func (in expenseInput) toExpense(userID int64) (store.Expense, error) {
	e := store.Expense{UserID: userID, Currency: in.Currency, CategoryID: in.CategoryID, Description: in.Description}
	var err error
	if e.Date, err = money.ParseDate(in.Date); err != nil {
		return e, err
	}
	if in.AmountCents != nil {
		e.AmountCents = *in.AmountCents
	} else if e.AmountCents, err = money.ParseAmount(in.Amount); err != nil {
		return e, err
	}
	return e, nil
}

func (s *Server) createExpense(w http.ResponseWriter, r *http.Request) {
	var in expenseInput
	if !readJSON(w, r, &in) {
		return
	}
	uid := currentUser(r).ID
	e, err := in.toExpense(uid)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	id, err := s.store.CreateExpense(e)
	if err != nil {
		storeError(w, err, "")
		return
	}
	saved, err := s.store.Expense(uid, id)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toExpense(saved))
}

func (s *Server) updateExpense(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in expenseInput
	if !readJSON(w, r, &in) {
		return
	}
	uid := currentUser(r).ID
	e, err := in.toExpense(uid)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	e.ID = id
	if err := s.store.UpdateExpense(e); err != nil {
		storeError(w, err, "")
		return
	}
	saved, err := s.store.Expense(uid, id)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toExpense(saved))
}

func (s *Server) deleteExpense(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.store.DeleteExpense(currentUser(r).ID, id); err != nil {
		storeError(w, err, "")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- Categories ----

func (s *Server) categoryList(userID int64) ([]categoryDTO, error) {
	cats, err := s.store.Categories(userID)
	out := make([]categoryDTO, len(cats))
	for i, c := range cats {
		out[i] = categoryDTO{ID: c.ID, Name: c.Name, Count: c.Count, TotalCents: c.TotalCents}
	}
	return out, err
}

func (s *Server) listCategories(w http.ResponseWriter, r *http.Request) {
	cats, err := s.categoryList(currentUser(r).ID)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cats)
}

type nameInput struct {
	Name string `json:"name"`
}

func (s *Server) createCategory(w http.ResponseWriter, r *http.Request) {
	var in nameInput
	if !readJSON(w, r, &in) {
		return
	}
	id, err := s.store.CreateCategory(currentUser(r).ID, in.Name)
	if err != nil {
		storeError(w, err, "")
		return
	}
	writeJSON(w, http.StatusCreated, categoryDTO{ID: id, Name: strings.TrimSpace(in.Name)})
}

func (s *Server) renameCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in nameInput
	if !readJSON(w, r, &in) {
		return
	}
	if err := s.store.RenameCategory(currentUser(r).ID, id, in.Name); err != nil {
		storeError(w, err, "")
		return
	}
	writeJSON(w, http.StatusOK, categoryDTO{ID: id, Name: strings.TrimSpace(in.Name)})
}

func (s *Server) deleteCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.store.DeleteCategory(currentUser(r).ID, id); err != nil {
		storeError(w, err, "Kategoria nuk u fshi: ")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- Currencies ----

func (s *Server) listCurrencies(w http.ResponseWriter, r *http.Request) {
	curs, err := s.store.Currencies()
	if err != nil {
		serverError(w, err)
		return
	}
	out := make([]currencyDTO, len(curs))
	for i, c := range curs {
		out[i] = currencyDTO{Code: c.Code, Name: c.Name, Symbol: c.Symbol, RateToAll: c.RateToAll, InUse: c.InUse, IsBase: c.IsBase()}
	}
	writeJSON(w, http.StatusOK, out)
}

// flexNumber accepts 105, 105.5, "105,5" or "105.5".
type flexNumber float64

func (n *flexNumber) UnmarshalJSON(b []byte) error {
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	switch x := v.(type) {
	case float64:
		*n = flexNumber(x)
	case string:
		f, err := strconv.ParseFloat(strings.Replace(strings.TrimSpace(x), ",", ".", 1), 64)
		if err != nil {
			return errors.New("Kursi nuk është numër i vlefshëm")
		}
		*n = flexNumber(f)
	default:
		return errors.New("Kursi nuk është numër i vlefshëm")
	}
	return nil
}

// saveCurrency creates or updates a currency (they are shared by all accounts).
func (s *Server) saveCurrency(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code   string     `json:"code"`
		Name   string     `json:"name"`
		Symbol string     `json:"symbol"`
		Rate   flexNumber `json:"rateToAll"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	c := store.Currency{Code: in.Code, Name: in.Name, Symbol: in.Symbol, RateToAll: float64(in.Rate)}
	if err := s.store.SaveCurrency(c); err != nil {
		storeError(w, err, "")
		return
	}
	saved, err := s.store.Currency(strings.ToUpper(strings.TrimSpace(in.Code)))
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, currencyDTO{Code: saved.Code, Name: saved.Name, Symbol: saved.Symbol, RateToAll: saved.RateToAll, IsBase: saved.IsBase()})
}

func (s *Server) deleteCurrency(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DeleteCurrency(r.PathValue("code")); err != nil {
		storeError(w, err, "Monedha nuk u fshi: ")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- Import ----

type importRowDTO struct {
	Line        int    `json:"line"`
	Date        string `json:"date"`
	AmountCents int64  `json:"amountCents"`
	Currency    string `json:"currency"`
	Category    string `json:"category"`
	Description string `json:"description"`
}

func toImportRows(rows []store.ImportRow) []importRowDTO {
	out := make([]importRowDTO, len(rows))
	for i, r := range rows {
		cur := strings.ToUpper(r.Currency)
		if cur == "" {
			cur = money.BaseCurrency
		}
		out[i] = importRowDTO{Line: r.Line, Date: r.Date, AmountCents: r.AmountCents, Currency: cur, Category: r.Category, Description: r.Description}
	}
	return out
}

// importUpload takes a multipart form: "file" (CSV) and optional "dry"
// ("1" = only check). Import is all-or-nothing: any bad row and nothing is added.
func (s *Server) importUpload(w http.ResponseWriter, r *http.Request) {
	resp := map[string]any{}
	fail := func(errs ...error) {
		const maxShown = 50
		msgs := make([]string, 0, min(len(errs), maxShown))
		for _, e := range errs[:min(len(errs), maxShown)] {
			msgs = append(msgs, e.Error())
		}
		resp["error"] = "Skedari nuk u importua. Asgjë nuk u shtua në databazë."
		resp["errors"] = msgs
		resp["moreErrors"] = max(len(errs)-maxShown, 0)
		writeJSON(w, http.StatusUnprocessableEntity, resp)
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
	resp["fileName"] = header.Filename

	parsed, errs := importer.ParseCSV(file)
	rows := parsed.Rows
	resp["income"] = toImportRows(parsed.Income)
	currencyErrs, err := s.store.CheckImport(rows)
	if err != nil {
		serverError(w, err)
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

	if dry := r.FormValue("dry"); dry != "" && dry != "0" && dry != "false" {
		p := map[string]any{"count": len(rows), "first": rows[0].Date, "last": rows[0].Date}
		byCurrency := map[string]int64{}
		first, last := rows[0].Date, rows[0].Date
		for _, row := range rows {
			first, last = min(first, row.Date), max(last, row.Date)
			code := strings.ToUpper(row.Currency)
			if code == "" {
				code = money.BaseCurrency
			}
			byCurrency[code] += row.AmountCents
		}
		p["first"], p["last"], p["byCurrency"] = first, last, byCurrency
		p["sample"] = toImportRows(rows[:min(len(rows), 15)])
		resp["preview"] = p
		writeJSON(w, http.StatusOK, resp)
		return
	}

	res, err := s.store.Import(currentUser(r).ID, rows)
	if err != nil {
		fail(err)
		return
	}
	if res.NewCategories == nil {
		res.NewCategories = []string{}
	}
	resp["inserted"] = res.Inserted
	resp["newCategories"] = res.NewCategories
	writeJSON(w, http.StatusOK, resp)
}
