package forms

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
)

// secret is the sample form with the applicant's name and each child's
// name encrypted.
func secret(t *testing.T) Form {
	t.Helper()
	form := sample(t)
	for si := range form.Definition.Sections {
		for qi := range form.Definition.Sections[si].Fields {
			q := &form.Definition.Sections[si].Fields[qi]
			switch q.APIName {
			case "name":
				q.Encrypted = true
			case "kids":
				q.Fields[0].Encrypted = true
			}
		}
	}
	Normalize(&form.Definition)
	return form
}

func TestOnlyTextAnswersCanBeEncrypted(t *testing.T) {
	form := secret(t)
	if err := Validate(form); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(form.Definition.Encrypted(), ","); got != "name,kids.name" {
		t.Errorf("encrypted %s", got)
	}
	form.Definition.Sections[0].Fields[3].Fields[1].Encrypted = true
	if got := reason(Validate(form)); !strings.Contains(got, "'Age' in 'Children' cannot be encrypted") {
		t.Errorf("a number column: %q", got)
	}
	form = secret(t)
	form.Definition.Sections[0].Fields[2].Encrypted = true
	if got := reason(Validate(form)); !strings.Contains(got, "'Has children' cannot be encrypted") {
		t.Errorf("a checkbox: %q", got)
	}
}

// stored is every copy of the form's answers in the database as written:
// the entries' and the change feed's.
func stored(t *testing.T, d *db.DB) string {
	t.Helper()
	var all []string
	for _, query := range []string{`SELECT data FROM form_entries`, `SELECT data FROM events`} {
		rows, err := d.Read.Query(query)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var data string
			rows.Scan(&data)
			all = append(all, data)
		}
		rows.Close()
	}
	return strings.Join(all, "\n")
}

func TestEncryptedAnswersAreStoredSealedAndFollowTheForm(t *testing.T) {
	ctx := context.Background()
	d := dbtest.Empty(t)
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	old := &cipher.Cipher{Current: cipher.Derive("the first key, which is long enough")}
	form := secret(t)
	if err := Save(ctx, d, &form); err != nil {
		t.Fatal(err)
	}
	answers := meta.Data{"name": "Ann Secret", "email": "ann@example.com",
		"kids": []any{map[string]any{"name": "Kid Secret", "age": 4.0}}}
	sealed, err := SealAnswers(old, form, answers)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Submit(ctx, d, form, sealed); err != nil {
		t.Fatal(err)
	}
	all := stored(t, d)
	if strings.Contains(all, "Secret") || !strings.Contains(all, "ann@example.com") {
		t.Fatalf("stored: %s", all)
	}
	entries, _, _ := Entries(ctx, d, form.ID, EntryQuery{PageSize: 10})
	opened := OpenAnswers(old, form, entries[0].Data)
	kid := opened["kids"].([]any)[0].(map[string]any)
	if opened["name"] != "Ann Secret" || kid["name"] != "Kid Secret" || kid["age"] != 4.0 {
		t.Fatalf("opened %v", opened)
	}
	// Bound to its form: another form's id does not open it.
	if other := OpenAnswers(old, Form{ID: "other", Definition: form.Definition}, entries[0].Data); other["name"] == "Ann Secret" {
		t.Error("opened under another form")
	}

	// Switching the name off and the email on rewrites what is stored.
	// The builder sends a whole new definition, so nothing is shared.
	var previous Definition
	raw, _ := json.Marshal(form.Definition)
	json.Unmarshal(raw, &previous)
	form.Definition.Sections[0].Fields[0].Encrypted = false
	form.Definition.Sections[0].Fields[1].Encrypted = true
	encrypt, decrypt := Toggled(previous, form.Definition)
	if strings.Join(encrypt, ",") != "email" || strings.Join(decrypt, ",") != "name" {
		t.Fatalf("toggled %v %v", encrypt, decrypt)
	}
	err = Save(ctx, d, &form, func(tx *sql.Tx) error {
		n, err := Reseal(ctx, tx, d, old, form.ID, encrypt, decrypt)
		if n != 2 {
			t.Errorf("resealed %d rows", n)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	all = stored(t, d)
	if !strings.Contains(all, "Ann Secret") || strings.Contains(all, "ann@example.com") || strings.Contains(all, "Kid Secret") {
		t.Fatalf("after the switch: %s", all)
	}

	// A new key moves every sealed answer onto it.
	rotated := &cipher.Cipher{Current: cipher.Derive("the second key, also long enough"), Previous: old.Current}
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := Rekey(ctx, tx, d, rotated, []Form{form}); err != nil || n != 2 {
		t.Fatalf("rekeyed %d %v", n, err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	fresh := &cipher.Cipher{Current: rotated.Current}
	entries, _, _ = Entries(ctx, d, form.ID, EntryQuery{PageSize: 10})
	opened = OpenAnswers(fresh, form, entries[0].Data)
	if opened["email"] != "ann@example.com" || opened["kids"].([]any)[0].(map[string]any)["name"] != "Kid Secret" {
		t.Errorf("under the new key alone: %v", opened)
	}
	var event string
	d.Read.QueryRow(`SELECT data FROM events`).Scan(&event)
	var data meta.Data
	json.Unmarshal([]byte(event), &data)
	if got := OpenEvent(fresh, form, data)["answers"].(map[string]any)["email"]; got != "ann@example.com" {
		t.Errorf("the feed's copy: %v", got)
	}
}
