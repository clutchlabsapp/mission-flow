package records

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/formula"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

var people = meta.ObjectSchema{
	APIName: "person", NameField: "name",
	Fields: []meta.FieldDef{
		{APIName: "name", Label: "Name", Type: meta.TypeText, Required: true},
		{APIName: "email", Label: "Email", Type: meta.TypeEmail, Unique: true},
		{APIName: "age", Label: "Age", Type: meta.TypeNumber},
		{APIName: "status", Label: "Status", Type: meta.TypeText, DefaultValue: "new"},
		{APIName: "employer", Label: "Employer", Type: meta.TypeReference, ReferenceTo: ptr("company")},
		{APIName: "number", Label: "Number", Type: meta.TypeAutoNumber},
		{APIName: "label", Label: "Label", Type: meta.TypeFormula, Formula: ptr("name")},
	},
	ValidationRules: []meta.ValidationRule{
		{APIName: "adult", Label: "Adult", Condition: "NOT(ISBLANK(age)) AND age < 18", ErrorMessage: "Must be an adult", ErrorField: ptr("age"), Active: true},
		{APIName: "off", Label: "Off", Condition: "TRUE", ErrorMessage: "never", Active: false},
		{APIName: "self", Label: "Self", Condition: "name = $User.name", ErrorMessage: "Not you", Active: true},
	},
}

func validator(d *db.DB) Validator {
	return Validator{Schema: people, Dialect: Dialect{Flavor: d.Flavor}, DB: d.Read}
}

var ada = formula.User{ID: "U", Name: "Ada"}

// messages is what a failed validation said, joined.
func messages(t *testing.T, err error) string {
	t.Helper()
	var failure api.ValidationFailure
	if !errors.As(err, &failure) {
		t.Fatalf("not a validation failure: %v", err)
	}
	var out []string
	for _, e := range failure.Errors {
		field := "-"
		if e.Field != nil {
			field = *e.Field
		}
		out = append(out, field+": "+e.Message)
	}
	return strings.Join(out, " | ")
}

func TestValidateCreateFillsDefaultsAndDropsComputed(t *testing.T) {
	d := testdb.Migrated(t)
	got, err := validator(d).Validate(context.Background(),
		meta.Data{"name": "Grace", "age": "40", "number": "7", "label": "x", "unknown": 1.0}, nil, "", ada)
	if err != nil {
		t.Fatal(err)
	}
	want := meta.Data{"name": "Grace", "email": nil, "age": 40.0, "status": "new", "employer": nil}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("values = %#v", got)
	}
}

func TestValidateReportsEveryBadFieldAtOnce(t *testing.T) {
	d := testdb.Migrated(t)
	_, err := validator(d).Validate(context.Background(), meta.Data{"age": "old", "email": "nope"}, nil, "", ada)
	if got := messages(t, err); got != "email: Email must be a valid email address | age: Age must be a number | name: Name is required" {
		t.Errorf("errors = %s", got)
	}
}

func TestValidateUpdateLeavesUntouchedFields(t *testing.T) {
	d := testdb.Migrated(t)
	existing := meta.Data{"name": "Grace", "age": 40.0, "status": "done", "number": "P-1"}
	got, err := validator(d).Validate(context.Background(), meta.Data{"age": 41.0}, existing, db.NewID(), ada)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, meta.Data{"name": "Grace", "age": 41.0, "status": "done", "number": "P-1"}) {
		t.Errorf("values = %#v", got)
	}
	if existing["age"] != 40.0 {
		t.Error("existing values were changed")
	}
	_, err = validator(d).Validate(context.Background(), meta.Data{"name": " "}, existing, db.NewID(), ada)
	if got := messages(t, err); got != "name: Name is required" {
		t.Errorf("errors = %s", got)
	}
}

func TestValidateChecksUniquenessAmongLiveRecords(t *testing.T) {
	d := testdb.Migrated(t)
	taken := db.NewID()
	exec(t, d, `INSERT INTO records (id, object_api_name, data) VALUES ($1, 'person', $2)`, taken, `{"email":"ada@example.org"}`)
	exec(t, d, `INSERT INTO records (id, object_api_name, data, deleted_at) VALUES ($1, 'person', $2, $3)`,
		db.NewID(), `{"email":"gone@example.org"}`, d.Time(timeNow()))
	ctx := context.Background()
	_, err := validator(d).Validate(ctx, meta.Data{"name": "X", "email": "ADA@example.org"}, nil, "", ada)
	if got := messages(t, err); got != "email: Email must be unique; 'ada@example.org' is already used" {
		t.Errorf("errors = %s", got)
	}
	if _, err := validator(d).Validate(ctx, meta.Data{"email": "ada@example.org"}, meta.Data{"name": "X"}, taken, ada); err != nil {
		t.Errorf("a record clashed with itself: %v", err)
	}
	if _, err := validator(d).Validate(ctx, meta.Data{"name": "X", "email": "gone@example.org"}, nil, "", ada); err != nil {
		t.Errorf("a deleted record held its value: %v", err)
	}
}

