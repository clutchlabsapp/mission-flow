package email

import (
	"context"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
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

const profileID = "AB2EE8E3-D9C2-4D00-97BF-82920E71292B"

func smtpAccount() Account {
	return Account{Name: "Office", FromAddress: "hello@example.org", FromName: "Example", Provider: SMTP,
		Settings: Settings{Host: "mail.example.org", Username: "hello"}, Secret: "pa55word",
		AllowedProfiles: []string{profileID}, IsActive: true}
}

// The secret is sealed in the database and plain once read back.
func TestAccountsSealTheirSecrets(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	s := Store{DB: d, Cipher: testKey("k")}
	a := smtpAccount()
	if err := s.Save(ctx, &a); err != nil {
		t.Fatal(err)
	}
	var stored string
	d.Read.QueryRow(`SELECT secret FROM email_accounts`).Scan(&stored)
	if !strings.HasPrefix(stored, cipher.Prefix) || strings.Contains(stored, "pa55word") {
		t.Errorf("stored in the clear: %q", stored)
	}
	got, err := s.Account(ctx, a.ID)
	if err != nil || got == nil || got.Secret != "pa55word" || got.Settings.Host != "mail.example.org" ||
		len(got.AllowedProfiles) != 1 {
		t.Fatalf("%+v %v", got, err)
	}

	second := smtpAccount()
	if err := s.Save(ctx, &second); err != ErrNameTaken {
		t.Errorf("a second account named Office: %v", err)
	}
	if err := (Store{DB: d, Cipher: &cipher.Cipher{}}).Save(ctx, &Account{Name: "Other", FromAddress: "a@b.org",
		Provider: SendGrid, Secret: "SG.x"}); err == nil || !strings.Contains(err.Error(), "ENCRYPTION_KEY") {
		t.Errorf("saving a key with no ENCRYPTION_KEY: %v", err)
	}
	// Under the wrong key the secret reads as missing, not as sealed text.
	other, _ := Store{DB: d, Cipher: testKey("w")}.Account(ctx, a.ID)
	if other.Secret != "" {
		t.Errorf("opened under the wrong key: %q", other.Secret)
	}

	schemas, err := KeySchemas(ctx, d)
	if err != nil || len(schemas) != 1 || len(schemas[0].EncryptedFields()) != 1 {
		t.Errorf("key schemas: %+v %v", schemas, err)
	}
}

func TestRekeyMovesSecretsToTheNewKey(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	old := Store{DB: d, Cipher: testKey("o")}
	a := smtpAccount()
	if err := old.Save(ctx, &a); err != nil {
		t.Fatal(err)
	}
	rotating := &cipher.Cipher{Current: cipher.Derive(strings.Repeat("n", 40)), Previous: cipher.Derive(strings.Repeat("o", 40))}
	tx, _ := d.Write.Begin()
	n, err := Rekey(ctx, tx, d, rotating)
	if err != nil || n != 1 {
		t.Fatalf("%d %v", n, err)
	}
	tx.Commit()
	got, _ := Store{DB: d, Cipher: testKey("n")}.Account(ctx, a.ID)
	if got.Secret != "pa55word" {
		t.Errorf("after rekey: %q", got.Secret)
	}
}

func TestAccountChecksAndConnections(t *testing.T) {
	bad := map[string]Account{
		"name":    {FromAddress: "a@b.org", Provider: SMTP, Settings: Settings{Host: "h"}},
		"from":    {Name: "x", FromAddress: "Ada <a@b.org>", Provider: SMTP, Settings: Settings{Host: "h"}},
		"host":    {Name: "x", FromAddress: "a@b.org", Provider: SMTP},
		"region":  {Name: "x", FromAddress: "a@b.org", Provider: SES, Settings: Settings{Region: "evil.com/"}},
		"client":  {Name: "x", FromAddress: "a@b.org", Provider: Gmail},
		"ses-usr": {Name: "x", FromAddress: "a@b.org", Provider: SES, Settings: Settings{Region: "us-east-1"}},
	}
	for name, account := range bad {
		if account.Check() == nil {
			t.Errorf("%s: passed", name)
		}
	}

	ses := Account{Provider: SES, Settings: Settings{Region: "eu-west-1", Username: "AKIA"}}.Connection()
	if ses.Host != "email-smtp.eu-west-1.amazonaws.com" || ses.Username != "AKIA" || ses.OAuth {
		t.Errorf("ses: %+v", ses)
	}
	gmail := Account{Provider: Gmail, FromAddress: "team@example.org", ConnectedAs: "ada@example.org"}.Connection()
	if gmail.Host != "smtp.gmail.com" || gmail.Username != "ada@example.org" || !gmail.OAuth {
		t.Errorf("gmail: %+v", gmail)
	}
	plain := Account{Provider: SMTP, Settings: Settings{Host: "relay", Security: TLS}}.Connection()
	if plain.Port != 465 {
		t.Errorf("tls default port: %+v", plain)
	}

	a := smtpAccount()
	other := "0F8FAD5B-D9CB-469F-A165-70867728950E"
	if !a.MayUse(false, &a.AllowedProfiles[0]) || a.MayUse(false, &other) || a.MayUse(false, nil) || !a.MayUse(true, nil) {
		t.Error("may use")
	}
	a.IsActive = false
	if a.MayUse(false, &a.AllowedProfiles[0]) {
		t.Error("an inactive account")
	}
}
