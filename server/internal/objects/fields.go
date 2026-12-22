package objects

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/formula"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

// DeletedFields are the fields a new definition leaves out, whose values
// saving it would delete.
func DeletedFields(previous, schema meta.ObjectSchema) []meta.FieldDef {
	var gone []meta.FieldDef
	for _, field := range previous.Fields {
		if _, kept := schema.Field(field.APIName); !kept {
			gone = append(gone, field)
		}
	}
	return gone
}

// DeleteField takes one field off an object, with its values in every
// record.
func (a Admin) DeleteField(ctx context.Context, object, field string) (changed map[string]any, err error) {
	found, err := a.Find(ctx, object)
	if err != nil {
		return nil, err
	}
	schema := found.Schema
	if _, ok := schema.Field(field); !ok {
		return nil, noField(object, field)
	}
	schema.Fields = nil
	for _, f := range found.Schema.Fields {
		if f.APIName != field {
			schema.Fields = append(schema.Fields, f)
		}
	}
	return a.Update(ctx, schema)
}

func noField(object, field string) error {
	return api.Fail(http.StatusNotFound, fmt.Sprintf("'%s' is not a field on '%s'", field, object))
}

// RenameField gives a field a new API name. Its values move with it, in
// every record, their history and the change feed, and everything in
// MissionFlow that uses the field follows. What is outside, such as an
// integration, still has the old name.
func (a Admin) RenameField(ctx context.Context, object, from, to string) error {
	return a.together(ctx, func(a Admin) error { return a.renameField(ctx, object, from, to) })
}

func (a Admin) renameField(ctx context.Context, object, from, to string) error {
	found, err := a.Find(ctx, object)
	if err != nil {
		return err
	}
	field, ok := found.Schema.Field(from)
	if !ok {
		return noField(object, from)
	}
	if err := checkAPIName(to, "Field"); err != nil {
		return err
	}
	if formula.ReadsAsWord(to) {
		return api.Fail(http.StatusBadRequest, fmt.Sprintf("'%s' means something else in a formula, so it can't name a field", to))
	}
	if to == from {
		return api.Fail(http.StatusBadRequest, fmt.Sprintf("'%s' already has that name", field.Label))
	}
	if _, taken := found.Schema.Field(to); taken {
		return api.Fail(http.StatusConflict, fmt.Sprintf("This object already has a field named '%s'", to))
	}
	graph, err := a.allDefinitions(ctx)
	if err != nil {
		return err
	}
	// Objects not in use are followed too, so they can come back.
	m := &mentions{object: object, field: from, to: to, graph: graph}
	var renamed meta.ObjectSchema
	after := []meta.ObjectSchema{}
	for _, name := range sortedNames(graph) {
		m.hit = false
		next := m.schema(graph[name])
		if name == object {
			for i := range next.Fields {
				if next.Fields[i].APIName == from {
					next.Fields[i].APIName = to
				}
			}
			renamed, m.hit = next, true
		} else {
			after = append(after, next)
		}
		if m.hit {
			if _, err := a.DB.Write.ExecContext(ctx, `UPDATE object_definitions SET schema = $1, updated_at = $2 WHERE api_name = $3`,
				string(must.Get(json.Marshal(next))), a.DB.Time(time.Now()), name); err != nil {
				return err
			}
		}
	}
	if err := Validate(renamed, nil, after); err != nil {
		return err
	}
	if err := a.follow(ctx, object, from, to, graph); err != nil {
		return err
	}
	move := fieldChange{to: to}
	engine := Encryption{DB: a.DB.Write, Flavor: a.DB.Flavor, Cipher: a.Cipher}
	if field.Encrypted {
		// A sealed value is tied to its field's name.
		move.value = func(_ place, value any) (any, error) {
			opened := a.Cipher.Open(value, object, from)
			if cipher.KeyID(opened) != "" {
				return nil, api.Fail(http.StatusConflict, fmt.Sprintf("'%s' holds a value sealed under a key this server doesn't have", field.Label))
			}
			return a.Cipher.Seal(opened, object, to)
		}
	}
	// Anything an older version left behind under the new name goes.
	if _, err := engine.reshape(ctx, object, map[string]fieldChange{from: move, to: {}}); err != nil {
		return err
	}
	if err := a.moveCounter(ctx, object, from, to); err != nil {
		return err
	}
	if field.Type == meta.TypeRollup {
		if err := records.MoveRollup(ctx, a.DB, object, from, to); err != nil {
			return err
		}
	}
	if !found.IsActive {
		return nil
	}
	return a.afterSave(ctx, renamed)
}

// moveCounter keeps an auto-number counting under its field's new name, or
// forgets it when to is blank.
func (a Admin) moveCounter(ctx context.Context, object, from, to string) error {
	if _, err := a.DB.Write.ExecContext(ctx, `DELETE FROM record_counters WHERE object_api_name = $1 AND field_api_name = $2`, object, to); err != nil {
		return err
	}
	if to == "" {
		_, err := a.DB.Write.ExecContext(ctx, `DELETE FROM record_counters WHERE object_api_name = $1 AND field_api_name = $2`, object, from)
		return err
	}
	_, err := a.DB.Write.ExecContext(ctx, `UPDATE record_counters SET field_api_name = $1 WHERE object_api_name = $2 AND field_api_name = $3`, to, object, from)
	return err
}

// lostColumns takes the columns a repeating section no longer has out of
// its stored rows; nil when it lost none.
func lostColumns(before, after meta.FieldDef) func(place, any) (any, error) {
	kept := map[string]bool{}
	for _, column := range after.Fields {
		kept[column.APIName] = true
	}
	gone := map[string]bool{}
	for _, column := range before.Fields {
		if !kept[column.APIName] {
			gone[column.APIName] = true
		}
	}
	if len(gone) == 0 {
		return nil
	}
	return func(_ place, value any) (any, error) {
		rows, ok := value.([]any)
		if !ok {
			return value, nil
		}
		next := []any{}
		for _, item := range rows {
			row, ok := item.(map[string]any)
			if !ok {
				next = append(next, item)
				continue
			}
			left := map[string]any{}
			for key, v := range row {
				if !gone[key] {
					left[key] = v
				}
			}
			if len(left) > 0 {
				next = append(next, left)
			}
		}
		if len(next) == 0 {
			return nil, nil
		}
		return next, nil
	}
}

// Deletes names everything whose values saving a new definition would
// delete: fields, and columns of repeating sections as section.column.
func Deletes(previous, schema meta.ObjectSchema) []string {
	var names []string
	for _, field := range previous.Fields {
		next, kept := schema.Field(field.APIName)
		if !kept {
			names = append(names, field.APIName)
			continue
		}
		if field.Type != meta.TypeRepeat || next.Type != meta.TypeRepeat {
			continue
		}
		for _, column := range field.Fields {
			if !slices.ContainsFunc(next.Fields, func(f meta.FieldDef) bool { return f.APIName == column.APIName }) {
				names = append(names, field.APIName+"."+column.APIName)
			}
		}
	}
	return names
}
