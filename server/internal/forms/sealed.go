package forms

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
)

// A question or row field can be encrypted, as an object's field can: its
// answers are sealed before an entry is stored, in the entry and in the
// change feed, and opened only as an administrator reads them. The form
// itself works with plain answers, so rules, calculations and lookups read
// them as usual. Each sealed answer is bound to its form and field, so it
// will not open anywhere else.

// checkEncrypted allows encryption only on the text-like kinds of answer.
func checkEncrypted(questions []Question) error {
	for _, q := range questions {
		if q.Encrypted && !meta.EncryptableTypes[q.Type] {
			return fail("'%s' cannot be encrypted: only short answers, paragraphs, emails, phone numbers and web addresses can be", q.Label)
		}
		for _, column := range q.Fields {
			if column.Encrypted && !meta.EncryptableTypes[column.Type] {
				return fail("'%s' in '%s' cannot be encrypted: only short answers, paragraphs, emails, phone numbers and web addresses can be",
					column.Label, q.Label)
			}
		}
	}
	return nil
}

// Encrypted is every encrypted question's name, and each encrypted row
// field's as rows.field.
func (d Definition) Encrypted() []string {
	var names []string
	for _, q := range d.Questions() {
		if q.Encrypted {
			names = append(names, q.APIName)
		}
		for _, column := range q.Fields {
			if column.Encrypted {
				names = append(names, q.APIName+"."+column.APIName)
			}
		}
	}
	return names
}

// EncryptedLabels names the encrypted fields for messages, such as the
// startup check's.
func (d Definition) EncryptedLabels() []meta.FieldDef {
	var fields []meta.FieldDef
	for _, q := range d.Questions() {
		if q.Encrypted {
			fields = append(fields, meta.FieldDef{APIName: q.APIName, Label: q.Label, Encrypted: true})
		}
		for _, column := range q.Fields {
			if column.Encrypted {
				fields = append(fields, meta.FieldDef{APIName: q.APIName + "." + column.APIName, Label: q.Label + " › " + column.Label, Encrypted: true})
			}
		}
	}
	return fields
}

// KeySchema describes the form's encrypted fields as an object's, for the
// key checks.
func (f Form) KeySchema() meta.ObjectSchema {
	return meta.ObjectSchema{APIName: sealedAs(f.ID), Label: f.Name, Fields: f.Definition.EncryptedLabels()}
}

// KeySchemas are the KeySchema of every form with encrypted fields.
func KeySchemas(ctx context.Context, d *db.DB) ([]meta.ObjectSchema, error) {
	all, err := List(ctx, d)
	var schemas []meta.ObjectSchema
	for _, f := range all {
		if schema := f.KeySchema(); len(schema.Fields) > 0 {
			schemas = append(schemas, schema)
		}
	}
	return schemas, err
}

// Toggled are the fields switched to encrypted, and back, between two
// versions of a form.
func Toggled(previous, next Definition) (encrypt, decrypt []string) {
	before, after := previous.Encrypted(), next.Encrypted()
	return missing(after, before), missing(before, after)
}

func missing(names, from []string) []string {
	var out []string
	for _, name := range names {
		if !slices.Contains(from, name) {
			out = append(out, name)
		}
	}
	return out
}

// sealedAs is what a form's sealed answers are bound to.
func sealedAs(formID string) string { return "form:" + formID }

// rewrite applies fn to each answer named in names, in a copy of the
// answers; touched says whether any changed.
func rewrite(data map[string]any, names []string, fn func(value any, name string) (any, error)) (map[string]any, bool, error) {
	out := make(map[string]any, len(data))
	for key, value := range data {
		out[key] = value
	}
	touched := false
	apply := func(value any, name string) (any, error) {
		next, err := fn(value, name)
		if err == nil && !reflect.DeepEqual(next, value) {
			touched = true
		}
		return next, err
	}
	for _, name := range names {
		question, column, inRow := strings.Cut(name, ".")
		if !inRow {
			if value, ok := out[question]; ok {
				next, err := apply(value, name)
				if err != nil {
					return nil, false, err
				}
				out[question] = next
			}
			continue
		}
		rows, ok := out[question].([]any)
		if !ok {
			continue
		}
		copied := make([]any, len(rows))
		for i, item := range rows {
			row, isRow := item.(map[string]any)
			if !isRow {
				copied[i] = item
				continue
			}
			next := make(map[string]any, len(row))
			for key, value := range row {
				next[key] = value
			}
			if value, ok := row[column]; ok {
				sealed, err := apply(value, name)
				if err != nil {
					return nil, false, err
				}
				next[column] = sealed
			}
			copied[i] = next
		}
		out[question] = copied
	}
	return out, touched, nil
}

// SealAnswers seals a form's encrypted answers before they are stored.
func SealAnswers(c *cipher.Cipher, form Form, data meta.Data) (meta.Data, error) {
	names := form.Definition.Encrypted()
	if len(names) == 0 {
		return data, nil
	}
	sealed, _, err := rewrite(data, names, func(value any, name string) (any, error) {
		return c.Seal(value, sealedAs(form.ID), name)
	})
	return sealed, err
}

