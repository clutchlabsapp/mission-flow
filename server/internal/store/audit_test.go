package store

import (
	"context"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

func TestAuditEntriesAreAppended(t *testing.T) {
	d := testdb.Migrated(t)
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

func TestReadAuditFilters(t *testing.T) {
	d := testdb.Migrated(t)
	ctx := context.Background()
	exec(t, d, `INSERT INTO users (id, email, password_hash, name, is_admin, is_active) VALUES ($1, 'ada@example.com', 'x', 'Ada', $2, $3)`,
		d.ID(userID), true, true)
	ada, odd := "Ada@Example.com", "100%_sure@x.org"
	actor := userID
	target := "deal"
	for _, entry := range []AuditEntry{
		{ActorID: &actor, ActorEmail: &ada, Action: AuditUserCreated},
		{ActorID: &actor, ActorEmail: &ada, Action: AuditUserUpdated, TargetID: &target},
		{ActorEmail: &odd, Action: AuditSignIn},
		{Action: "userish.thing"},
	} {
		if err := WriteAudit(ctx, d, entry); err != nil {
			t.Fatal(err)
		}
	}
	for name, c := range map[string]struct {
		q    AuditQuery
		want int
	}{
		"all":          {AuditQuery{}, 4},
		"family":       {AuditQuery{Action: "user"}, 2},
		"exact":        {AuditQuery{Action: "user.created"}, 1},
		"actor":        {AuditQuery{ActorID: userID}, 2},
		"email part":   {AuditQuery{Search: "EXAMPLE"}, 2},
		"literal %":    {AuditQuery{Search: "0%_s"}, 1},
		"not wildcard": {AuditQuery{Search: "1_0"}, 0},
		"target":       {AuditQuery{Search: "deal"}, 1},
	} {
		page, err := ReadAudit(ctx, d, c.q)
		if err != nil || page.Total != c.want || len(page.Entries) != c.want {
			t.Errorf("%s: %d entries, %v", name, page.Total, err)
		}
	}
	page, _ := ReadAudit(ctx, d, AuditQuery{PageSize: 1, Page: 2})
	if page.Entries[0].Action != AuditSignIn || page.PageSize != 1 {
		t.Errorf("page 2 = %+v", page)
	}
	page, _ = ReadAudit(ctx, d, AuditQuery{Action: "user.updated"})
	if e := page.Entries[0]; *e.ActorName != "Ada" || *e.TargetID != "deal" || e.Detail == nil {
		t.Errorf("entry = %+v", e)
	}
	if _, err := ReadAudit(ctx, d, AuditQuery{ActorID: "nope"}); err == nil {
		t.Error("a bad actor id was accepted")
	}
	actions, _ := AuditActions(ctx, d)
	if len(actions) != 4 || actions[0] != AuditSignIn {
		t.Errorf("actions = %v", actions)
	}
}
