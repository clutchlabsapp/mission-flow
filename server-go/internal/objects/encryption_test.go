package objects

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/db"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/migrate"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/records"
)

const adminID = "0F8FAD5B-D9CB-469F-A165-70867728950E"

func migrated(t *testing.T) *db.DB {
	t.Helper()
	d := dbtest.Empty(t)
	if _, err := migrate.Run(context.Background(), d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.Exec(`INSERT INTO users (id, email, password_hash, name, is_admin, is_active) VALUES ($1, 'a@b.c', 'x', 'Admin', $2, $3)`,
		d.ID(adminID), true, true); err != nil {
		t.Fatal(err)
	}
	return d
}

// stored is every copy of the values the database holds for the object, as
// text, so a test can look for a value in the clear.
func stored(t *testing.T, d *db.DB) string {
	t.Helper()
	var all []string
	for _, query := range []string{`SELECT data FROM records`, `SELECT data FROM events`,
		`SELECT COALESCE(prior, '{}') FROM events`, `SELECT delta FROM field_history`} {
		rows, err := d.Read.Query(query)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var text []byte
			rows.Scan(&text)
			all = append(all, string(text))
		}
		rows.Close()
	}
	return strings.Join(all, "\n")
}

func TestEncryptionRewritesEveryCopy(t *testing.T) {
	d := migrated(t)
	ctx := context.Background()
	old := &cipher.Cipher{Current: cipher.Derive("the first key, long enough to use here")}
	plain := meta.ObjectSchema{APIName: "person", Label: "Person", NameField: "name", Fields: []meta.FieldDef{
		{APIName: "name", Label: "Name", Type: meta.TypeText}, {APIName: "ssn", Label: "SSN", Type: meta.TypeText},
	}}
	s := &records.Service{DB: d, Cipher: old, Caller: &auth.Context{UserID: adminID, IsAdmin: true}}
	created, err := s.Create(ctx, plain, meta.Data{"name": "Ada", "ssn": "111-11"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Update(ctx, plain, created.ID, meta.Data{"ssn": "222-22"}, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, plain, created.ID); err != nil {
		t.Fatal(err)
	}

	encrypted := plain
	encrypted.Fields = []meta.FieldDef{plain.Fields[0], {APIName: "ssn", Label: "SSN", Type: meta.TypeText, Encrypted: true}}
	tx, _ := d.Write.Begin()
	n, err := Encryption{DB: tx, Flavor: d.Flavor, Cipher: old}.Encrypt(ctx, encrypted, []string{"ssn"})
	tx.Commit()
	if err != nil || n != 7 {
		t.Fatalf("encrypted %d rows: %v", n, err)
	}
	if text := stored(t, d); strings.Contains(text, "111-11") || strings.Contains(text, "222-22") || !strings.Contains(text, "Ada") {
		t.Errorf("after encrypting:\n%s", text)
	}

	rotated := &cipher.Cipher{Current: cipher.Derive("the second key, also long enough here"), Previous: old.Current}
	tx, _ = d.Write.Begin()
	n, err = Encryption{DB: tx, Flavor: d.Flavor, Cipher: rotated}.Rekey(ctx, []meta.ObjectSchema{encrypted})
	tx.Commit()
	if err != nil || n != 7 || strings.Contains(stored(t, d), ":"+old.Current.ID+":") {
		t.Fatalf("rekeyed %d rows: %v\n%s", n, err, stored(t, d))
	}

	tx, _ = d.Write.Begin()
	n, err = Encryption{DB: tx, Flavor: d.Flavor, Cipher: rotated}.Decrypt(ctx, encrypted, []string{"ssn"})
	tx.Commit()
	text := stored(t, d)
	if err != nil || n != 7 || strings.Contains(text, cipher.Prefix) || !strings.Contains(text, "222-22") {
		t.Errorf("decrypted %d rows: %v\n%s", n, err, text)
	}
	var data string
	d.Read.QueryRow(`SELECT data FROM records`).Scan(&data)
	var values map[string]any
	json.Unmarshal([]byte(data), &values)
	if values["ssn"] != "222-22" {
		t.Errorf("record = %v", values)
	}
}