// OpenAnswers opens a form's encrypted answers as they are read. Any that
// will not open are left sealed rather than lost.
func OpenAnswers(c *cipher.Cipher, form Form, data meta.Data) meta.Data {
	names := form.Definition.Encrypted()
	if len(names) == 0 {
		return data
	}
	opened, _, _ := rewrite(data, names, func(value any, name string) (any, error) {
		return c.Open(value, sealedAs(form.ID), name), nil
	})
	return opened
}

// OpenEvent opens the answers in a change-feed copy of an entry.
func OpenEvent(c *cipher.Cipher, form Form, event meta.Data) meta.Data {
	answers, ok := event["answers"].(map[string]any)
	if !ok {
		return event
	}
	out := maps.Clone(event)
	out["answers"] = map[string]any(OpenAnswers(c, form, answers))
	return out
}

// Reseal rewrites a form's stored entries, and the change feed's copies of
// them, when fields are switched to encrypted or back; give it the
// transaction the form is saved on, so the two always agree. It returns how
// many stored rows changed.
func Reseal(ctx context.Context, tx *db.Tx, d *db.DB, c *cipher.Cipher, formID string, encrypt, decrypt []string) (int, error) {
	return restore(ctx, tx, d, formID, func(data map[string]any) (map[string]any, bool, error) {
		opened, openedTouched, err := rewrite(data, decrypt, func(value any, name string) (any, error) {
			return c.Open(value, sealedAs(formID), name), nil
		})
		must.Do(err) // opening never fails: what no key opens stays as it is
		sealed, sealedTouched, err := rewrite(opened, encrypt, func(value any, name string) (any, error) {
			return c.Seal(value, sealedAs(formID), name)
		})
		return sealed, openedTouched || sealedTouched, err
	})
}

// Rekey moves every answer sealed under the previous key onto the current
// one. An answer no loaded key opens is left as it is.
func Rekey(ctx context.Context, tx *db.Tx, d *db.DB, c *cipher.Cipher, all []Form) (int, error) {
	changed := 0
	for _, form := range all {
		names := form.Definition.Encrypted()
		if len(names) == 0 {
			continue
		}
		n, err := restore(ctx, tx, d, form.ID, func(data map[string]any) (map[string]any, bool, error) {
			return rewrite(data, names, func(value any, name string) (any, error) {
				if cipher.KeyID(value) == "" || c.IsCurrent(value) {
					return value, nil
				}
				opened := c.Open(value, sealedAs(form.ID), name)
				if cipher.KeyID(opened) != "" {
					return value, nil
				}
				return c.Seal(opened, sealedAs(form.ID), name)
			})
		})
		if err != nil {
			return changed, err
		}
		changed += n
	}
	return changed, nil
}

// restore runs fn over the answers of each of the form's entries and each
// change-feed copy of them, writing back the ones it changes. Rows are read
// in full first: an engine may not take a write while a read on the same
// transaction is open.
func restore(ctx context.Context, tx *db.Tx, d *db.DB, formID string, fn func(map[string]any) (map[string]any, bool, error)) (int, error) {
	type stored struct {
		id   any
		data []byte
	}
	read := func(query string, args ...any) ([]stored, error) {
		rows, err := tx.QueryContext(ctx, query, args...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		var all []stored
		for rows.Next() {
			var s stored
			var id db.NullID
			var number int64
			var data []byte
			if query == entryRows {
				if err := rows.Scan(&id, &data); err != nil {
					return nil, err
				}
				s.id = d.ID(id.ID)
			} else {
				if err := rows.Scan(&number, &data); err != nil {
					return nil, err
				}
				s.id = number
			}
			s.data = data
			all = append(all, s)
		}
		return all, rows.Err()
	}
	changed := 0
	entries, err := read(entryRows, d.ID(formID))
	if err != nil {
		return 0, err
	}
	for _, e := range entries {
		var data map[string]any
		// Answers that can't be read stop the work: carrying on would leave
		// them under a key about to be thrown away.
		if err := json.Unmarshal(e.data, &data); err != nil {
			return changed, fmt.Errorf("the answers of an entry can't be read: %w", err)
		}
		next, touched, err := fn(data)
		if err != nil {
			return changed, err
		}
		if !touched {
			continue
		}
		encoded := must.Get(json.Marshal(next))
		if _, err := tx.ExecContext(ctx, `UPDATE form_entries SET data = $1 WHERE id = $2`, string(encoded), e.id); err != nil {
			return changed, err
		}
		changed++
	}
	events, err := read(eventRows, EventObject)
	if err != nil {
		return changed, err
	}
	for _, e := range events {
		var event map[string]any
		if err := json.Unmarshal(e.data, &event); err != nil {
			return changed, fmt.Errorf("the change feed's event %v can't be read: %w", e.id, err)
		}
		if event["formId"] != formID {
			continue
		}
		answers, _ := event["answers"].(map[string]any)
		if answers == nil {
			continue
		}
		next, touched, err := fn(answers)
		if err != nil {
			return changed, err
		}
		if !touched {
			continue
		}
		event["answers"] = next
		encoded := must.Get(json.Marshal(event))
		if _, err := tx.ExecContext(ctx, `UPDATE events SET data = $1 WHERE id = $2`, string(encoded), e.id); err != nil {
			return changed, err
		}
		changed++
	}
	return changed, nil
}

const (
	entryRows = `SELECT id, data FROM form_entries WHERE form_id = $1`
	eventRows = `SELECT id, data FROM events WHERE object_api_name = $1`
)
