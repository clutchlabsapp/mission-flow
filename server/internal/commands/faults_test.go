package commands

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/connections"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/mfa"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/serve"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

const personID = "0F8FAD5B-D9CB-469F-A165-70867728950E"

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// everySecret is a database holding one of each kind of encrypted value,
// sealed with c.
func everySecret(t *testing.T, c *cipher.Cipher) *serve.Prepared {
	t.Helper()
	ctx := context.Background()
	t.Setenv("DATABASE_URL", "sqlite://"+filepath.Join(t.TempDir(), "db.sqlite"))
	p := prepared(t)
	p.Cipher = c
	d := p.DB
	_, err := d.Write.Exec(`INSERT INTO users (id, email, password_hash, name, is_admin, is_active) VALUES ($1, 'a@b.c', 'x', 'A', $2, $2)`,
		d.ID(personID), true)
	must(t, err)

	var schema meta.ObjectSchema
	must(t, json.Unmarshal([]byte(`{"apiName":"secret","label":"Secret","labelPlural":"Secrets","nameField":"name","sharingModel":"publicReadWrite",
		"fields":[{"apiName":"name","label":"Name","type":"text","indexed":true},{"apiName":"code","label":"Code","type":"text","encrypted":true}]}`), &schema))
	must(t, (objects.Admin{DB: d, Cipher: c, Log: quiet}).Create(ctx, schema))
	service := &records.Service{DB: d, Cipher: c, Caller: &auth.Context{UserID: personID, IsAdmin: true}}
	record, err := service.Create(ctx, schema, meta.Data{"name": "x", "code": "1234"}, nil)
	must(t, err)
	_, err = service.Update(ctx, schema, record.ID, meta.Data{"code": "5678"}, nil)
	must(t, err)
	p.Schemas = []meta.ObjectSchema{schema}

	var form forms.Form
	must(t, json.Unmarshal([]byte(`{"name":"Intake","slug":"intake","isActive":true,"definition":{"sections":[{"label":"You","fields":[
		{"apiName":"name","label":"Name","type":"text","encrypted":true}]}]}}`), &form))
	forms.Normalize(&form.Definition)
	must(t, forms.Save(ctx, d, &form))
	answers, err := forms.SealAnswers(c, form, meta.Data{"name": "Ann"})
	must(t, err)
	_, err = forms.Submit(ctx, d, form, answers)
	must(t, err)

	account := email.Account{Name: "Office", FromAddress: "a@example.org", Provider: email.SendGrid, Secret: "SG.key"}
	must(t, email.Store{DB: d, Cipher: c}.Save(ctx, &account))

	pay := plugins.Connection{ID: "pay", Label: "Pay", Fields: []plugins.ConnectionField{{Key: "key", Label: "Key", Secret: true}}}
	keys, err := connections.Candidate(pay, "shop", nil, map[string]string{"key": "k-1"})
	must(t, err)
	must(t, connections.Store{DB: d, Cipher: c}.Save(ctx, keys, personID))

	sealed, err := mfa.Seal(c, "JBSWY3DPEHPK3PXP")
	must(t, err)
	_, err = d.Write.Exec(`UPDATE users SET mfa_secret = $1, mfa_pending = $1, mfa_enabled_at = $2`, sealed, d.Time(time.Now()))
	must(t, err)
	return p
}

// Changing the encryption key moves every secret or none, so the old key is
// never thrown away while something still needs it.
func TestTheKeyChangesForEverythingOrNothing(t *testing.T) {
	ctx := context.Background()
	old, next := cipher.Derive(strings.Repeat("o", 40)), cipher.Derive(strings.Repeat("n", 40))
	p := everySecret(t, &cipher.Cipher{Current: old})
	rotating := &cipher.Cipher{Current: next, Previous: old}
	on := func(d *db.DB) *serve.Prepared {
		return &serve.Prepared{DB: d, Cipher: rotating, Schemas: p.Schemas}
	}
	dbtest.Take(t, p.DB).Sweep(t, dbtest.SweepOptions{Name: "rekey"}, func(d *db.DB) dbtest.Outcome {
		return dbtest.Outcome{Failed: rekey(ctx, on(d), quiet) != nil}
	})

	must(t, rekey(ctx, on(p.DB), quiet))
	for _, column := range []string{"data FROM records", "data FROM events", "COALESCE(prior, '') FROM events", "delta FROM field_history",
		"data FROM form_entries", "COALESCE(secret, '') FROM email_accounts", "secrets FROM plugin_connections",
		"mfa_secret FROM users", "mfa_pending FROM users"} {
		rows, err := p.DB.Read.Query("SELECT " + column)
		must(t, err)
		for rows.Next() {
			var text string
			must(t, rows.Scan(&text))
			if strings.Contains(text, old.ID+":") {
				t.Errorf("%s still needs the old key: %s", column, text)
			}
		}
		rows.Close()
	}
}

