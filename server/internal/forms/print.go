package forms

import (
	"github.com/clutchlabsapp/mission-flow/server/internal/document"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// Content is an entry as a printout shows it: each section's questions and
// answers, a repeating question as a table of its rows. A question that
// can be hidden is left out when it has no answer, since the person likely
// never saw it. Data must already be opened (see OpenAnswers); labels names
// the records lookup answers point at, by id.
func (f Form) Content(e Entry, labels map[string]string) document.Content {
	d := f.Definition
	c := document.Content{
		Title:    d.Title,
		Subtitle: "Submitted " + e.SubmittedAt.UTC().Format("2 January 2006, 15:04 UTC") + " · " + e.Status,
	}
	if c.Title == "" {
		c.Title = f.Name
	}
	for _, s := range d.Sections {
		section := document.Section{}
		if s.Label != nil {
			section.Title = *s.Label
		}
		for _, q := range s.Fields {
			value := e.Data[q.APIName]
			if q.Type != meta.TypeRepeat && meta.IsBlank(value) && (q.Hidden || q.HiddenWhen != nil) {
				continue
			}
			field := document.Field{Key: q.APIName, Label: q.Label}
			if q.Type == meta.TypeRepeat {
				field.Table = rowsTable(q, value, labels)
				if len(field.Table.Rows) == 0 && (q.Hidden || q.HiddenWhen != nil) {
					continue
				}
			} else {
				field.Value = document.Shown(q.FieldDef, value, labels)
			}
			section.Fields = append(section.Fields, field)
		}
		c.Sections = append(c.Sections, section)
	}
	return c
}

func rowsTable(q Question, value any, labels map[string]string) *document.Table {
	t := &document.Table{Rows: [][]string{}}
	for _, column := range q.Fields {
		t.Columns = append(t.Columns, column.Label)
	}
	rows, _ := value.([]any)
	for _, item := range rows {
		row, _ := item.(map[string]any)
		cells := make([]string, len(q.Fields))
		for i, column := range q.Fields {
			cells[i] = document.Shown(column.FieldDef, row[column.APIName], labels)
		}
		t.Rows = append(t.Rows, cells)
	}
	return t
}
