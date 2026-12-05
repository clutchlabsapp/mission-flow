package forms

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
)

func ptr[T any](v T) *T { return &v }

var applicant = meta.ObjectSchema{
	APIName: "applicant", Label: "Applicant", LabelPlural: "Applicants", NameField: "name",
	Fields: []meta.FieldDef{
		{APIName: "name", Label: "Name", Type: meta.TypeText, Required: true},
		{APIName: "email", Label: "Email", Type: meta.TypeEmail},
		{APIName: "hasKids", Label: "Has children", Type: meta.TypeCheckbox},
		{APIName: "kidCount", Label: "How many", Type: meta.TypeNumber},
		{APIName: "agree", Label: "I agree", Type: meta.TypeCheckbox},
		{APIName: "source", Label: "Source", Type: meta.TypeText},
		{APIName: "age", Label: "Age", Type: meta.TypeNumber},
		{APIName: "status", Label: "Status", Type: meta.TypeText, Required: true, DefaultValue: "New"},
		{APIName: "number", Label: "Number", Type: meta.TypeAutoNumber},
		{APIName: "group", Label: "Group", Type: meta.TypeReference, ReferenceTo: ptr("group")},
	},
}

func sample() Form {
	return Form{Name: "Apply", Slug: "apply-now", ObjectAPIName: "applicant", IsActive: true,
		Definition: Definition{Title: "Apply", Sections: []Section{{Fields: []Field{
			{FieldAPIName: "name"},
			{FieldAPIName: "email", Required: true},
			{FieldAPIName: "hasKids"},
			{FieldAPIName: "kidCount", Required: true, ShowWhen: ptr("hasKids")},
			{FieldAPIName: "agree", Required: true},
		}}}, Hidden: map[string]any{"source": "Website"}}}
}

func reason(err error) string {
	var abort api.Abort
	if errors.As(err, &abort) {
		return abort.Reason
	}
	var failure api.ValidationFailure
	if errors.As(err, &failure) {
		var parts []string
		for _, e := range failure.Errors {
			parts = append(parts, e.Message)
		}
		return strings.Join(parts, "; ")
	}
	if err != nil {
		return err.Error()
	}
	return ""
}

func TestValidateAcceptsAGoodForm(t *testing.T) {
	if err := Validate(sample(), applicant); err != nil {
		t.Fatal(err)
	}
}

