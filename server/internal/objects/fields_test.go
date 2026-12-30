package objects

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// wired is two objects, and one of everything that can name the gift's
// field "worth": formulas, rules, roll-ups, views, layouts, a form, a
// dashboard and a profile.
func wired(t *testing.T) (Admin, *db.DB, map[string]meta.ObjectSchema) {
	t.Helper()
	ctx := context.Background()
	d := migrated(t)
	a := Admin{DB: d, Cipher: testKey, Log: quiet}
	group := store.Group{Name: "Team", Users: []string{adminID}}
	if err := store.SaveGroup(ctx, d, &group); err != nil {
		t.Fatal(err)
	}
	person := meta.ObjectSchema{APIName: "person", Label: "Person", LabelPlural: "People", NameField: "name", SharingModel: meta.SharingPublicRead,
		Fields: []meta.FieldDef{{APIName: "name", Label: "Name", Type: meta.TypeText}}}
	gift := meta.ObjectSchema{APIName: "gift", Label: "Gift", LabelPlural: "Gifts", NameField: "name", SharingModel: meta.SharingPublicRead,
		Fields: []meta.FieldDef{{APIName: "name", Label: "Name", Type: meta.TypeText},
			{APIName: "worth", Label: "Worth", Type: meta.TypeCurrency, Indexed: true},
			{APIName: "note", Label: "Note", Type: meta.TypeText},
			{APIName: "day", Label: "Day", Type: meta.TypeDate},
			{APIName: "giver", Label: "Giver", Type: meta.TypeReference, ReferenceTo: ptr("person")},
			{APIName: "double", Label: "Double", Type: meta.TypeFormula, Formula: ptr("worth * 2 + LEN('worth')")}},
		ValidationRules: []meta.ValidationRule{{APIName: "positive", Label: "Positive", Condition: "worth < 0", ErrorMessage: "No", ErrorField: ptr("worth"), Active: true}},
		AccessRules: []meta.AccessRule{{APIName: "big", Label: "Big ones", Groups: []string{group.ID}, Access: meta.AccessRead, Active: true,
			Filters: []meta.ViewFilter{{Field: "worth", Op: meta.OpGt, Value: 100.0}}}}}
	thanks := meta.ObjectSchema{APIName: "thanks", Label: "Thanks", LabelPlural: "Thanks", NameField: "name", SharingModel: meta.SharingPublicRead,
		Fields: []meta.FieldDef{{APIName: "name", Label: "Name", Type: meta.TypeText},
			{APIName: "worth", Label: "A field of the same name", Type: meta.TypeText},
			{APIName: "gift", Label: "Gift", Type: meta.TypeReference, ReferenceTo: ptr("gift")},
			{APIName: "size", Label: "Size", Type: meta.TypeFormula, Formula: ptr("gift.worth & worth")}}}
	for _, s := range []meta.ObjectSchema{person, gift, thanks} {
		if err := a.Create(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	person.Fields = append(person.Fields, meta.FieldDef{APIName: "given", Label: "Given", Type: meta.TypeRollup,
		Rollup: &meta.RollupDef{Object: "gift", Via: "giver", Function: meta.AggSum, Field: ptr("worth"), Filters: []meta.ViewFilter{{Field: "worth", Op: meta.OpGt, Value: 1.0}}}})
	if _, err := a.Update(ctx, person); err != nil {
		t.Fatal(err)
	}
	view := func(object, name string, def meta.ViewDef) *store.SavedView {
		def.ObjectAPIName, def.RowLimit = object, 100
		v := &store.SavedView{Name: name, Definition: def, Visibility: store.ViewShared}
		if err := store.SaveView(ctx, d, v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	totals := view("gift", "Totals", meta.ViewDef{Columns: []string{"name", "worth"}, Filters: []meta.ViewFilter{{Field: "worth", Op: meta.OpNotNull}},
		Sorts: []meta.ViewSort{{Field: "worth", Direction: meta.Asc}}, SummarizeBy: []string{"day"}, Aggregates: []meta.ViewAggregate{{Function: meta.AggSum, Field: ptr("worth")}}})
	view("thanks", "Shows it", meta.ViewDef{Columns: []string{"gift.worth", "worth"}})
	if err := store.SaveLayout(ctx, d, "gift", "Gift", meta.LayoutDef{ListViewColumns: []string{"worth", "name"},
		Sections: []meta.LayoutSection{{Label: "All", Columns: 2, Fields: []meta.LayoutFieldRef{{FieldAPIName: "name"}, {FieldAPIName: "worth", Required: true}}}}}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveLayout(ctx, d, "person", "Person", meta.LayoutDef{Sections: []meta.LayoutSection{},
		RelatedLists: []meta.RelatedList{{Label: "Gifts", ChildObject: "gift", ViaField: "giver", Columns: []string{"name", "worth"}, RowLimit: 5}}}); err != nil {
		t.Fatal(err)
	}
	board := store.Dashboard{Name: "Board", Visibility: store.ViewShared, Tiles: []store.Tile{{ID: db.NewID(), ViewID: totals.ID, Kind: store.TileMetric, Measure: "sum:worth", Width: 1}}}
	if err := store.SaveDashboard(ctx, d, &board); err != nil {
		t.Fatal(err)
	}
	profile := store.Profile{Name: "Helpers", Permissions: meta.PermissionSet{Objects: map[string]meta.ObjectPermission{},
		Fields: map[string]meta.FieldAccess{"gift.worth": meta.FieldHidden, "thanks.worth": meta.FieldHidden}}}
	if err := store.SaveProfile(ctx, d, &profile); err != nil {
		t.Fatal(err)
	}
	const form = `{"title": "F", "sections": [{"fields": [
		{"apiName": "worth", "label": "W", "type": "number"},
		{"apiName": "gift", "label": "G", "type": "reference", "referenceTo": "gift", "lookup": {"filters": [{"field": "worth", "op": "gt", "answer": "$Form.worth"}], "show": ["name", "worth"], "expose": ["worth"]}},
		{"apiName": "sum", "label": "S", "type": "formula", "formula": "gift.worth + worth + SUM(rows.worth) + SUM(rows.present.worth)", "hiddenWhen": "gift.worth > 5"},
		{"apiName": "rows", "label": "R", "type": "repeat", "fields": [
			{"apiName": "worth", "label": "W", "type": "number"},
			{"apiName": "present", "label": "P", "type": "reference", "referenceTo": "gift", "lookup": {"expose": ["worth"]}},
			{"apiName": "line", "label": "L", "type": "formula", "formula": "present.worth * worth + gift.worth"}]}]}], "statuses": ["New"]}`
	if _, err := d.Write.Exec(`INSERT INTO forms (id, name, slug, definition, is_active) VALUES ($1, 'Pledge', 'pledge', $2, $3)`, d.ID(db.NewID()), form, true); err != nil {
		t.Fatal(err)
	}
	return a, d, map[string]meta.ObjectSchema{"person": person, "gift": gift, "thanks": thanks}
}

func TestRenamingAFieldFollowsItEverywhere(t *testing.T) {
	ctx := context.Background()
	a, d, schemas := wired(t)
	s := &records.Service{DB: d, Cipher: testKey, Caller: &auth.Context{UserID: adminID, IsAdmin: true}}
	made, err := s.Create(ctx, schemas["gift"], meta.Data{"name": "Bike", "worth": 50.0}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Update(ctx, schemas["gift"], made.ID, meta.Data{"worth": 60.0}, nil); err != nil {
		t.Fatal(err)
	}
	// Left behind under the new name by an older version.
	if _, err := s.Create(ctx, schemas["gift"], meta.Data{"name": "Kite"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.Exec(`UPDATE records SET data = '{"name": "Kite", "value_2": "stale"}' WHERE id <> $1`, d.ID(made.ID)); err != nil {
		t.Fatal(err)
	}
	if err := a.RenameField(ctx, "gift", "worth", "value_2"); err != nil {
		t.Fatal(err)
	}
	gift, err := a.Find(ctx, "gift")
	if err != nil {
		t.Fatal(err)
	}
	if f, ok := gift.Schema.Field("value_2"); !ok || f.Label != "Worth" || !f.Indexed {
		t.Errorf("field = %+v", f)
	}
	if got := *gift.Schema.Fields[5].Formula; got != "value_2 * 2 + LEN('worth')" {
		t.Errorf("formula = %s", got)
	}
	if r := gift.Schema.ValidationRules[0]; r.Condition != "value_2 < 0" || *r.ErrorField != "value_2" {
		t.Errorf("rule = %+v", r)
	}
	if gift.Schema.AccessRules[0].Filters[0].Field != "value_2" {
		t.Errorf("access rule = %+v", gift.Schema.AccessRules[0])
	}
	thanks, _ := a.Find(ctx, "thanks")
	if got := *thanks.Schema.Fields[3].Formula; got != "gift.value_2 & worth" {
		t.Errorf("a formula through a lookup = %s", got)
	}
	person, _ := a.Find(ctx, "person")
	if r := person.Schema.Fields[1].Rollup; *r.Field != "value_2" || r.Filters[0].Field != "value_2" {
		t.Errorf("roll-up = %+v", r)
	}
	everything := dump(t, d)
	for _, want := range []string{`"sum:value_2"`, `"gift.value_2":"hidden"`, `"thanks.worth":"hidden"`,
		`gift.value_2 + worth + SUM(rows.worth) + SUM(rows.present.value_2)`, `gift.value_2 > 5`, `present.value_2 * worth + gift.value_2`, `$Form.worth`} {
		// Postgres spaces its JSON its own way.
		if !strings.Contains(strings.ReplaceAll(strings.ReplaceAll(everything, ": ", ":"), `\u003e`, ">"), strings.ReplaceAll(want, ": ", ":")) {
			t.Errorf("no %s in\n%s", want, everything)
		}
	}
	views, _ := store.Views(ctx, d, "")
	for _, v := range views {
		raw, _ := json.Marshal(v.Definition)
		if v.ObjectAPIName == "gift" && strings.Contains(string(raw), "worth") {
			t.Errorf("view %s = %s", v.Name, raw)
		}
		if v.Name == "Shows it" && strings.Join(v.Definition.Columns, ",") != "gift.value_2,worth" {
			t.Errorf("columns = %v", v.Definition.Columns)
		}
	}
	for object, want := range map[string]string{"gift": "value_2", "person": "value_2"} {
		layout, _ := store.DefaultLayout(ctx, d, object)
		raw, _ := json.Marshal(layout)
		if strings.Contains(string(raw), "worth") || !strings.Contains(string(raw), want) {
			t.Errorf("%s layout = %s", object, raw)
		}
	}
	page, err := s.List(ctx, gift.Schema, records.ListQuery{})
	if err != nil || page.Total != 2 {
		t.Fatal(page.Total, err)
	}
	for _, r := range page.Records {
		if name := r.Data["name"]; name == "Bike" && r.Data["value_2"] != 60.0 || name == "Kite" && r.Data["value_2"] != nil {
			t.Errorf("%v = %v", name, r.Data)
		}
	}
	if text := stored(t, d); strings.Contains(text, "worth") || strings.Contains(text, "stale") {
		t.Errorf("the old name is still stored: %s", text)
	}
	history, err := s.History(ctx, gift.Schema, made.ID, 1, 50)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, entry := range history.Entries {
		found = found || (entry.Field != nil && *entry.Field == "value_2" && entry.FieldLabel != nil)
	}
	if !found {
		t.Errorf("history = %+v", history.Entries)
	}
	// What was wired still saves.
	for _, name := range []string{"person", "gift", "thanks"} {
		s, _ := a.Find(ctx, name)
		if _, err := a.Update(ctx, s.Schema); err != nil {
			t.Errorf("%s no longer saves: %v", name, err)
		}
	}
}

func TestRenamesThatCannotWorkAreRefused(t *testing.T) {
	ctx := context.Background()
	a, d, _ := wired(t)
	before := dump(t, d)
	for _, c := range []struct {
		object, from, to string
		status           int
	}{
		{"nothing", "worth", "value", 404}, {"gift", "nothing", "value", 404}, {"gift", "worth", "note", 409}, {"gift", "worth", "worth", 400},
		{"gift", "worth", "not a name", 400}, {"gift", "worth", "", 400}, {"gift", "worth", "1st", 400}, {"gift", "worth", "createdAt", 400},
		{"gift", "worth", "And", 400}, {"gift", "worth", "a.b", 400}, {"gift", "worth", strings.Repeat("x", 61), 400},
	} {
		if err := a.RenameField(ctx, c.object, c.from, c.to); api.StatusOf(err) != c.status {
			t.Errorf("%s.%s to %q: %v", c.object, c.from, c.to, err)
		}
	}
	if dump(t, d) != before {
		t.Error("a refused rename changed something")
	}
}

func TestRenamingKeepsSealedValuesCountersAndTheNameField(t *testing.T) {
	ctx := context.Background()
	sealed := fieldOf(meta.TypeText)
	sealed.Encrypted = true
	number := meta.FieldDef{APIName: "number", Label: "Number", Type: meta.TypeAutoNumber, DefaultValue: "N-{0}"}
	a, d := thingAdmin(t, sealed, number)
	schema := thing(sealed, number)
	s := &records.Service{DB: d, Cipher: testKey, Caller: &auth.Context{UserID: adminID, IsAdmin: true}}
	made, err := s.Create(ctx, schema, meta.Data{"name": "A", "value": "secret"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for from, to := range map[string]string{"value": "hush", "number": "serial", "name": "title"} {
		if err := a.RenameField(ctx, "thing", from, to); err != nil {
			t.Fatal(from, err)
		}
	}
	found, _ := a.Find(ctx, "thing")
	if found.Schema.NameField != "title" {
		t.Errorf("name field = %s", found.Schema.NameField)
	}
	got, err := s.Get(ctx, found.Schema, made.ID)
	if err != nil || got.Data["hush"] != "secret" || got.Data["serial"] != "N-1" || got.Data["title"] != "A" {
		t.Errorf("record = %v, %v", got.Data, err)
	}
	if strings.Contains(stored(t, d), "secret") {
		t.Error("the rename left the secret in the clear")
	}
	next, err := s.Create(ctx, found.Schema, meta.Data{"title": "B"}, nil)
	if err != nil || next.Data["serial"] != "N-2" {
		t.Errorf("next number = %v, %v", next.Data, err)
	}
	// Without the key, the values can't move, so nothing does.
	before := dump(t, d)
	if err := (Admin{DB: d, Cipher: &cipher.Cipher{Current: cipher.Derive("another key, also long enough to use")}, Log: quiet}).RenameField(ctx, "thing", "hush", "value"); err == nil || dump(t, d) != before {
		t.Errorf("renamed what it can't read: %v", err)
	}
}

func TestDeletingAFieldInUseIsRefused(t *testing.T) {
	ctx := context.Background()
	a, d, schemas := wired(t)
	before := dump(t, d)
	// Its own object first: the formula and rules there.
	if _, err := a.DeleteField(ctx, "gift", "worth"); err == nil {
		t.Error("deleted a field its own formula reads")
	}
	gift := schemas["gift"]
	gift.Fields = append(append([]meta.FieldDef{}, gift.Fields[0]), gift.Fields[2:5]...)
	gift.ValidationRules, gift.AccessRules = nil, nil
	if dump(t, d) != before {
		t.Error("a refused delete changed something")
	}
	person := schemas["person"]
	person.Fields = person.Fields[:1]
	if _, err := a.Update(ctx, person); err != nil {
		t.Fatal(err)
	}
	_, err := a.Update(ctx, gift)
	if api.StatusOf(err) != 409 {
		t.Fatalf("deleted a field in use: %v", err)
	}
	for _, want := range []string{"formula 'Size' on Thanks", "view 'Totals' on Gifts", "form 'Pledge'"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("no %s in %v", want, err)
		}
	}
	if strings.Contains(err.Error(), "Shows it") {
		t.Errorf("a view that only shows it stops it: %v", err)
	}
}

func TestDeletingAFieldDeletesItsValues(t *testing.T) {
	ctx := context.Background()
	a, d, schemas := wired(t)
	for _, query := range []string{`DELETE FROM forms`, `DELETE FROM dashboards`, `DELETE FROM views WHERE name = 'Totals'`} {
		if _, err := d.Write.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	s := &records.Service{DB: d, Cipher: testKey, Caller: &auth.Context{UserID: adminID, IsAdmin: true}}
	made, err := s.Create(ctx, schemas["gift"], meta.Data{"name": "Bike", "worth": 4321.0, "note": "kept"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Update(ctx, schemas["gift"], made.ID, meta.Data{"worth": 1234.0}, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, schemas["gift"], made.ID); err != nil {
		t.Fatal(err)
	}
	person, thanks, gift := schemas["person"], schemas["thanks"], schemas["gift"]
	person.Fields, thanks.Fields = person.Fields[:1], thanks.Fields[:3]
	gift.Fields = append(append([]meta.FieldDef{}, gift.Fields[0]), gift.Fields[2:5]...)
	gift.ValidationRules, gift.AccessRules = nil, nil
	for _, schema := range []meta.ObjectSchema{person, thanks} {
		if _, err := a.Update(ctx, schema); err != nil {
			t.Fatal(err)
		}
	}
	changed, err := a.Update(ctx, gift)
	if err != nil {
		t.Fatal(err)
	}
	if got := changed["fieldsRemoved"].([]string); strings.Join(got, ",") != "double,worth" {
		t.Errorf("changed = %v", changed)
	}
	if text := stored(t, d); strings.Contains(text, "worth") || strings.Contains(text, "4321") || strings.Contains(text, "1234") || !strings.Contains(text, "kept") {
		t.Errorf("stored = %s", text)
	}
	views, _ := store.Views(ctx, d, "")
	for _, v := range views {
		for _, column := range v.Definition.Columns {
			if v.ObjectAPIName == "gift" && column == "worth" || column == "gift.worth" {
				t.Errorf("view %s still shows it", v.Name)
			}
		}
		if len(v.Definition.Columns) == 0 {
			t.Errorf("view %s shows nothing", v.Name)
		}
	}
	for _, object := range []string{"gift", "person"} {
		layout, _ := store.DefaultLayout(ctx, d, object)
		if raw, _ := json.Marshal(layout); strings.Contains(string(raw), "worth") {
			t.Errorf("%s layout = %s", object, raw)
		}
	}
	profiles, _ := store.Profiles(ctx, d)
	for _, p := range profiles {
		if _, there := p.Permissions.Fields["gift.worth"]; there {
			t.Error("a profile still names it")
		}
		if _, there := p.Permissions.Fields["thanks.worth"]; p.Name == "Helpers" && !there {
			t.Error("a profile lost another object's field")
		}
	}
	// A new field of the same name, even of another kind, starts empty.
	gift.Fields = append(gift.Fields, meta.FieldDef{APIName: "worth", Label: "Worth", Type: meta.TypeText})
	if _, err := a.Update(ctx, gift); err != nil {
		t.Error(err)
	}
}

func TestDeletingALookupTakesItsRelatedList(t *testing.T) {
	ctx := context.Background()
	a, d, schemas := wired(t)
	person := schemas["person"]
	person.Fields = person.Fields[:1]
	if _, err := a.Update(ctx, person); err != nil {
		t.Fatal(err)
	}
	if _, err := a.DeleteField(ctx, "gift", "giver"); err != nil {
		t.Fatal(err)
	}
	if layout, _ := store.DefaultLayout(ctx, d, "person"); len(layout.RelatedLists) != 0 {
		t.Errorf("related lists = %+v", layout.RelatedLists)
	}
	if _, err := a.DeleteField(ctx, "gift", "giver"); api.StatusOf(err) != 404 {
		t.Errorf("deleted twice: %v", err)
	}
	if _, err := a.DeleteField(ctx, "nothing", "giver"); api.StatusOf(err) != 404 {
		t.Errorf("no such object: %v", err)
	}
}

func TestDeletingAColumnOfARepeatingSection(t *testing.T) {
	ctx := context.Background()
	rows := fieldOf(meta.TypeRepeat)
	rows.Fields = []meta.FieldDef{{APIName: "a", Label: "A", Type: meta.TypeText}, {APIName: "b", Label: "B", Type: meta.TypeText}}
	a, d := thingAdmin(t, rows)
	id := put(t, d, "Rows", []any{map[string]any{"a": "keep", "b": "drop"}, map[string]any{"b": "drop"}}, false)
	only := put(t, d, "Only b", []any{map[string]any{"b": "drop"}}, true)
	put(t, d, "Odd", "not rows", false)
	put(t, d, "Odder", []any{"not a row"}, false)
	rows.Fields = rows.Fields[:1]
	if _, err := a.Update(ctx, thing(rows)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(stored(t, d), "drop") {
		t.Errorf("stored = %s", stored(t, d))
	}
	if got, _ := copies(t, d, id)["record"].([]any); len(got) != 1 {
		t.Errorf("rows = %v", got)
	}
	if got := copies(t, d, only)["record"]; got != nil {
		t.Errorf("rows with nothing left = %v", got)
	}
}
