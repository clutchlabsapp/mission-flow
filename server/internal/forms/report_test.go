package forms

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

// orders is a bakery's weekly orders: who ordered, and a row per product.
func orders(t *testing.T) (Definition, []Entry) {
	t.Helper()
	var definition Definition
	err := json.Unmarshal([]byte(`{"title":"Weekly order","statuses":["New","Baked"],"sections":[{"fields":[
		{"apiName":"customer","label":"Customer","type":"text"},
		{"apiName":"rush","label":"Rush","type":"checkbox"},
		{"apiName":"lines","label":"Lines","type":"repeat","fields":[
			{"apiName":"product","label":"Product","type":"text"},
			{"apiName":"mon","label":"Monday","type":"number"}]},
		{"apiName":"loaves","label":"Loaves","type":"formula","formula":"SUM(lines.mon)","formulaReturnType":"number"}]}]}`), &definition)
	if err != nil {
		t.Fatal(err)
	}
	Normalize(&definition)
	day := func(d int) time.Time { return time.Date(2026, 12, d, 9, 0, 0, 0, time.UTC) }
	row := func(product string, mon float64) map[string]any {
		return map[string]any{"product": product, "mon": mon}
	}
	// Newest first, as AllEntries reads them.
	entries := []Entry{
		{ID: "C", Status: "New", SubmittedAt: day(3), Data: meta.Data{"customer": "Cafe", "loaves": 0.0}},
		{ID: "B", Status: "Baked", SubmittedAt: day(2), Data: meta.Data{"customer": "Bistro", "rush": true, "loaves": 5.0,
			"lines": []any{row("Rye", 5)}}},
		{ID: "A", Status: "New", SubmittedAt: day(1), Data: meta.Data{"customer": "Alma", "loaves": 6.0,
			"lines": []any{row("Rye", 4), row("Bagel", 2)}}},
	}
	return definition, entries
}

