package forms

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

// A view can read a form's entries as it reads an object's records: the
// same columns, filters, sorts and summaries. Each entry is a line; or,
// with a repeating question chosen, each of its rows is, the entry's
// answers beside the row's own as rows.field, so a bakery can total
// loaves by product across every order. An entry with no rows still has
// one line, its row fields blank.
//
// Entries keep their rows and encrypted answers inside one JSON value, so
// the view is worked out here rather than in SQL, over every entry of the
// form, up to MaxReportEntries.

// MaxReportEntries is how many entries a view of a form reads.
const MaxReportEntries = 50000

// Fields every entry has, beside the questions.
const (
	ReportStatus    = "status"
	ReportSubmitted = "submittedAt"
)

// ReportFields is every field a view of the form's entries can use: the
// entry's status and when it was sent, each question, and with rows, each
// field of that repeating question's rows as rows.field. Calculations are
// plain fields of their kind here, since the entry keeps their results.
func (d Definition) ReportFields(rows string) ([]meta.FieldDef, error) {
	statuses := make([]meta.PicklistValue, len(d.Statuses))
	for i, status := range d.Statuses {
		statuses[i] = meta.PicklistValue{Value: status, Label: status, Active: true}
	}
	fields := []meta.FieldDef{
		{APIName: ReportStatus, Label: "Status", Type: meta.TypePicklist, PicklistValues: statuses},
		{APIName: ReportSubmitted, Label: "Submitted", Type: meta.TypeDatetime},
	}
	found := rows == ""
	for _, q := range d.Questions() {
		if q.Type != meta.TypeRepeat {
			fields = append(fields, reportField(q.FieldDef, q.APIName, q.Label))
			continue
		}
		if q.APIName != rows {
			fields = append(fields, reportField(q.Def(), q.APIName, q.Label))
			continue
		}
		found = true
		for _, column := range q.Fields {
			fields = append(fields, reportField(column.FieldDef, q.APIName+"."+column.APIName, q.Label+" › "+column.Label))
		}
	}
	if !found {
		return nil, api.Fail(http.StatusBadRequest, fmt.Sprintf("'%s' is not a repeating question on this form", rows))
	}
	return fields, nil
}

// reportField is a question as a view reads it: its answer is stored, so
// a calculation is a field of the kind it gives, and nothing about filling
// it in carries over.
func reportField(field meta.FieldDef, name, label string) meta.FieldDef {
	out := meta.FieldDef{APIName: name, Label: label, Type: field.Type, ReferenceTo: field.ReferenceTo,
		PicklistValues: field.PicklistValues, Scale: field.Scale, Fields: field.Fields}
	if IsCalculated(field) {
		out.Type = meta.TypeNumber
		if field.FormulaReturnType != nil {
			out.Type = *field.FormulaReturnType
		}
	}
	return out
}

// Report answers a view of the form's entries, given newest first with
// their encrypted answers opened: one page of its lines, and its groups
// when summarized. search narrows it as typed on a list screen; sort, when
// set, reorders it as a clicked header does.
func Report(definition Definition, entries []Entry, view meta.ViewDef, search string, sort *meta.ViewSort, page int) (records.Page, *records.Summary, error) {
	rows := ""
	if view.Form != nil {
		rows = view.Form.Rows
	}
	fields, err := definition.ReportFields(rows)
	if err != nil {
		return records.Page{}, nil, err
	}
	schema := meta.ObjectSchema{Fields: fields}
	if err := CheckReport(view, schema); err != nil {
		return records.Page{}, nil, err
	}
	all := lines(definition, entries, rows)
	var kept []records.Record
	for _, line := range all {
		ok, err := passes(line, view, schema, search)
		if err != nil {
			return records.Page{}, nil, err
		}
		if ok {
			kept = append(kept, line)
		}
	}
	sorts := view.Sorts
	if sort != nil {
		sorts = []meta.ViewSort{*sort}
	}
	if len(sorts) == 0 {
		sorts = []meta.ViewSort{{Field: ReportSubmitted, Direction: meta.Desc}}
	}
	records.SortLines(kept, sorts, schema)

	size := min(max(view.RowLimit, 1), records.MaxPageSize)
	page = max(page, 1)
	out := records.Page{Records: []records.Record{}, Total: len(kept), Page: page, PageSize: size}
	if !view.IsSummarized() || view.ShowRows {
		start := min((page-1)*size, len(kept))
		out.Records = kept[start:min(start+size, len(kept))]
	}
	if !view.HasTotals() {
		return out, nil, nil
	}
	summary := records.Summarize(kept, view, schema)
	if view.IsSummarized() && view.ShowRows {
		summary.Groups = records.Bucket(out.Records, summary.Groups, view, schema)
	}
	return out, &summary, nil
}

