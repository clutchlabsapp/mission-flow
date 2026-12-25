package connections

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

func testDB(t *testing.T) *db.DB {
	t.Helper()
	d := dbtest.Empty(t)
	if _, err := migrate.Run(context.Background(), d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	return d
}

func testKey(letter string) *cipher.Cipher {
	return &cipher.Cipher{Current: cipher.Derive(strings.Repeat(letter, 40))}
}

const adminID = "53C3EFEC-7174-4420-A824-936401FD9826"

var paypal = plugins.Connection{ID: "paypal", Label: "PayPal", Hosts: []string{"api-m.sandbox.paypal.com"},
	Auth: plugins.ConnectionAuth{Kind: plugins.AuthBasic, Username: "clientId", Password: "secret"},
	Fields: []plugins.ConnectionField{{Key: "clientId", Label: "Client ID"}, {Key: "secret", Label: "Secret", Secret: true},
		{Key: "mode", Label: "Mode", Options: []string{"sandbox", "live"}},
		{Key: "webhookId", Label: "Webhook ID", Optional: true}}}

func TestKeysAreSealedAndKeptWhenLeftBlank(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	s := Store{DB: d, Cipher: testKey("k")}

	if _, err := Candidate(paypal, "pay", nil, map[string]string{"clientId": "abc", "secret": "", "mode": "sandbox"}); err == nil {
		t.Error("a missing secret was allowed")
	}
	if _, err := Candidate(paypal, "pay", nil, map[string]string{"clientId": "abc", "secret": "s", "mode": "test"}); err == nil {
		t.Error("a choice outside the options was allowed")
	}
	if _, err := Candidate(paypal, "pay", nil, map[string]string{"clientId": "abc", "secret": "s", "mode": "live", "x": "1"}); err == nil {
		t.Error("an unknown field was allowed")
	}
	c, err := Candidate(paypal, "pay", nil, map[string]string{"clientId": " abc ", "secret": "s3cret", "mode": "sandbox"})
	if err != nil {
		t.Fatal(err)
	}
	c.AccountID, c.AccountName = "MERCHANT1", "Arts Center"
	if err := (Store{DB: d, Cipher: &cipher.Cipher{}}).Save(ctx, c, adminID); err != ErrNeedsKey {
		t.Fatalf("no key: %v", err)
	}
	if err := s.Save(ctx, c, adminID); err != nil {
		t.Fatal(err)
	}
	var stored string
	d.Read.QueryRowContext(ctx, `SELECT secrets FROM plugin_connections`).Scan(&stored)
	if !strings.HasPrefix(stored, cipher.Prefix) || strings.Contains(stored, "s3cret") {
		t.Fatalf("stored = %q", stored)
	}

	saved, err := s.Find(ctx, "pay", "paypal")
	if err != nil || saved == nil || saved.secret("secret") != "s3cret" || saved.Settings["clientId"] != "abc" ||
		saved.AccountID != "MERCHANT1" || saved.WebhookToken() == "" {
		t.Fatalf("saved = %+v, %v", saved, err)
	}
	shown, _ := json.Marshal(saved)
	if strings.Contains(string(shown), "s3cret") || strings.Contains(string(shown), saved.WebhookToken()) {
		t.Fatalf("the keys reach JSON: %s", shown)
	}

	again, err := Candidate(paypal, "pay", saved, map[string]string{"secret": ""})
	if err != nil || !SameKeys(again, saved) || again.AccountID != "MERCHANT1" || again.ID != saved.ID {
		t.Fatalf("blank keeps the saved keys: %+v, %v", again, err)
	}
	changed, _ := Candidate(paypal, "pay", saved, map[string]string{"secret": "new"})
	if SameKeys(changed, saved) {
		t.Error("a new secret counts as the same keys")
	}

	if found, _ := s.ByWebhook(ctx, "pay", "paypal", "wrong"); found != nil {
		t.Error("a wrong webhook token matched")
	}
	if found, _ := s.ByWebhook(ctx, "pay", "paypal", saved.WebhookToken()); found == nil {
		t.Error("the webhook token didn't match")
	}
	// It is stored sealed, and what is stored is no use as the token, even
	// on a server that can't open it.
	token := saved.WebhookToken()
	storedToken := func() (text string) {
		d.Read.QueryRowContext(ctx, `SELECT webhook_token FROM plugin_connections WHERE connection_id = 'paypal'`).Scan(&text)
		return text
	}
	if sealed := storedToken(); !strings.HasPrefix(sealed, cipher.Prefix) || strings.Contains(sealed, token) {
		t.Errorf("stored webhook token = %q", sealed)
	}
	for name, with := range map[string]Store{"the key": s, "another key": {DB: d, Cipher: testKey("z")}} {
		if found, _ := with.ByWebhook(ctx, "pay", "paypal", storedToken()); found != nil {
			t.Errorf("with %s, the stored webhook token works as the token", name)
		}
	}
	// One saved before they were sealed is sealed, and still works.
	d.Write.ExecContext(ctx, `UPDATE plugin_connections SET webhook_token = $1`, token)
	for range 2 {
		if err := s.SealWebhooks(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if found, _ := s.ByWebhook(ctx, "pay", "paypal", token); found == nil || !strings.HasPrefix(storedToken(), cipher.Prefix) {
		t.Errorf("an older webhook token was not sealed, or stopped working: %q", storedToken())
	}

	// Another connection can't use sealed keys copied from this one.
	other := *saved
	other.ID, other.ConnectionID = "", "square"
	other.secrets = nil
	if err := s.Save(ctx, &other, adminID); err != nil {
		t.Fatal(err)
	}
	d.Write.ExecContext(ctx, `UPDATE plugin_connections SET secrets = $1 WHERE connection_id = 'square'`, stored)
	if copied, _ := s.Find(ctx, "pay", "square"); copied.secret("secret") != "" {
		t.Error("keys copied to another connection opened")
	}
	s.Delete(ctx, "pay", "square")

	// Rekey moves the keys to a new encryption key.
	rotating := &cipher.Cipher{Current: cipher.Derive(strings.Repeat("n", 40)), Previous: cipher.Derive(strings.Repeat("k", 40))}
	tx, _ := d.Write.BeginTx(ctx, nil)
	if _, err := Rekey(ctx, tx, d, &cipher.Cipher{Previous: rotating.Previous}); err == nil {
		t.Error("moved the keys to no key")
	}
	n, err := Rekey(ctx, tx, d, rotating)
	if err != nil || n != 1 {
		t.Fatalf("rekey = %d, %v", n, err)
	}
	tx.Commit()
	if moved, _ := (Store{DB: d, Cipher: testKey("n")}).Find(ctx, "pay", "paypal"); moved.secret("secret") != "s3cret" || moved.WebhookToken() != token {
		t.Error("the keys didn't open with the new key")
	}
	if schemas, err := KeySchemas(ctx, d); err != nil || len(schemas) != 1 {
		t.Errorf("key schemas = %v, %v", schemas, err)
	}
}
