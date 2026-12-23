package plugins

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	mfauth "github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

const grantsRepo = "https://github.com/acme/grants"

// grant is the plugin's grant object with extra fields, as JSON.
func grant(fields string, more ...string) string {
	if fields != "" {
		fields = ", " + fields
	}
	return `{"apiName": "grants__grant", "label": "Grant", "labelPlural": "Grants", "nameField": "name", "sharingModel": "publicRead",
		"fields": [{"apiName": "name", "label": "Name", "type": "text"}` + fields + `]` + strings.Join(more, "") + `}`
}

func at(tag, commit string, r Release) Release {
	r.Tag, r.Commit = tag, strings.Repeat(commit, 40)
	r.Manifest.Version = strings.TrimPrefix(tag, "v")
	return r
}

func v1(files ...string) Release { return at("v1.0.0", "a", release(grantsRepo, files...)) }
func v2(files ...string) Release { return at("v2.0.0", "b", release(grantsRepo, files...)) }

func mustInstall(t *testing.T, i Installer, r Release) Installed {
	t.Helper()
	plan, err := i.Plan(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	p, err := i.Install(context.Background(), plan, nil)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func mustPlan(t *testing.T, i Installer, r Release) Plan {
	t.Helper()
	plan, err := i.Plan(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func kinds(plan Plan) string {
	var out []string
	for _, p := range plan.Problems {
		out = append(out, p.Kind)
	}
	return strings.Join(out, " ")
}

func changes(plan Plan) string {
	var out []string
	for _, c := range plan.Changes {
		out = append(out, strings.TrimSpace(c.Kind+" "+c.Label))
	}
	slices.Sort(out)
	return strings.Join(out, ", ")
}

func grantNow(t *testing.T, i Installer) meta.ObjectSchema {
	t.Helper()
	found, err := i.Objects.Find(context.Background(), "grants__grant")
	if err != nil {
		t.Fatal(err)
	}
	return found.Schema
}

func service(i Installer) *records.Service {
	return &records.Service{DB: i.DB, Cipher: i.Objects.Cipher, Caller: &mfauth.Context{UserID: adminID, IsAdmin: true}}
}

func fieldNames(s meta.ObjectSchema) string {
	var names []string
	for _, f := range s.Fields {
		names = append(names, f.APIName)
	}
	return strings.Join(names, " ")
}

// custom adds an administrator's own field to the plugin's object.
func custom(t *testing.T, i Installer, fields ...meta.FieldDef) {
	t.Helper()
	s := grantNow(t, i)
	s.Fields = append(s.Fields, fields...)
	if _, err := i.Objects.Update(context.Background(), s); err != nil {
		t.Fatal(err)
	}
}

func TestAnUpdateKeepsWhatAdministratorsAdded(t *testing.T) {
	ctx := context.Background()
	i, _ := installer(t)
	first := mustInstall(t, i, v1(funderJSON, grant(`{"apiName": "amount", "label": "Amount", "type": "number"}, {"apiName": "old", "label": "Old", "type": "text"}`)))
	if _, err := i.SetEnabled(ctx, "grants", true); err != nil {
		t.Fatal(err)
	}
	s := grantNow(t, i)
	s.Fields = append(s.Fields, meta.FieldDef{APIName: "mine", Label: "Mine", Type: meta.TypeText})
	s.SharingModel, s.ShowInNavigation = meta.SharingPrivate, !s.ShowInNavigation
	s.ValidationRules = []meta.ValidationRule{{APIName: "ours", Label: "Ours", Condition: "mine = 'no'", ErrorMessage: "No", Active: true}}
	if _, err := i.Objects.Update(ctx, s); err != nil {
		t.Fatal(err)
	}
	made, err := service(i).Create(ctx, s, meta.Data{"name": "Spring", "amount": 12.0, "old": "gone soon", "mine": "kept"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	const award = `{"apiName": "grants__award", "label": "Award", "labelPlural": "Awards", "nameField": "name", "fields": [{"apiName": "name", "label": "Name", "type": "text"}]}`
	next := v2(award, grant(`{"apiName": "amount", "label": "Amount given", "type": "text"}, {"apiName": "stage", "label": "Stage", "type": "text", "required": true}`,
		`, "validationRules": [{"apiName": "named", "label": "Named", "condition": "name = ''", "errorMessage": "Name it", "active": true}]`))
	next.Manifest.Permissions = []string{"records.read:person"}
	next.Manifest.Connections = []Connection{{ID: "bank", Label: "Bank"}}
	plan := mustPlan(t, i, next)
	if !plan.Update || plan.From != "v1.0.0" || kinds(plan) != "" {
		t.Fatalf("plan = %+v", plan)
	}
	want := "fieldAdded Stage, fieldRemoved Old, keys Bank, objectAdded, objectRemoved, permission records.read:person, required Stage, rule Named, typeChanged Amount given"
	if changes(plan) != want {
		t.Errorf("changes = %s", changes(plan))
	}
	updated, err := i.Install(ctx, plan, ptr(adminID))
	if err != nil {
		t.Fatal(err)
	}
	after := grantNow(t, i)
	if fieldNames(after) != "name amount stage mine" || after.SharingModel != meta.SharingPrivate || after.ShowInNavigation != s.ShowInNavigation ||
		len(after.ValidationRules) != 2 {
		t.Errorf("object = %+v", after)
	}
	got, err := service(i).Get(ctx, after, made.ID)
	if err != nil || got.Data["amount"] != "12" || got.Data["mine"] != "kept" || got.Data["old"] != nil {
		t.Errorf("record = %v, %v", got.Data, err)
	}
	if _, err := i.Objects.Find(ctx, "grants__funder"); statusOf(err) != http.StatusNotFound {
		t.Errorf("an object it dropped is still here: %v", err)
	}
	found, _ := i.Find(ctx, "grants")
	if found.Tag != "v2.0.0" || !found.Enabled || found.ID != first.ID || updated.ID != first.ID || found.InstalledBy != nil ||
		strings.Join(found.Objects, " ") != "grants__award grants__grant" {
		t.Errorf("recorded as %+v", found)
	}
	for _, tag := range []string{"v2.0.0", "v1.5.0"} {
		if _, err := i.Plan(ctx, at(tag, "b", v2(funderJSON))); statusOf(err) != http.StatusConflict {
			t.Errorf("installing %s over v2.0.0: %v", tag, err)
		}
	}
	if _, err := i.Plan(ctx, at("v3.0.0", "c", release("https://github.com/someone/else", funderJSON))); statusOf(err) != http.StatusConflict {
		t.Errorf("updating from another repository: %v", err)
	}
}

func TestANameConflictWaitsForTheCustomField(t *testing.T) {
	ctx := context.Background()
	for _, way := range []string{"rename", "delete"} {
		i, _ := installer(t)
		mustInstall(t, i, v1(grant("")))
		custom(t, i, meta.FieldDef{APIName: "stage", Label: "Our stage", Type: meta.TypeText})
		made, err := service(i).Create(ctx, grantNow(t, i), meta.Data{"name": "Spring", "stage": "ours"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		next := v2(grant(`{"apiName": "stage", "label": "Stage", "type": "text"}`))
		plan := mustPlan(t, i, next)
		if kinds(plan) != ProblemName || plan.Problems[0].Field != "stage" || plan.Problems[0].FieldLabel != "Our stage" || plan.Problems[0].Object != "grants__grant" {
			t.Fatalf("problems = %+v", plan.Problems)
		}
		if _, err := i.Install(ctx, plan, nil); statusOf(err) != http.StatusConflict {
			t.Errorf("updated over a custom field: %v", err)
		}
		owner, err := i.Owner(ctx, "grants__grant")
		if err != nil || owner.CheckField("stage") != nil || owner.CheckField("name") == nil {
			t.Errorf("owner = %+v, %v", owner, err)
		}
		if way == "rename" {
			err = i.Objects.RenameField(ctx, "grants__grant", "stage", "our_stage")
		} else {
			_, err = i.Objects.DeleteField(ctx, "grants__grant", "stage")
		}
		if err != nil {
			t.Fatal(err)
		}
		mustInstall(t, i, next)
		got, err := service(i).Get(ctx, grantNow(t, i), made.ID)
		if err != nil || got.Data["stage"] != nil || (way == "rename") != (got.Data["our_stage"] == "ours") {
			t.Errorf("%s: record = %v, %v", way, got.Data, err)
		}
		if owner, _ := i.Owner(ctx, "grants__grant"); owner.CheckField("stage") == nil {
			t.Error("the plugin's new field isn't locked")
		}
	}
}

func TestWhatStopsAnUpdate(t *testing.T) {
	ctx := context.Background()
	amount := func(kind string) string {
		return `{"apiName": "amount", "label": "Amount", "type": "` + kind + `"}`
	}
	i, d := installer(t)
	mustInstall(t, i, v1(funderJSON, grant(amount("text")+`, {"apiName": "twice", "label": "Twice", "type": "formula", "formula": "amount & amount"}`)))
	plan := mustPlan(t, i, v2(funderJSON, grant("")))
	if kinds(plan) != "" {
		t.Errorf("the plugin's own formula stopped it: %+v", plan.Problems)
	}
	custom(t, i, meta.FieldDef{APIName: "mine", Label: "Mine", Type: meta.TypeFormula, Formula: ptr("amount & '!'")})
	stopped := func(name, want, says string, r Release) Plan {
		t.Helper()
		plan := mustPlan(t, i, r)
		if kinds(plan) != want || !strings.Contains(plan.Problems[0].Message, says) {
			t.Errorf("%s: %+v", name, plan.Problems)
		}
		before := grantNow(t, i)
		if _, err := i.Install(ctx, plan, nil); statusOf(err) != http.StatusConflict {
			t.Errorf("%s: installed: %v", name, err)
		}
		if fieldNames(grantNow(t, i)) != fieldNames(before) {
			t.Errorf("%s changed the object", name)
		}
		return plan
	}
	stopped("a dropped field in use", ProblemInUse, "formula 'Mine'", v2(funderJSON, grant("")))
	stopped("a converted field in use", ProblemInUse, "formula 'Mine'", v2(funderJSON, grant(amount("number"))))
	if plan := mustPlan(t, i, v2(funderJSON, grant(amount("textarea")))); kinds(plan) != "" {
		t.Errorf("text to long text in use: %+v", plan.Problems)
	}
	if _, err := i.Objects.DeleteField(ctx, "grants__grant", "mine"); err != nil {
		t.Fatal(err)
	}
	stopped("a type that doesn't convert", ProblemType, "can't convert", v2(funderJSON, grant(amount("checkbox"))))
	if _, err := service(i).Create(ctx, grantNow(t, i), meta.Data{"name": "Odd", "amount": "lots"}, nil); err != nil {
		t.Fatal(err)
	}
	plan = stopped("values that don't fit", ProblemValues, "1 records", v2(funderJSON, grant(amount("number"))))
	if r := plan.Problems[0].Records; len(r) != 1 || r[0].Name != "Odd" || r[0].Value != "lots" {
		t.Errorf("records = %+v", r)
	}
	report := meta.ObjectSchema{APIName: "report", Label: "Report", LabelPlural: "Reports", NameField: "name", SharingModel: meta.SharingPublicRead,
		Fields: []meta.FieldDef{{APIName: "name", Label: "Name", Type: meta.TypeText}, {APIName: "funder", Label: "Funder", Type: meta.TypeReference, ReferenceTo: ptr("grants__funder")}}}
	if err := i.Objects.Create(ctx, report); err != nil {
		t.Fatal(err)
	}
	stopped("a dropped object in use", ProblemInUse, "lookup 'Funder' on Reports", v2(grant(amount("text"))))
	if _, err := i.Objects.DeleteField(ctx, "report", "funder"); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.Exec(`INSERT INTO forms (id, name, slug, definition, is_active) VALUES ($1, 'Apply', 'apply', $2, $3)`, d.ID(db.NewID()),
		`{"title": "A", "sections": [{"fields": [{"apiName": "f", "label": "F", "type": "reference", "referenceTo": "grants__funder"}]}]}`, true); err != nil {
		t.Fatal(err)
	}
	stopped("a dropped object on a form", ProblemInUse, "form 'Apply'", v2(grant(amount("text"))))
	if err := store.SaveView(ctx, d, &store.SavedView{Name: "Big funders", Visibility: store.ViewShared,
		Definition: meta.ViewDef{ObjectAPIName: "grants__funder", Columns: []string{"name"}, RowLimit: 50}}); err != nil {
		t.Fatal(err)
	}
	stopped("a dropped object with a view", ProblemInUse, "view 'Big funders'", v2(grant(amount("text"))))
	stopped("an object that is wrong", ProblemOther, "Grants can't be saved", v2(funderJSON, grant(`{"apiName": "amount", "label": "Amount", "type": "text"}, {"apiName": "bad", "label": "Bad", "type": "formula", "formula": "nothing + 1"}`)))
	s := grantNow(t, i)
	s.ValidationRules = []meta.ValidationRule{{APIName: "named", Label: "Named", Condition: "name = 'x'", ErrorMessage: "No", Active: true}}
	if _, err := i.Objects.Update(ctx, s); err != nil {
		t.Fatal(err)
	}
	stopped("a rule of the same name", ProblemOther, "custom rule", v2(funderJSON, grant(amount("text"), `, "validationRules": [{"apiName": "named", "label": "N", "condition": "name = ''", "errorMessage": "x", "active": true}]`)))
	// An organization's object can't be taken over.
	if err := i.Objects.Create(ctx, meta.ObjectSchema{APIName: "grants__extra", Label: "E", LabelPlural: "Es", NameField: "name", SharingModel: meta.SharingPublicRead,
		Fields: report.Fields[:1]}); err != nil {
		t.Fatal(err)
	}
	if _, err := i.Plan(ctx, v2(funderJSON, strings.Replace(funderJSON, "grants__funder", "grants__extra", 1))); statusOf(err) != http.StatusConflict {
		t.Errorf("taking an object over: %v", err)
	}
}

// A record saved between looking and pressing the button still counts.
func TestAnUpdateIsCheckedAgainAsItRuns(t *testing.T) {
	ctx := context.Background()
	i, _ := installer(t)
	mustInstall(t, i, v1(grant(`{"apiName": "amount", "label": "Amount", "type": "text"}`)))
	plan := mustPlan(t, i, v2(grant(`{"apiName": "amount", "label": "Amount", "type": "number"}`)))
	if _, err := service(i).Create(ctx, grantNow(t, i), meta.Data{"name": "Late", "amount": "many"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := i.Install(ctx, plan, nil); statusOf(err) != http.StatusConflict {
		t.Errorf("updated: %v", err)
	}
	if f, _ := grantNow(t, i).Field("amount"); f.Type != meta.TypeText {
		t.Errorf("amount is %s", f.Type)
	}
}

func TestInstallingAgainKeepsCustomFields(t *testing.T) {
	ctx := context.Background()
	i, _ := installer(t)
	mustInstall(t, i, v1(grant("")))
	custom(t, i, meta.FieldDef{APIName: "mine", Label: "Mine", Type: meta.TypeText})
	made, err := service(i).Create(ctx, grantNow(t, i), meta.Data{"name": "A", "mine": "kept"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if owner, _ := i.Owner(ctx, "grants__grant"); owner.CheckDeactivate() == nil {
		t.Error("an installed plugin's object could be taken away")
	}
	if _, _, err := i.Remove(ctx, "grants", false); err != nil {
		t.Fatal(err)
	}
	if owner, _ := i.Owner(ctx, "grants__grant"); owner.CheckDeactivate() != nil {
		t.Error("a removed plugin still holds its object")
	}
	mustInstall(t, i, v1(grant("")))
	got, err := service(i).Get(ctx, grantNow(t, i), made.ID)
	if err != nil || got.Data["mine"] != "kept" {
		t.Errorf("record = %v, %v", got.Data, err)
	}
}

func TestAPluginInstalledBeforeItsFieldsWereKept(t *testing.T) {
	ctx := context.Background()
	i, d := installer(t)
	r := v1(grant(""))
	mustInstall(t, i, r)
	custom(t, i, meta.FieldDef{APIName: "mine", Label: "Mine", Type: meta.TypeText})
	forget := func() {
		if _, err := d.Write.Exec(`UPDATE plugins SET shipped = NULL`); err != nil {
			t.Fatal(err)
		}
	}
	forget()
	p, _ := i.Find(ctx, "grants")
	owner, err := i.Owner(ctx, "grants__grant")
	if err != nil || owner.Known || owner.CheckField("mine") == nil || !p.NeedsShipped() {
		t.Errorf("owner = %+v, %v", owner, err)
	}
	if err := i.LearnShipped(ctx, *p, at("v1.0.0", "f", r)); statusOf(err) != http.StatusConflict {
		t.Errorf("learned from a release that moved: %v", err)
	}
	if err := i.LearnShipped(ctx, *p, r); err != nil {
		t.Fatal(err)
	}
	if owner, _ := i.Owner(ctx, "grants__grant"); !owner.Known || owner.CheckField("mine") != nil || owner.CheckField("name") == nil {
		t.Errorf("owner = %+v", owner)
	}
	// Even never learned, what might be theirs is never deleted.
	forget()
	mustInstall(t, i, v2(grant(`{"apiName": "stage", "label": "Stage", "type": "text"}`)))
	if got := fieldNames(grantNow(t, i)); got != "name stage mine" {
		t.Errorf("fields = %s", got)
	}
	if owner, _ := i.Owner(ctx, "account"); owner != nil {
		t.Errorf("an ordinary object has an owner: %+v", owner)
	}
	if owner, _ := i.Owner(ctx, "other__thing"); owner != nil {
		t.Errorf("no plugin's object has an owner: %+v", owner)
	}
}

func TestOnlyThePluginChangesItsParts(t *testing.T) {
	i, _ := installer(t)
	mustInstall(t, i, v1(grant(`{"apiName": "amount", "label": "Amount", "type": "number"}`,
		`, "validationRules": [{"apiName": "named", "label": "Named", "condition": "name = ''", "errorMessage": "x", "active": true}]`)))
	custom(t, i, meta.FieldDef{APIName: "mine", Label: "Mine", Type: meta.TypeText})
	owner, err := i.Owner(context.Background(), "grants__grant")
	if err != nil {
		t.Fatal(err)
	}
	current := grantNow(t, i)
	for _, c := range []struct {
		name    string
		allowed bool
		change  func(s *meta.ObjectSchema)
	}{
		{"nothing", true, func(*meta.ObjectSchema) {}},
		{"label", false, func(s *meta.ObjectSchema) { s.Label = "X" }},
		{"plural", false, func(s *meta.ObjectSchema) { s.LabelPlural = "X" }},
		{"description", false, func(s *meta.ObjectSchema) { s.Description = ptr("X") }},
		{"name field", false, func(s *meta.ObjectSchema) { s.NameField = "mine" }},
		{"a field's label", false, func(s *meta.ObjectSchema) { s.Fields[1].Label = "X" }},
		{"a field made required", false, func(s *meta.ObjectSchema) { s.Fields[1].Required = true }},
		{"a field gone", false, func(s *meta.ObjectSchema) { s.Fields = slices.Delete(s.Fields, 1, 2) }},
		{"a rule turned off", false, func(s *meta.ObjectSchema) { s.ValidationRules[0].Active = false }},
		{"a rule gone", false, func(s *meta.ObjectSchema) { s.ValidationRules = nil }},
		{"sharing", true, func(s *meta.ObjectSchema) { s.SharingModel = meta.SharingPrivate }},
		{"navigation", true, func(s *meta.ObjectSchema) { s.ShowInNavigation = !s.ShowInNavigation }},
		{"access rules", true, func(s *meta.ObjectSchema) { s.AccessRules = []meta.AccessRule{{APIName: "a"}} }},
		{"a custom field", true, func(s *meta.ObjectSchema) { s.Fields[2].Label = "X" }},
		{"a custom field gone", true, func(s *meta.ObjectSchema) { s.Fields = s.Fields[:2] }},
		{"fields in another order", true, func(s *meta.ObjectSchema) { slices.Reverse(s.Fields) }},
		{"a new field", true, func(s *meta.ObjectSchema) {
			s.Fields = append(s.Fields, meta.FieldDef{APIName: "more", Type: meta.TypeText})
		}},
		{"a new rule", true, func(s *meta.ObjectSchema) {
			s.ValidationRules = append(s.ValidationRules, meta.ValidationRule{APIName: "ours"})
		}},
	} {
		raw, _ := json.Marshal(current)
		var next meta.ObjectSchema
		if err := json.Unmarshal(raw, &next); err != nil {
			t.Fatal(err)
		}
		c.change(&next)
		if err := owner.CheckChange(current, next); (err == nil) != c.allowed {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	var none *Owner
	if none.CheckChange(current, meta.ObjectSchema{}) != nil || none.CheckField("x") != nil || none.CheckDeactivate() != nil {
		t.Error("an object no plugin added is locked")
	}
}

func TestAnUpdateCarriesOnThroughTheChanges(t *testing.T) {
	ctx := context.Background()
	i, d := installer(t)
	logic := func(r Release) Release {
		r.Manifest.Logic, r.Code = &Logic{Entry: "logic/index.js"}, Code{Logic: "var __plugin = {}"}
		return r
	}
	cursor := func() (value string) {
		if err := d.Read.QueryRow(`SELECT value FROM plugin_state WHERE plugin_id = 'grants' AND key = $1`, EventCursorKey).Scan(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	mustInstall(t, i, logic(v1(grant(""))))
	before := cursor()
	if _, err := service(i).Create(ctx, grantNow(t, i), meta.Data{"name": "Waiting to be told"}, nil); err != nil {
		t.Fatal(err)
	}
	mustInstall(t, i, logic(v2(grant(""))))
	if cursor() != before {
		t.Errorf("the update skipped from %s to %s", before, cursor())
	}
}

func TestStricterFields(t *testing.T) {
	list := func(values ...string) meta.FieldDef {
		f := meta.FieldDef{Type: meta.TypePicklist}
		for _, v := range values {
			f.PicklistValues = append(f.PicklistValues, meta.PicklistValue{Value: v, Active: !strings.HasPrefix(v, "-")})
		}
		return f
	}
	text := meta.FieldDef{Type: meta.TypeText}
	open := list("a")
	open.RestrictedPicklist = ptr(false)
	for _, c := range []struct {
		name     string
		was, now meta.FieldDef
		want     bool
	}{
		{"same", text, text, false},
		{"unique", text, meta.FieldDef{Type: meta.TypeText, Unique: true}, true},
		{"shorter", meta.FieldDef{MaxLength: ptr(9)}, meta.FieldDef{MaxLength: ptr(5)}, true},
		{"longer", meta.FieldDef{MaxLength: ptr(5)}, meta.FieldDef{MaxLength: ptr(9)}, false},
		{"a new top", text, meta.FieldDef{MaxValue: ptr(9.0)}, true},
		{"a higher floor", meta.FieldDef{MinValue: ptr(1.0)}, meta.FieldDef{MinValue: ptr(2.0)}, true},
		{"a choice gone", list("a", "b"), list("a"), true},
		{"a choice retired", list("a", "b"), list("a"), true},
		{"a choice added", list("a"), list("a", "b"), false},
		{"only the list now", open, list("a"), true},
		{"any value now", list("a", "b"), open, false},
	} {
		if got := stricter(c.was, c.now); got != c.want {
			t.Errorf("%s = %v", c.name, got)
		}
	}
}

// Break every database call in an update in turn: it is all there or not at
// all.
func TestAnUpdateIsAllOrNothing(t *testing.T) {
	ctx := context.Background()
	i, d := installer(t)
	mustInstall(t, i, v1(funderJSON, grant(`{"apiName": "amount", "label": "Amount", "type": "text"}, {"apiName": "old", "label": "Old", "type": "text"}`)))
	custom(t, i, meta.FieldDef{APIName: "mine", Label: "Mine", Type: meta.TypeText})
	for n := range 3 {
		if _, err := service(i).Create(ctx, grantNow(t, i), meta.Data{"name": "G", "amount": fmt.Sprint(n), "old": "x", "mine": "y"}, nil); err != nil {
			t.Fatal(err)
		}
	}
	next := v2(grant(`{"apiName": "amount", "label": "Amount", "type": "number"}, {"apiName": "stage", "label": "Stage", "type": "text"}`))
	dbtest.Take(t, d).SweepNew(t, dbtest.SweepOptions{Name: "updating", MaySwallow: []string{"CREATE INDEX", "DROP INDEX", "sqlite_master"}}, func(d *db.DB) dbtest.Outcome {
		i := Installer{DB: d, Objects: i.Objects}
		i.Objects.DB = d
		plan, err := i.Plan(ctx, next)
		if err == nil {
			_, err = i.Install(ctx, plan, nil)
		}
		return dbtest.Outcome{Failed: err != nil}
	})
}

func TestNewestRelease(t *testing.T) {
	tags := []string{"v3.0.0-rc1", "v2.1.0", "v2.0.0"}
	for installed, want := range map[string]string{"v1.0.0": "v2.1.0", "v3.0.0-beta": "v3.0.0-rc1"} {
		if got := Newest(tags, installed); got != want {
			t.Errorf("after %s = %s", installed, got)
		}
	}
	if Newest(nil, "v1.0.0") != "" {
		t.Error("a release from nowhere")
	}
}
