package email

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

// Secrets are never stored bare, and never lost in changing keys.
func TestSecretsNeedAKey(t *testing.T) {
	ctx := context.Background()
	d := testdb.Migrated(t)
	bare := Store{DB: d, Cipher: &cipher.Cipher{}}
	if err := bare.Save(ctx, &Account{}); err == nil {
		t.Error("saved an account with nothing in it")
	}
	withPassword := smtpAccount()
	signedIn := Account{Name: "Google", FromAddress: "team@example.org", Provider: Gmail, Settings: Settings{ClientID: "c"}, RefreshToken: "r"}
	for _, a := range []Account{withPassword, signedIn} {
		if err := bare.Save(ctx, &a); err == nil {
			t.Errorf("%s saved without a key", a.Name)
		}
	}
	if err := bare.SaveSignIn(ctx, db.NewID(), "r", "team@example.org"); err == nil {
		t.Error("kept a sign-in without a key")
	}
	// Each secret in turn, with only the old key to hand.
	for _, a := range []Account{withPassword, signedIn} {
		if _, err := d.Write.Exec(`DELETE FROM email_accounts`); err != nil {
			t.Fatal(err)
		}
		if err := (Store{DB: d, Cipher: testKey("o")}).Save(ctx, &a); err != nil {
			t.Fatal(err)
		}
		tx, err := d.Write.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Rekey(ctx, tx, d, &cipher.Cipher{Previous: testKey("o").Current}); err == nil {
			t.Errorf("%s moved to no key", a.Name)
		}
		tx.Rollback()
	}
}

func TestSendingSaysWhatIsWrong(t *testing.T) {
	ctx := context.Background()
	server := &fakeSMTP{}
	sender := SMTPSender{Dial: server.dial}
	good := Account{Name: "Relay", FromAddress: "hello@example.org", Provider: SMTP, Settings: Settings{Host: "localhost", Port: 25, Security: NoTLS}}
	noHost := good
	noHost.Settings.Host = ""
	badFrom, badTo := message(), message()
	badFrom.FromAddress, badTo.ToAddress = "nobody", "nobody"
	for what, try := range map[string]func() error{
		"no host":  func() error { return sender.Send(ctx, noHost, message()) },
		"bad from": func() error { return sender.Send(ctx, good, badFrom) },
		"bad to":   func() error { return sender.Send(ctx, good, badTo) },
	} {
		if _, permanent := try().(PermanentError); !permanent {
			t.Errorf("%s would be tried again", what)
		}
	}

	// A sign-in service that is down is tried again later.
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(503) }))
	defer down.Close()
	signed := Account{ID: db.NewID(), Name: "Microsoft", FromAddress: "team@example.org", Provider: Office365, Settings: Settings{ClientID: "c"},
		Secret: "s", RefreshToken: "r", ConnectedAs: "team@example.org"}
	sender.SignIns = &SignIns{Endpoint: &oauth2.Endpoint{TokenURL: down.URL, AuthStyle: oauth2.AuthStyleInParams}}
	err := sender.Send(ctx, signed, message())
	if _, permanent := err.(PermanentError); err == nil || permanent {
		t.Errorf("a service that is down: %v", err)
	}
	if got := SignedInAs((&oauth2.Token{}).WithExtra(map[string]any{"id_token": "a.!!.c"})); got != "" {
		t.Errorf("read %q from nonsense", got)
	}
}

func TestTheOutboxReportsADatabaseFailure(t *testing.T) {
	ctx := context.Background()
	tokens := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"access_token":"a","token_type":"Bearer","expires_in":3600,"refresh_token":"new"}`))
	}))
	defer tokens.Close()
	w, account, _ := worker(t, &fakeSender{})
	m := Message{AccountID: &account.ID, FromAddress: account.FromAddress, ToAddress: "ada@example.org", Subject: "Hi", Body: "Hi",
		Attachments: []Attachment{{Filename: "a.txt", ContentType: "text/plain", Data: []byte("a")}}}
	if err := Queue(ctx, w.Outbox.DB.Write, w.Outbox.DB.Flavor, &m); err != nil {
		t.Fatal(err)
	}
	if err := w.Outbox.MarkFailed(ctx, m.ID, "no", nil, time.Now()); err != nil {
		t.Fatal(err)
	}
	signed := account
	signed.RefreshToken = "old"
	sweep := func(name string, work func(d *db.DB) error) {
		t.Helper()
		dbtest.Take(t, w.Outbox.DB).Sweep(t, dbtest.SweepOptions{Name: name}, func(d *db.DB) dbtest.Outcome {
			return dbtest.Outcome{Failed: work(d) != nil}
		})
	}
	sweep("reading attachments", func(d *db.DB) error { _, err := Outbox{DB: d}.Attachments(ctx, m.ID); return err })
	sweep("reading a message", func(d *db.DB) error { _, err := Outbox{DB: d}.Message(ctx, m.ID); return err })
	sweep("retrying", func(d *db.DB) error { return Outbox{DB: d}.Retry(ctx, m.ID) })
	sweep("keeping a new sign-in", func(d *db.DB) error {
		s := &SignIns{Store: Store{DB: d, Cipher: testKey("k")}, Endpoint: &oauth2.Endpoint{TokenURL: tokens.URL, AuthStyle: oauth2.AuthStyleInParams}}
		_, err := s.AccessToken(ctx, signed)
		return err
	})

	// With the database gone, sending logs why and stops.
	var log strings.Builder
	gone := NewWorker(w.Accounts, &fakeSender{}, slog.New(slog.NewTextHandler(io.MultiWriter(&log), nil)))
	w.Outbox.DB.Close()
	if n := gone.RunOnce(ctx); n != 0 || !strings.Contains(log.String(), "could not read the email outbox") {
		t.Errorf("sent %d, log: %s", n, log.String())
	}
	m.Attempts = 1
	gone.record(ctx, m, io.ErrUnexpectedEOF)
	if !strings.Contains(log.String(), "could not record a failed email") {
		t.Errorf("log: %s", log.String())
	}
}