// CheckReport refuses a view the form's fields cannot answer.
func CheckReport(view meta.ViewDef, schema meta.ObjectSchema) error {
	known := func(name, what string) (meta.FieldDef, error) {
		field, ok := schema.Field(name)
		if !ok {
			return field, api.Fail(http.StatusBadRequest, fmt.Sprintf("Unknown %s '%s'", what, name))
		}
		return field, nil
	}
	comparable := func(name, verb string) (meta.FieldDef, error) {
		field, err := known(name, "field")
		if err == nil && field.Type == meta.TypeRepeat {
			err = api.Fail(http.StatusBadRequest, fmt.Sprintf(
				"'%s' is a repeating section, so it cannot be used to %s; show a line per row of it instead", field.Label, verb))
		}
		return field, err
	}
	for _, column := range view.Columns {
		if _, err := known(column, "column"); err != nil {
			return err
		}
	}
	for _, filter := range view.Filters {
		field, err := comparable(filter.Field, "filter")
		if err != nil {
			return err
		}
		if filter.Op.IsRelativeDate() {
			if err := records.CheckDateFilter(filter, field, false); err != nil {
				return err
			}
		}
	}
	for _, sort := range view.Sorts {
		if _, err := comparable(sort.Field, "sort"); err != nil {
			return err
		}
	}
	if view.FilterLogic != nil {
		if err := records.CheckLogic(len(view.Filters), *view.FilterLogic); err != nil {
			return err
		}
	}
	if len(view.SummarizeBy) > meta.MaximumGroupings {
		return api.Fail(http.StatusBadRequest, fmt.Sprintf("A view can be summarized by at most %d fields", meta.MaximumGroupings))
	}
	for _, name := range view.SummarizeBy {
		field, err := comparable(name, "summarize by")
		if err != nil {
			return err
		}
		if field.Type == meta.TypeMultipicklist {
			return api.Fail(http.StatusBadRequest, fmt.Sprintf("'%s' holds several values, so it cannot be used to summarize by", field.Label))
		}
	}
	for _, aggregate := range view.Aggregates {
		name := strings.ToUpper(string(aggregate.Function))
		if aggregate.Field == nil {
			if aggregate.Function != meta.AggCount {
				return api.Fail(http.StatusBadRequest, name+" needs a field")
			}
			continue
		}
		field, err := comparable(*aggregate.Field, "total")
		if err != nil {
			return err
		}
		if aggregate.Function != meta.AggCount && !isNumber(field.Type) {
			return api.Fail(http.StatusBadRequest, fmt.Sprintf("%s needs a number field, and '%s' is not one", name, field.Label))
		}
	}
	return nil
}

func isNumber(t meta.FieldType) bool {
	return t == meta.TypeNumber || t == meta.TypeCurrency || t == meta.TypePercent
}

// lines is the view's lines, in the entries' order: one per entry, or one
// per row of rows.
func lines(definition Definition, entries []Entry, rows string) []records.Record {
	var columns []Column
	if q, ok := definition.Question(rows); ok {
		columns = q.Fields
	}
	var out []records.Record
	for _, e := range entries {
		data := meta.Data{ReportStatus: e.Status, ReportSubmitted: e.SubmittedAt.UTC().Format(meta.DateTimeLayout)}
		for _, q := range definition.Questions() {
			if q.APIName != rows {
				data[q.APIName] = e.Data[q.APIName]
			}
		}
		line := func(id string, row map[string]any) records.Record {
			values := make(meta.Data, len(data)+len(columns))
			for name, value := range data {
				values[name] = value
			}
			for _, column := range columns {
				values[rows+"."+column.APIName] = row[column.APIName]
			}
			return records.Record{ID: id, Data: values, References: map[string]records.Ref{}}
		}
		list, _ := e.Data[rows].([]any)
		if rows == "" || len(list) == 0 {
			out = append(out, line(e.ID, nil))
			continue
		}
		for i, item := range list {
			row, _ := item.(map[string]any)
			out = append(out, line(e.ID+"-"+strconv.Itoa(i+1), row))
		}
	}
	return out
}

// passes is whether the line passes the view's filters, by its logic, and
// has the search term in a text field.
func passes(line records.Record, view meta.ViewDef, schema meta.ObjectSchema, search string) (bool, error) {
	results := make([]bool, len(view.Filters))
	for i, filter := range view.Filters {
		field, _ := schema.Field(filter.Field)
		ok, err := records.MatchFilter(filter, line.Data[filter.Field], field)
		if err != nil {
			return false, err
		}
		results[i] = ok
	}
	logic := ""
	if view.FilterLogic != nil {
		logic = *view.FilterLogic
	}
	ok, err := records.MatchFilters(results, logic)
	if err != nil || !ok {
		return false, err
	}
	term := strings.ToLower(strings.TrimSpace(search))
	if term == "" {
		return true, nil
	}
	for _, field := range schema.Fields {
		if searchable(field.Type) && strings.Contains(strings.ToLower(meta.DisplayString(line.Data[field.APIName])), term) {
			return true, nil
		}
	}
	return false, nil
}

func searchable(t meta.FieldType) bool {
	switch t {
	case meta.TypeText, meta.TypeTextarea, meta.TypeEmail, meta.TypePhone, meta.TypeURL, meta.TypePicklist:
		return true
	}
	return false
}
