package store

import (
	"context"
	"testing"
)

func TestAuditEntriesAreAppended(t *testing.T) {
	d := testDB(t)
	email, ip := "ada@example.com", "10.0.0.1"
	actor := userID
	ctx := context.Background()
	if err := WriteAudit(ctx, d, AuditEntry{ActorEmail: &email, Action: AuditSignInFailed, IP: &ip}); err != nil {
		t.Fatal(err)
	}
	if err := WriteAudit(ctx, d, AuditEntry{ActorID: &actor, Action: AuditViewExported, Detail: map[string]any{"rows": 3}}); err != nil {
		t.Fatal(err)
	}
	var action, detail string
	var id int64
	d.Read.QueryRow(`SELECT id, action, detail FROM audit_log ORDER BY id DESC`).Scan(&id, &action, &detail)
	if id != 2 || action != "view.exported" || detail != `{"rows": 3}` && detail != `{"rows":3}` {
		t.Errorf("%d %s %s", id, action, detail)
	}
	var stored string
	d.Read.QueryRow(`SELECT detail FROM audit_log WHERE id = 1`).Scan(&stored)
	if stored != "{}" {
		t.Errorf("empty detail stored as %q", stored)
	}
}
