package commands

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/serve"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func command(t *testing.T, name string, args ...string) error {
	t.Helper()
	return run(context.Background(), name, args, func(string) string { return "" }, quiet)
}

func prepared(t *testing.T) *serve.Prepared {
	t.Helper()
	p, err := serve.Prepare(context.Background(), quiet)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { p.DB.Close() })
	return p
}

func TestSeedAndReindex(t *testing.T) {
	t.Setenv("DATABASE_URL", "sqlite://"+filepath.Join(t.TempDir(), "db.sqlite"))
	if err := command(t, "migrate"); err != nil {
		t.Fatal(err)
	}
	if err := command(t, "seed", "--email", "Me@Example.org", "--password", "a long password"); err != nil {
		t.Fatal(err)
	}
	if err := command(t, "seed", "--if-unseeded", "--email", "you@example.org"); err != nil {
		t.Fatal(err)
	}
	users, _ := store.Users(context.Background(), prepared(t).DB)
	if len(users) != 1 || users[0].Email != "me@example.org" {
		t.Errorf("users = %+v", users)
	}
	if err := command(t, "reindex"); err != nil {
		t.Fatal(err)
	}
	if err := command(t, "seed", "extra"); err == nil {
		t.Error("a stray argument was accepted")
	}
	if err := command(t, "seed", "--email", "short@example.org", "--password", "short"); err == nil {
		t.Error("a short password was accepted")
	}
	if err := command(t, "seed", "--colour"); err == nil {
		t.Error("an unknown flag was accepted")
	}
}

func TestRekeyMovesValuesAndTheCheckToTheNewKey(t *testing.T) {
	ctx := context.Background()
	t.Setenv("DATABASE_URL", "sqlite://"+filepath.Join(t.TempDir(), "db.sqlite"))
	oldKey, newKey := strings.Repeat("o", 40), strings.Repeat("n", 40)
	t.Setenv("ENCRYPTION_KEY", oldKey)
	if err := command(t, "rekey"); err != nil {
		t.Fatalf("rekey with nothing encrypted: %v", err)
	}

	p := prepared(t)
	var schema meta.ObjectSchema
	json.Unmarshal([]byte(`{"apiName":"secret","label":"Secret","labelPlural":"Secrets","nameField":"name","sharingModel":"publicReadWrite",
		"fields":[{"apiName":"name","label":"Name","type":"text"},{"apiName":"code","label":"Code","type":"text","encrypted":true}]}`), &schema)
	if err := (objects.Admin{DB: p.DB, Cipher: p.Cipher, Log: quiet}).Create(ctx, schema); err != nil {
		t.Fatal(err)
	}
	p.DB.Write.Exec(`INSERT INTO users (id, email, password_hash, name, is_admin, is_active) VALUES ($1, 'a@b.c', 'x', 'A', $2, $3)`,
		p.DB.ID("0F8FAD5B-D9CB-469F-A165-70867728950E"), true, true)
	service := &records.Service{DB: p.DB, Cipher: p.Cipher, Caller: &auth.Context{UserID: "0F8FAD5B-D9CB-469F-A165-70867728950E", IsAdmin: true}}
	record, err := service.Create(ctx, schema, meta.Data{"name": "x", "code": "1234"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	account := email.Account{Name: "Office", FromAddress: "a@example.org", Provider: email.SendGrid, Secret: "SG.key"}
	if err := (email.Store{DB: p.DB, Cipher: p.Cipher}).Save(ctx, &account); err != nil {
		t.Fatal(err)
	}
	p.DB.Close()

	t.Setenv("ENCRYPTION_KEY", newKey)
	if _, err := serve.Prepare(ctx, quiet); err == nil {
		t.Fatal("the wrong key was accepted")
	}
	t.Setenv("ENCRYPTION_KEY_PREVIOUS", oldKey)
	if err := command(t, "rekey"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ENCRYPTION_KEY_PREVIOUS", "")
	p = prepared(t)
	service.DB, service.Cipher = p.DB, p.Cipher
	got, err := service.Get(ctx, schema, record.ID)
	if err != nil || got.Data["code"] != "1234" {
		t.Errorf("after rekey: %+v %v", got.Data, err)
	}
	if got, _ := (email.Store{DB: p.DB, Cipher: p.Cipher}).Account(ctx, account.ID); got.Secret != "SG.key" {
		t.Errorf("email secret after rekey: %q", got.Secret)
	}
}