// Secrets neither key opens are not passed over where losing one would lock
// something out.
func TestTheKeyChangeStopsAtASecretItCannotOpen(t *testing.T) {
	ctx := context.Background()
	next := &cipher.Cipher{Current: cipher.Derive(strings.Repeat("n", 40)), Previous: cipher.Derive(strings.Repeat("p", 40))}
	for _, emptied := range []string{"UPDATE users SET mfa_secret = NULL, mfa_pending = NULL", "UPDATE users SET mfa_secret = NULL",
		"DELETE FROM plugin_connections"} {
		p := everySecret(t, &cipher.Cipher{Current: cipher.Derive(strings.Repeat("o", 40))})
		if _, err := p.DB.Write.Exec(emptied); err != nil {
			t.Fatal(err)
		}
		p.Cipher = next
		if err := rekey(ctx, p, quiet); err == nil || !strings.Contains(err.Error(), "opened with") {
			t.Errorf("%s: %v", emptied, err)
		}
		p.DB.Close()
	}
}

func TestCommandsSayWhenTheDatabaseFails(t *testing.T) {
	ctx := context.Background()
	p := everySecret(t, &cipher.Cipher{Current: cipher.Derive(strings.Repeat("k", 40))})
	log := &bytes.Buffer{}
	logger := slog.New(slog.NewTextHandler(log, &slog.HandlerOptions{Level: slog.LevelWarn}))
	on := func(d *db.DB) *serve.Prepared { return &serve.Prepared{DB: d, Cipher: p.Cipher, Schemas: p.Schemas} }
	for name, work := range map[string]func(d *db.DB) error{
		"reindex":        func(d *db.DB) error { return reindex(ctx, on(d), logger) },
		"reset-mfa":      func(d *db.DB) error { return resetMFA(ctx, on(d), "a@b.c", logger) },
		"reset-password": func(d *db.DB) error { return resetPassword(ctx, on(d), "a@b.c", io.Discard, logger) },
	} {
		dbtest.Take(t, p.DB).Sweep(t, dbtest.SweepOptions{Name: name, Finish: func(d *db.DB) string {
			if err := work(d); err != nil {
				return err.Error()
			}
			return ""
		}}, func(d *db.DB) dbtest.Outcome {
			log.Reset()
			return dbtest.Outcome{Failed: work(d) != nil, Noted: log.Len() > 0}
		})
	}
	must(t, resetMFA(ctx, p, " A@b.c ", quiet))
	if state, err := store.UserMFA(ctx, p.DB, personID); err != nil || state.Enabled() {
		t.Errorf("two-step sign-in is still on: %+v %v", state, err)
	}
	for _, email := range []string{"", "nobody@example.org"} {
		if err := resetMFA(ctx, p, email, quiet); err == nil {
			t.Errorf("reset-mfa accepted %q", email)
		}
		if err := resetPassword(ctx, p, email, io.Discard, quiet); err == nil {
			t.Errorf("reset-password accepted %q", email)
		}
	}
}

// The way back in when nobody can sign in: a new password, shown once, that
// works, with two-step sign-in left on and every session ended.
func TestResettingAPasswordOnTheCommandLine(t *testing.T) {
	ctx := context.Background()
	p := everySecret(t, &cipher.Cipher{Current: cipher.Derive(strings.Repeat("k", 40))})
	must(t, store.CreateSession(ctx, p.DB, "old", personID, time.Now().Add(time.Hour)))
	var out, log bytes.Buffer
	must(t, resetPassword(ctx, p, " A@b.c ", &out, slog.New(slog.NewTextHandler(&log, nil))))
	shown := regexp.MustCompile(`a@b\.c: (\S+)`).FindStringSubmatch(out.String())
	user, err := store.UserByEmail(ctx, p.DB, "a@b.c")
	must(t, err)
	if shown == nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(shown[1])) != nil {
		t.Fatalf("the password shown doesn't work: %s", out.String())
	}
	if strings.Contains(log.String(), shown[1]) {
		t.Error("the password is in the log")
	}
	if session, _ := store.SessionByToken(ctx, p.DB, "old"); session != nil || !user.MFAEnabled {
		t.Errorf("session %v, two-step sign-in %v", session, user.MFAEnabled)
	}
	_, err = p.DB.Write.Exec(`UPDATE users SET is_active = $1`, false)
	must(t, err)
	must(t, resetPassword(ctx, p, "a@b.c", io.Discard, slog.New(slog.NewTextHandler(&log, nil))))
	if !strings.Contains(log.String(), "turned off") {
		t.Error("nothing says the account is turned off")
	}
}

func TestCommandsRefuseWhatTheyCannotDo(t *testing.T) {
	t.Setenv("DATABASE_URL", "sqlite://"+filepath.Join(t.TempDir(), "db.sqlite"))
	if err := command(t, "rekey"); err == nil {
		t.Error("rekey ran without a key")
	}
	if err := command(t, "nonsense"); err == nil {
		t.Error("an unknown command ran")
	}
	t.Setenv("ENCRYPTION_KEY", "short")
	if err := command(t, "migrate"); err == nil {
		t.Error("ran with a key too short to use")
	}
	if code := Run("seed", []string{"--colour"}); code == 0 {
		t.Error("a failure exited as a success")
	}
	if code := Run("migrate", nil); code == 0 {
		t.Error("a bad key exited as a success")
	}
}
