package forms

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
)

func ptr[T any](v T) *T { return &v }

// sample is a form as the builder sends it, so the test also proves the
// JSON shape: showWhen beside each question's field settings.
func sample(t *testing.T) Form {
	t.Helper()
	var definition Definition
	err := json.Unmarshal([]byte(`{"title":"Apply","statuses":[" New ","In review","","Done"],"sections":[{"fields":[
		{"apiName":"name","label":"Name","type":"text","required":true,"unique":true},
		{"apiName":"email","label":"Email","type":"email","required":true},
		{"apiName":"hasKids","label":"Has children","type":"checkbox"},
		{"apiName":"kids","label":"Children","type":"repeat","required":true,"hiddenWhen":"NOT(hasKids)","fields":[
			{"apiName":"name","label":"Name","type":"text","required":true},
			{"apiName":"age","label":"Age","type":"number","minValue":0}]},
		{"apiName":"agree","label":"I agree","type":"checkbox","required":true},
		{"apiName":"size","label":"Size","type":"picklist","defaultValue":"m","picklistValues":[
			{"value":"m","label":"M","active":true},{"value":"l","label":"L","active":true}]}]}]}`), &definition)
	if err != nil {
		t.Fatal(err)
	}
	form := Form{Name: "Apply", Slug: "apply-now", IsActive: true, Definition: definition}
	Normalize(&form.Definition)
	return form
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

func TestNormalizeTidiesStatusesAndDropsObjectSettings(t *testing.T) {
	form := sample(t)
	if got := strings.Join(form.Definition.Statuses, ","); got != "New,In review,Done" {
		t.Errorf("statuses %s", got)
	}
	if q, _ := form.Definition.Question("name"); q.Unique {
		t.Error("unique was kept")
	}
	if q, _ := form.Definition.Question("kids"); q.HiddenWhen == nil || *q.HiddenWhen != "NOT(hasKids)" || len(q.Fields) != 2 || q.FieldDef.Fields != nil {
		t.Errorf("the rules or columns were lost: %+v", q)
	}
	empty := Definition{}
	Normalize(&empty)
	if len(empty.Statuses) != 1 || empty.Statuses[0] != DefaultStatus {
		t.Errorf("a form without statuses: %v", empty.Statuses)
	}
}

func TestValidateAcceptsAGoodForm(t *testing.T) {
	if err := Validate(sample(t)); err != nil {
		t.Fatal(err)
	}
}

func TestValidateRefusesFormsThatCannotWork(t *testing.T) {
	question := func(f *Form, i int) *Question { return &f.Definition.Sections[0].Fields[i] }
	cases := map[string]struct {
		change func(*Form)
		want   string
	}{
		"slug":          {func(f *Form) { f.Slug = "-Bad" }, "The link"},
		"no title":      {func(f *Form) { f.Definition.Title = " " }, "needs a title"},
		"no questions":  {func(f *Form) { f.Definition.Sections = nil }, "at least one question"},
		"twice":         {func(f *Form) { question(f, 1).APIName = "name" }, "Duplicate field 'name'"},
		"lookup":        {func(f *Form) { question(f, 1).Type = meta.TypeReference }, "'Email' needs an object to look up"},
		"row lookup":    {func(f *Form) { question(f, 3).Fields[0].Type = meta.TypeReference }, "'Name' in 'Children' needs an object to look up"},
		"bad condition": {func(f *Form) { question(f, 3).HiddenWhen = ptr("hasKids AND") }, "Hidden when on 'Children': Syntax error"},
		"reads unasked": {func(f *Form) { question(f, 3).HiddenWhen = ptr("pets > 0") }, "reads 'pets', which it cannot see"},
		"reads itself":  {func(f *Form) { question(f, 3).RequiredWhen = ptr("COUNT(kids) = 0") }, "Required when on 'Children' cannot read its own answer"},
		"row reads row": {func(f *Form) { question(f, 3).Fields[1].RequiredWhen = ptr("name = 'x' AND hasKids") }, ""},
		"row reads calc": {func(f *Form) {
			question(f, 3).Fields[1].HiddenWhen = ptr("kids")
		}, "Hidden when on 'Age' in 'Children' reads 'kids', which it cannot see"},
		"width":        {func(f *Form) { question(f, 0).Width = 5 }, "'Name' must take a quarter"},
		"status twice": {func(f *Form) { f.Definition.Statuses = []string{"New", "new"} }, "listed twice"},
		"long status":  {func(f *Form) { f.Definition.Statuses = []string{strings.Repeat("x", 41)} }, "longer than 40"},
		"confirm to a name": {func(f *Form) {
			f.Definition.ConfirmationEmail = &ConfirmationEmail{AccountID: "a", ToQuestion: "name", Subject: "Thanks", Body: "Got it"}
		}, "the email question"},
		"confirm with no subject": {func(f *Form) {
			f.Definition.ConfirmationEmail = &ConfirmationEmail{AccountID: "a", ToQuestion: "email", Subject: "Hi\nBcc: x", Body: "Got it"}
		}, "one-line subject"},
		"confirm from nowhere": {func(f *Form) {
			f.Definition.ConfirmationEmail = &ConfirmationEmail{ToQuestion: "email", Subject: "Thanks", Body: "Got it"}
		}, "email account"},
		"confirm well": {func(f *Form) {
			f.Definition.ConfirmationEmail = &ConfirmationEmail{AccountID: "a", ToQuestion: "email", Subject: "Thanks", Body: "Got it"}
		}, ""},
	}
	for name, c := range cases {
		form := sample(t)
		c.change(&form)
		if got := reason(Validate(form)); c.want == "" && got != "" || !strings.Contains(got, c.want) {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
}

func TestAnswersKeepOnlyWhatWasAsked(t *testing.T) {
	data, err := Answers(sample(t).Definition, map[string]any{
		"name": "Ann", "email": " Ann@Example.org ", "hasKids": false, "agree": "yes",
		"kids":   []any{map[string]any{"name": "Bo"}},
		"status": "Done", "extra": "x",
	}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(data)
	// kids is not asked while hasKids is unticked; status and extra are not
	// questions; size, not sent, takes its default.
	if string(encoded) != `{"agree":true,"email":"ann@example.org","hasKids":false,"name":"Ann","size":"m"}` {
		t.Errorf("got %s", encoded)
	}
}

func TestAnswersReportEveryProblemAtOnce(t *testing.T) {
	_, err := Answers(sample(t).Definition, map[string]any{"name": " ", "email": "nope", "hasKids": true, "size": "xl"}, nil, nil)
	want := "Name is required; Email must be a valid email address; Children is required; I agree is required; xl is not a valid value for Size"
	if got := reason(err); got != want {
		t.Errorf("got %q", got)
	}
}

func TestVisibleFollowsChainsOfConditions(t *testing.T) {
	var definition Definition
	json.Unmarshal([]byte(`{"title":"T","sections":[{"fields":[
		{"apiName":"email","label":"Email","type":"email","hiddenWhen":"NOT(hasKids)"},
		{"apiName":"hasKids","label":"Has children","type":"checkbox"},
		{"apiName":"source","label":"Source","type":"text","hiddenWhen":"ISBLANK(email)"}]}]}`), &definition)
	// email is filled in but not asked, so source, which depends on it, is
	// not asked either.
	visible := Visible(definition, map[string]any{"email": "a@b.co", "hasKids": false}, nil, nil)
	if visible["email"] || visible["source"] || !visible["hasKids"] {
		t.Errorf("got %v", visible)
	}
	visible = Visible(definition, map[string]any{"email": "a@b.co", "hasKids": true}, nil, nil)
	if !visible["email"] || !visible["source"] {
		t.Errorf("got %v", visible)
	}
}

func TestFormsAndEntriesAreStoredAndFed(t *testing.T) {
	ctx := context.Background()
	d := dbtest.Empty(t)
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	form := sample(t)
	if err := Save(ctx, d, &form); err != nil || form.ID == "" {
		t.Fatal(form.ID, err)
	}
	found, err := BySlug(ctx, d, "apply-now")
	if err != nil || found == nil || found.ID != form.ID || len(found.Definition.Questions()) != 6 || !found.IsActive {
		t.Fatalf("%+v %v", found, err)
	}
	if taken, _ := SlugTaken(ctx, d, "apply-now", form.ID); taken {
		t.Error("a form's own link counted as taken")
	}
	if taken, _ := SlugTaken(ctx, d, "apply-now", ""); !taken {
		t.Error("a used link was free")
	}

	entry, err := Submit(ctx, d, form, meta.Data{"name": "Ann"})
	if err != nil || entry.Status != "New" {
		t.Fatal(entry, err)
	}
	Submit(ctx, d, form, meta.Data{"name": "Bo"})
	admin := "53C3EFEC-7174-4420-A824-936401FD9826"
	if err := SetStatus(ctx, d, form, &entry, "Done", auth.Actor{Kind: auth.ActorUser, ID: &admin}); err != nil {
		t.Fatal(err)
	}
	done, total, err := Entries(ctx, d, form.ID, EntryQuery{Status: "Done", PageSize: 10})
	if err != nil || total != 1 || done[0].Data["name"] != "Ann" || *done[0].UpdatedBy != admin {
		t.Fatalf("%+v %d %v", done, total, err)
	}
	if counts, _ := EntryCounts(ctx, d); counts[form.ID] != 2 {
		t.Errorf("counts %v", counts)
	}
	if err := DeleteEntry(ctx, d, form, entry, auth.Actor{Kind: auth.ActorUser, ID: &admin}); err != nil {
		t.Fatal(err)
	}
	if gone, _ := EntryByID(ctx, d, form.ID, entry.ID); gone != nil {
		t.Error("entry still there")
	}

	// Every change went to the feed: two submissions by guests, a status
	// change by the admin with the old status, and a delete.
	rows, err := d.Read.Query(`SELECT type, actor_kind, prior FROM events WHERE object_api_name = $1 ORDER BY id`, EventObject)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for rows.Next() {
		var kind, actor string
		var prior *string
		rows.Scan(&kind, &actor, &prior)
		line := kind + " by " + actor
		if prior != nil {
			// Postgres writes JSON back with its own spacing.
			var value map[string]any
			json.Unmarshal([]byte(*prior), &value)
			line += " from " + value["status"].(string)
		}
		got = append(got, line)
	}
	rows.Close()
	if strings.Join(got, "; ") != `created by guest; created by guest; updated by user from New; deleted by user` {
		t.Errorf("feed: %v", got)
	}

	if err := Delete(ctx, d, form.ID); err != nil {
		t.Fatal(err)
	}
	if _, total, _ := Entries(ctx, d, form.ID, EntryQuery{}); total != 0 {
		t.Error("a deleted form's entries stayed")
	}
}

func TestCheckChangeKeepsAnsweredQuestionsTheirKind(t *testing.T) {
	before := sample(t).Definition
	after := sample(t).Definition
	after.Sections[0].Fields[2].Type = meta.TypeText
	if err := CheckChange(before, after, 0); err != nil {
		t.Errorf("no entries yet: %v", err)
	}
	if got := reason(CheckChange(before, after, 1)); !strings.Contains(got, "'Has children' already has answers") {
		t.Errorf("got %q", got)
	}
	after = sample(t).Definition
	after.Sections[0].Fields[3].Fields[1].Type = meta.TypeText
	if got := reason(CheckChange(before, after, 1)); !strings.Contains(got, "'Age' in 'Children'") {
		t.Errorf("row field: %q", got)
	}
}