func TestValidateRefusesFormsThatCannotWork(t *testing.T) {
	cases := map[string]struct {
		change func(*Form)
		want   string
	}{
		"slug":       {func(f *Form) { f.Slug = "-Bad" }, "link name"},
		"no title":   {func(f *Form) { f.Definition.Title = " " }, "needs a title"},
		"unknown":    {func(f *Form) { f.Definition.Sections[0].Fields[0].FieldAPIName = "nope" }, "'nope' is not a field"},
		"lookup":     {func(f *Form) { f.Definition.Sections[0].Fields[1].FieldAPIName = "group" }, "is a lookup"},
		"autonumber": {func(f *Form) { f.Definition.Sections[0].Fields[1].FieldAPIName = "number" }, "numbered automatically"},
		"twice":      {func(f *Form) { f.Definition.Sections[0].Fields[1].FieldAPIName = "name" }, "asked twice"},
		"missing required": {func(f *Form) { f.Definition.Sections[0].Fields = f.Definition.Sections[0].Fields[1:] },
			"requires 'Name'"},
		"bad condition": {func(f *Form) { f.Definition.Sections[0].Fields[3].ShowWhen = ptr("hasKids AND") }, "Condition on 'How many'"},
		"reads unasked": {func(f *Form) { f.Definition.Sections[0].Fields[3].ShowWhen = ptr("source = 'x'") },
			"reads 'source', which the form does not ask"},
		"reads itself":     {func(f *Form) { f.Definition.Sections[0].Fields[3].ShowWhen = ptr("kidCount > 0") }, "its own answer"},
		"hides required":   {func(f *Form) { f.Definition.Sections[0].Fields[0].ShowWhen = ptr("hasKids") }, "always required"},
		"hidden and asked": {func(f *Form) { f.Definition.Hidden = map[string]any{"email": "a@b.co"} }, "both asked and hidden"},
		"bad hidden":       {func(f *Form) { f.Definition.Hidden = map[string]any{"age": "old"} }, "Hidden value for 'Age'"},
	}
	for name, c := range cases {
		form := sample()
		form.Definition.Sections[0].Fields = append([]Field{}, form.Definition.Sections[0].Fields...)
		c.change(&form)
		if got := reason(Validate(form, applicant)); !strings.Contains(got, c.want) {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
}

func TestEntryKeepsOnlyAskedAndHiddenValues(t *testing.T) {
	data, err := Entry(sample().Definition, applicant, map[string]any{
		"name": "Ann", "email": "ann@example.org", "hasKids": false, "kidCount": 3, "agree": true,
		"status": "Approved", "source": "Forged",
	})
	if err != nil {
		t.Fatal(err)
	}
	// kidCount is not asked while hasKids is unticked; status and source
	// are not the guest's to set.
	if _, ok := data["kidCount"]; ok {
		t.Errorf("kept a hidden answer: %v", data)
	}
	if _, ok := data["status"]; ok || data["source"] != "Website" {
		t.Errorf("guest set fields the form does not ask: %v", data)
	}
}

func TestEntryChecksTheFormsOwnRequiredQuestions(t *testing.T) {
	_, err := Entry(sample().Definition, applicant, map[string]any{"name": " ", "hasKids": true})
	if got := reason(err); got != "Name is required; Email is required; How many is required; I agree is required" {
		t.Errorf("got %q", got)
	}
	_, err = Entry(sample().Definition, applicant, map[string]any{"name": "Ann", "email": "a@b.co", "agree": true})
	if err != nil {
		t.Errorf("a hidden question was required: %v", err)
	}
}

func TestEntryLeavesABlankAnswerToTheDefault(t *testing.T) {
	definition := sample().Definition
	definition.Sections[0].Fields = append(definition.Sections[0].Fields, Field{FieldAPIName: "status"})
	data, err := Entry(definition, applicant, map[string]any{"name": "Ann", "email": "a@b.co", "agree": true, "status": ""})
	if _, sent := data["status"]; err != nil || sent {
		t.Errorf("got %v %v", data, err)
	}
}

func TestVisibleFollowsChainsOfConditions(t *testing.T) {
	definition := Definition{Title: "T", Sections: []Section{{Fields: []Field{
		{FieldAPIName: "email", ShowWhen: ptr("hasKids")},
		{FieldAPIName: "hasKids"},
		{FieldAPIName: "source", ShowWhen: ptr("NOT(ISBLANK(email))")},
	}}}}
	// email is filled in but not asked, so source, which depends on it, is
	// not asked either.
	visible := Visible(definition, applicant, map[string]any{"email": "a@b.co", "hasKids": false})
	if visible["email"] || visible["source"] || !visible["hasKids"] {
		t.Errorf("got %v", visible)
	}
	visible = Visible(definition, applicant, map[string]any{"email": "a@b.co", "hasKids": true})
	if !visible["email"] || !visible["source"] {
		t.Errorf("got %v", visible)
	}
}

func TestFormsAreStored(t *testing.T) {
	ctx := context.Background()
	d := dbtest.Empty(t)
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	form := sample()
	if err := Save(ctx, d, &form); err != nil || form.ID == "" {
		t.Fatal(form.ID, err)
	}
	found, err := BySlug(ctx, d, "apply-now")
	if err != nil || found == nil || found.ID != form.ID || found.Definition.Hidden["source"] != "Website" || !found.IsActive {
		t.Fatalf("%+v %v", found, err)
	}
	if taken, _ := SlugTaken(ctx, d, "apply-now", form.ID); taken {
		t.Error("a form's own link counted as taken")
	}
	if taken, _ := SlugTaken(ctx, d, "apply-now", ""); !taken {
		t.Error("a used link was free")
	}
	form.IsActive, form.Name = false, "Closed"
	if err := Save(ctx, d, &form); err != nil {
		t.Fatal(err)
	}
	if found, _ := ByID(ctx, d, strings.ToLower(form.ID)); found == nil || found.IsActive || found.Name != "Closed" {
		t.Fatalf("%+v", found)
	}
	if list, _ := List(ctx, d); len(list) != 1 {
		t.Fatal(list)
	}
	if err := Delete(ctx, d, form.ID); err != nil {
		t.Fatal(err)
	}
	if found, _ := ByID(ctx, d, form.ID); found != nil {
		t.Fatal("still there")
	}
}
