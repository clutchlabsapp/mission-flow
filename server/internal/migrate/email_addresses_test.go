package migrate

import (
	"context"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
)

// Each account's own address becomes the first on the list of From
// addresses, sent through it, for the same profiles.
func TestEmailAccountsKeepTheirAddress(t *testing.T) {
	ctx := context.Background()
	d := dbtest.Empty(t)
	all := All()
	var before []Migration
	for i, m := range all {
		if m.Name == "0029_email_addresses" {
			before, all = all[:i], all[:i+1]
		}
	}
	if before == nil {
		t.Fatal("there is no 0029_email_addresses migration")
	}
	if _, err := Run(ctx, d, before); err != nil {
		t.Fatal(err)
	}
	office, team := db.NewID(), db.NewID()
	for _, a := range []struct{ id, name, address, profiles string }{
		{office, "Office", "hello@example.org", `["AB2EE8E3-D9C2-4D00-97BF-82920E71292B"]`},
		{team, "Team", "HELLO@example.org", `[]`},
	} {
		if _, err := d.Write.Exec(`INSERT INTO email_accounts (id, name, from_address, from_name, provider, settings,
			allowed_profiles, is_active, created_at, updated_at) VALUES ($1, $2, $3, 'Hello', 'smtp', '{}', $4, TRUE, $5, $5)`,
			d.ID(a.id), a.name, a.address, a.profiles, d.Time(time.Now())); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Run(ctx, d, all); err != nil {
		t.Fatal(err)
	}
	var count int
	var address, name, profiles string
	var account db.NullID
	d.Read.QueryRow(`SELECT COUNT(*) FROM email_addresses`).Scan(&count)
	if err := d.Read.QueryRow(`SELECT address, name, account_id, allowed_profiles FROM email_addresses`).
		Scan(&address, &name, &account, &profiles); err != nil {
		t.Fatal(err)
	}
	if count != 1 || address != "hello@example.org" || name != "Hello" || account.ID != office ||
		profiles != `["AB2EE8E3-D9C2-4D00-97BF-82920E71292B"]` {
		t.Errorf("%d addresses: %s %s %s %s", count, address, name, account.ID, profiles)
	}
	var sendAs bool
	if err := d.Read.QueryRow(`SELECT send_as_users FROM email_accounts WHERE id = $1`, d.ID(team)).Scan(&sendAs); err != nil || sendAs {
		t.Errorf("send as users = %v %v", sendAs, err)
	}
}