func TestValidateChecksReferencesPointAtLiveRecords(t *testing.T) {
	d := testdb.Migrated(t)
	company, person, deleted := db.NewID(), db.NewID(), db.NewID()
	exec(t, d, `INSERT INTO records (id, object_api_name, data) VALUES ($1, 'company', '{}')`, company)
	exec(t, d, `INSERT INTO records (id, object_api_name, data) VALUES ($1, 'person', '{}')`, person)
	exec(t, d, `INSERT INTO records (id, object_api_name, data, deleted_at) VALUES ($1, 'company', '{}', $2)`, deleted, d.Time(timeNow()))
	ctx := context.Background()
	if _, err := validator(d).Validate(ctx, meta.Data{"name": "X", "employer": strings.ToLower(company)}, nil, "", ada); err != nil {
		t.Errorf("live company refused: %v", err)
	}
	for _, id := range []string{person, deleted, db.NewID()} {
		_, err := validator(d).Validate(ctx, meta.Data{"name": "X", "employer": id}, nil, "", ada)
		if got := messages(t, err); got != "employer: Employer points to a record that does not exist" {
			t.Errorf("errors = %s", got)
		}
	}
}

func TestValidateRunsActiveRulesAsTheUser(t *testing.T) {
	d := testdb.Migrated(t)
	_, err := validator(d).Validate(context.Background(), meta.Data{"name": "Ada", "age": 12.0}, nil, "", ada)
	if got := messages(t, err); got != "age: Must be an adult | -: Not you" {
		t.Errorf("errors = %s", got)
	}
	broken := people
	broken.ValidationRules = []meta.ValidationRule{{Label: "Broken", Condition: "NOPE(1)", ErrorMessage: "x", Active: true}}
	_, err = Validator{Schema: broken, Dialect: Dialect{Flavor: d.Flavor}, DB: d.Read}.Validate(
		context.Background(), meta.Data{"name": "Grace"}, nil, "", ada)
	if got := messages(t, err); !strings.HasPrefix(got, "-: Validation rule 'Broken' could not be evaluated: ") {
		t.Errorf("errors = %s", got)
	}
}

// A rule reads related records with full access, so it holds even for
// someone who cannot see what it tests.
func TestRulesReadRelatedRecordsWhateverTheUserMaySee(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	contact := f.schemas["contact"]
	contact.ValidationRules = []meta.ValidationRule{
		{APIName: "silver", Label: "Silver", Condition: "account.tier = 'silver'", ErrorMessage: "Silver accounts take no contacts", Active: true},
		{APIName: "pin", Label: "PIN", Condition: "account.pin = '0000'", ErrorMessage: "Locked", Active: true},
	}
	// Me cannot see tiers, nor Globex, which is private to someone else.
	s := f.as(meID, nil)
	_, err := s.Create(ctx, contact, meta.Data{"name": "Cy", "account": f.theirs}, nil)
	// ... but does not say why: its own message would tell them the tier.
	if got := messages(t, err); got != "-: "+HiddenRuleMessage {
		t.Errorf("errors = %s", got)
	}
	// Someone who can see what it reads gets its message.
	admin := &Service{DB: f.d, Cipher: testCipher, Caller: &auth.Context{UserID: meID, IsAdmin: true}}
	_, err = admin.Create(ctx, contact, meta.Data{"name": "Cy", "account": f.theirs}, nil)
	if got := messages(t, err); got != "-: Silver accounts take no contacts" {
		t.Errorf("admin errors = %s", got)
	}
	di, err := s.Create(ctx, contact, meta.Data{"name": "Di", "account": f.mine}, nil)
	if err != nil {
		t.Fatalf("a gold account was refused: %v", err)
	}
	if _, err := s.Create(ctx, contact, meta.Data{"name": "Ed"}, nil); err != nil {
		t.Errorf("no account reads as blank: %v", err)
	}
	// Encrypted answers are opened before the rule reads them.
	contact.ValidationRules[1].Condition = "account.pin = '1234'"
	_, err = s.Update(ctx, contact, di.ID, meta.Data{"name": "Di B"}, nil)
	if got := messages(t, err); got != "-: Locked" {
		t.Errorf("errors = %s", got)
	}
}

// A rule that reads a record the person saving may not see, through a field
// they could otherwise read, gives its verdict but not its message.
func TestRulesSayNothingAboutRecordsTheUserCannotSee(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	contact := f.schemas["contact"]
	contact.ValidationRules = []meta.ValidationRule{
		{APIName: "named", Label: "Named", Condition: "NOT(ISBLANK(account.name))", ErrorMessage: "The account has a name", Active: true},
	}
	s := f.as(meID, nil)
	_, err := s.Create(ctx, contact, meta.Data{"name": "Cy", "account": f.theirs}, nil)
	if got := messages(t, err); got != "-: "+HiddenRuleMessage {
		t.Errorf("another owner's private account = %s", got)
	}
	_, err = s.Create(ctx, contact, meta.Data{"name": "Cy", "account": f.mine}, nil)
	if got := messages(t, err); got != "-: The account has a name" {
		t.Errorf("their own account = %s", got)
	}
}
