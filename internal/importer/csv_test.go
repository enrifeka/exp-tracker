package importer

import (
	"strings"
	"testing"
)

func TestParseCSV(t *testing.T) {
	in := "\xEF\xBB\xBFData;Shuma;Monedha;Kategoria;Përshkrimi\n" +
		"31/03/2024;1.500;;Ushqim;Market\n" +
		"\n" +
		"2024-04-01;12,50;eur;Transport;Taksi\n"
	res, errs := ParseCSV(strings.NewReader(in))
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	rows := res.Rows
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(rows))
	}
	if r := rows[0]; r.Date != "2024-03-31" || r.AmountCents != 150000 || r.Currency != "" || r.Category != "Ushqim" || r.Description != "Market" {
		t.Errorf("row 0 = %+v", r)
	}
	if r := rows[1]; r.Date != "2024-04-01" || r.AmountCents != 1250 || r.Currency != "EUR" || r.Line != 4 {
		t.Errorf("row 1 = %+v", r)
	}
}

func TestParseCSVErrors(t *testing.T) {
	in := "date,amount\nnot-a-date,10\n2024-01-01,abc\n2024-01-02,0\n2024-01-03,5\n"
	res, errs := ParseCSV(strings.NewReader(in))
	if len(errs) != 3 {
		t.Errorf("got %d errors, want 3: %v", len(errs), errs)
	}
	if len(res.Rows) != 1 {
		t.Errorf("got %d rows, want 1", len(res.Rows))
	}
	if _, errs := ParseCSV(strings.NewReader("foo,bar\n1,2\n")); len(errs) != 1 {
		t.Errorf("expected missing-column error, got %v", errs)
	}
}

func TestParseCSVMonefy(t *testing.T) {
	in := "date,account,category,amount,currency,converted amount,currency,description\n" +
		"03/06/2020,Cash,Bills,\"-28,000\",ALL,\"-28,000\",ALL,Qira\n" +
		"16/04/2021,Cash,Salary,\"16,000\",ALL,\"16,000\",ALL,Paga\n" +
		"14/10/2022,Cash,Entertainment,-120,ALL,-120,ALL,Kinema\n"
	res, errs := ParseCSV(strings.NewReader(in))
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if len(res.Rows) != 2 || len(res.Income) != 1 {
		t.Fatalf("got %d expenses, %d income", len(res.Rows), len(res.Income))
	}
	if r := res.Rows[0]; r.Date != "2020-06-03" || r.AmountCents != 2800000 || r.Category != "Bills" || r.Currency != "ALL" {
		t.Errorf("row 0 = %+v", r)
	}
	if r := res.Rows[1]; r.AmountCents != 12000 || r.Description != "Kinema" {
		t.Errorf("row 1 = %+v", r)
	}
	if r := res.Income[0]; r.AmountCents != 1600000 || r.Line != 3 {
		t.Errorf("income = %+v", r)
	}
}