func report(t *testing.T, view meta.ViewDef) (records.Page, *records.Summary) {
	t.Helper()
	definition, entries := orders(t)
	page, summary, err := Report(definition, entries, view, "", nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	return page, summary
}

func ids(page records.Page) string {
	var out []string
	for _, r := range page.Records {
		out = append(out, r.ID)
	}
	return strings.Join(out, " ")
}

func perRow(columns ...string) meta.ViewDef {
	view := meta.NewViewDef("", columns)
	view.Form = &meta.ViewForm{ID: "F", Rows: "lines"}
	return view
}

func TestAReportHasALinePerEntryOrPerRow(t *testing.T) {
	definition, _ := orders(t)
	fields, err := definition.ReportFields("lines")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range fields {
		names = append(names, f.APIName+":"+string(f.Type))
	}
	if got := strings.Join(names, " "); got != "status:picklist submittedAt:datetime customer:text rush:checkbox lines.product:text lines.mon:number loaves:number" {
		t.Errorf("fields: %s", got)
	}

	page, _ := report(t, perRow("customer", "lines.product"))
	// Newest first; an entry's rows stay in order; one with no rows still shows.
	if got := ids(page); got != "C B-1 A-1 A-2" {
		t.Errorf("lines: %s", got)
	}
	if page.Records[3].Data["customer"] != "Alma" || page.Records[3].Data["lines.product"] != "Bagel" || page.Records[3].Data["status"] != "New" {
		t.Errorf("a row's line: %v", page.Records[3].Data)
	}

	view := meta.NewViewDef("", []string{"customer"})
	view.Form = &meta.ViewForm{ID: "F"}
	if page, _ := report(t, view); ids(page) != "C B A" {
		t.Errorf("per entry: %s", ids(page))
	}
}

func TestAReportFiltersSortsAndSearchesItsLines(t *testing.T) {
	view := perRow("customer")
	view.Filters = []meta.ViewFilter{
		{Field: "lines.product", Op: meta.OpEq, Value: "Rye"},
		{Field: "status", Op: meta.OpEq, Value: "Baked"},
		{Field: "rush", Op: meta.OpEq, Value: false},
	}
	logic := "1 AND (2 OR 3)"
	view.FilterLogic = &logic
	view.Sorts = []meta.ViewSort{{Field: "lines.mon", Direction: meta.Asc}}
	if page, _ := report(t, view); ids(page) != "A-1 B-1" {
		t.Errorf("filtered: %s", ids(page))
	}

	view = perRow("customer")
	view.Sorts = []meta.ViewSort{{Field: "lines.mon", Direction: meta.Desc}}
	// Blank last, whichever way.
	if page, _ := report(t, view); ids(page) != "B-1 A-1 A-2 C" {
		t.Errorf("sorted: %s", ids(page))
	}

	definition, entries := orders(t)
	page, _, err := Report(definition, entries, perRow("customer"), "bag", nil, 1)
	if err != nil || ids(page) != "A-2" {
		t.Errorf("searched: %s %v", ids(page), err)
	}
	when := []meta.ViewFilter{{Field: "submittedAt", Op: meta.OpGte, Value: "2026-12-02"}}
	view = perRow("customer")
	view.Filters = when
	if page, _ := report(t, view); ids(page) != "C B-1" {
		t.Errorf("by date: %s", ids(page))
	}
}

func TestAReportTotalsRowsByProduct(t *testing.T) {
	view := perRow("customer", "lines.mon")
	view.SummarizeBy = []string{"lines.product"}
	monday := "lines.mon"
	view.Aggregates = []meta.ViewAggregate{{Function: meta.AggSum, Field: &monday}, {Function: meta.AggCount}}
	page, summary := report(t, view)
	got := []string{}
	for _, g := range summary.Groups {
		key := "(blank)"
		if g.Keys[0] != nil {
			key = *g.Keys[0]
		}
		sum := "-"
		if v := g.Values["sum:lines.mon"]; v != nil {
			sum = meta.FormatNumber(*v)
		}
		got = append(got, key+"="+sum+"/"+meta.FormatNumber(float64(g.Count))+"/"+meta.FormatNumber(float64(len(g.Records))))
	}
	if strings.Join(got, " ") != "Bagel=2/1/1 Rye=9/2/2 (blank)=-/1/1" {
		t.Errorf("groups: %v", got)
	}
	if *summary.Total.Values["sum:lines.mon"] != 11 || summary.Total.Count != 4 || page.Total != 4 {
		t.Errorf("total: %+v", summary.Total)
	}

	view.ShowRows = false
	if page, summary := report(t, view); len(page.Records) != 0 || len(summary.Groups[0].Records) != 0 {
		t.Errorf("groups only kept rows: %d", len(page.Records))
	}
	// Totals without grouping: every line, and one totals row.
	view.SummarizeBy, view.ShowRows = nil, true
	page, summary = report(t, view)
	if len(page.Records) != 4 || len(summary.Groups) != 0 || *summary.Total.Values["sum:lines.mon"] != 11 {
		t.Errorf("plain totals: %d lines, %+v", len(page.Records), summary)
	}
}

func TestAReportRefusesWhatTheFormCannotAnswer(t *testing.T) {
	definition, entries := orders(t)
	for want, view := range map[string]meta.ViewDef{
		"Unknown column 'nope'": perRow("nope"),
		"is not a repeating question": func() meta.ViewDef {
			v := perRow("customer")
			v.Form.Rows = "customer"
			return v
		}(),
		"show a line per row of it instead": func() meta.ViewDef {
			v := perRow("customer")
			v.Form.Rows = ""
			v.Filters = []meta.ViewFilter{{Field: "lines", Op: meta.OpNotNull}}
			return v
		}(),
		"needs a number field": func() meta.ViewDef {
			v := perRow("customer")
			customer := "customer"
			v.SummarizeBy = []string{"status"}
			v.Aggregates = []meta.ViewAggregate{{Function: meta.AggSum, Field: &customer}}
			return v
		}(),
		"references filter 2": func() meta.ViewDef {
			v := perRow("customer")
			logic := "1 OR 2"
			v.Filters = []meta.ViewFilter{{Field: "rush", Op: meta.OpEq, Value: true}}
			v.FilterLogic = &logic
			return v
		}(),
	} {
		if _, _, err := Report(definition, entries, view, "", nil, 1); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want %q, got %v", want, err)
		}
	}
}
