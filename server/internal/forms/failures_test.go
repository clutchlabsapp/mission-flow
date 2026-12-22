package forms

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
)

func TestQuestionsThatMakeNoSenseAreRefused(t *testing.T) {
	for _, wrong := range []string{`"label":5`, `"hiddenWhen":5`, `"lookup":5`} {
		question := `{"apiName":"a","type":"text","label":"A",` + wrong + `}`
		if json.Unmarshal([]byte(question), new(Question)) == nil {
			t.Errorf("a question with %s was read", wrong)
		}
		if json.Unmarshal([]byte(question), new(Column)) == nil {
			t.Errorf("a column with %s was read", wrong)
		}
	}
}

func TestAReportRefusesFiltersSortsAndTotalsItCannotWorkOut(t *testing.T) {
	definition, entries := orders(t)
	lines := "lines"
	for what, change := range map[string]func(*meta.ViewDef){
		"an unknown comparison": func(v *meta.ViewDef) {
			v.Filters = []meta.ViewFilter{{Field: "customer", Op: "sounds_like", Value: "x"}}
		},
		"a date test of a name": func(v *meta.ViewDef) {
			v.Filters = []meta.ViewFilter{{Field: "customer", Op: meta.OpLastDays, Value: 5.0}}
		},
		"a sort by rows":     func(v *meta.ViewDef) { v.Sorts = []meta.ViewSort{{Field: "lines"}} },
		"a summary by rows":  func(v *meta.ViewDef) { v.SummarizeBy = []string{"lines"} },
		"a total of rows":    func(v *meta.ViewDef) { v.Aggregates = []meta.ViewAggregate{{Function: meta.AggSum, Field: &lines}} },
		"a total of nothing": func(v *meta.ViewDef) { v.Aggregates = []meta.ViewAggregate{{Function: meta.AggSum}} },
	} {
		view := perRow("customer")
		view.Form.Rows = ""
		change(&view)
		if _, _, err := Report(definition, entries, view, "", nil, 1); err == nil {
			t.Errorf("%s was accepted", what)
		}
	}
}

// Without a key, an answer is never stored bare, a switch to encrypted is
// never half made, and a change of key stops.
func TestAnswersAreNeverSealedWithoutAKey(t *testing.T) {
	ctx := context.Background()
	d := dbtest.Empty(t)
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	form := secret(t)
	if err := Save(ctx, d, &form); err != nil {
		t.Fatal(err)
	}
	none := &cipher.Cipher{}
	for _, answers := range []meta.Data{{"name": "Ann"}, {"kids": []any{map[string]any{"name": "Kid"}}}} {
		if _, err := SealAnswers(none, form, answers); err == nil {
			t.Errorf("%v went unsealed", answers)
		}
	}
	key := &cipher.Cipher{Current: cipher.Derive("a key which is quite long enough")}
	sealed, err := SealAnswers(key, form, meta.Data{"name": "Ann", "email": "ann@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Submit(ctx, d, form, sealed); err != nil {
		t.Fatal(err)
	}
	// Once from the entry itself, then from the change feed alone.
	for _, from := range []string{"the entry", "the change feed"} {
		tx, err := d.Write.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Reseal(ctx, tx, d, none, form.ID, []string{"email"}, nil); err == nil {
			t.Errorf("%s was encrypted without a key", from)
		}
		if _, err := Rekey(ctx, tx, d, &cipher.Cipher{Previous: key.Current}, []Form{form}); err == nil {
			t.Errorf("%s moved to no key", from)
		}
		tx.Rollback()
		if _, err := d.Write.Exec(`DELETE FROM form_entries`); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := d.Write.Exec(`UPDATE forms SET access_rules = '"nonsense"'`); err != nil {
		t.Fatal(err)
	}
	if _, err := ByID(ctx, d, form.ID); err == nil {
		t.Error("a form whose access rules can't be read was opened")
	}
}

func TestFormulasThatCannotBeWorkedOutGiveNoAnswer(t *testing.T) {
	bad := "1 +"
	if got := calculate(meta.FieldDef{Type: meta.TypeFormula, Formula: &bad}, nil); got != nil {
		t.Errorf("got %v", got)
	}
	f := withAmount(t)
	f.Definition.Payment = &Payment{PluginID: "shop", Currency: "USD", AmountQuestion: "gift", Minimum: "lots", Description: "x"}
	if got := reason(Validate(f)); !strings.Contains(got, "limit") {
		t.Errorf("a limit that isn't an amount: %q", got)
	}
	if err := checkExpr("Calculation 'A'", "NOSUCH(1)", "a", scope{}, nil); err == nil {
		t.Error("a function that doesn't exist was accepted")
	}
}

func TestABrokenFormulaIsNotSearched(t *testing.T) {
	bad := "1 +"
	schema := meta.ObjectSchema{APIName: "person", NameField: "title", Fields: []meta.FieldDef{{APIName: "title", Type: meta.TypeFormula, Formula: &bad}}}
	if got := (Picker{}).Searched(schema); len(got) != 0 {
		t.Errorf("searches %v", got)
	}
}
