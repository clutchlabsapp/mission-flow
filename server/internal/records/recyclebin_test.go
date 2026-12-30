package records

import (
	"context"
	"net/http"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

func TestRecycleBinListsRestoresAndPurges(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	me := f.as(meID, nil)
	admin := &Service{DB: f.d, Cipher: testCipher, Caller: &auth.Context{UserID: otherID, IsAdmin: true}}
	if _, err := me.RecycleBin(ctx, "", 1, 0); api.StatusOf(err) != http.StatusForbidden {
		t.Errorf("not an admin: %v", err)
	}

	if _, err := me.Attach(ctx, f.schemas["account"], f.mine, pdf("only-here")); err != nil {
		t.Fatal(err)
	}
	if _, err := me.Attach(ctx, f.schemas["account"], f.mine, pdf("shared")); err != nil {
		t.Fatal(err)
	}
	if _, err := me.Attach(ctx, f.schemas["contact"], f.toTheirs, pdf("shared")); err != nil {
		t.Fatal(err)
	}
	if _, err := me.PostComment(ctx, f.schemas["contact"], f.toTheirs, "See @[A](account/"+f.mine+")"); err != nil {
		t.Fatal(err)
	}
	if _, err := me.PostComment(ctx, f.schemas["account"], f.mine, "On it"); err != nil {
		t.Fatal(err)
	}
	if err := me.Delete(ctx, f.schemas["account"], f.mine); err != nil {
		t.Fatal(err)
	}
	if err := me.Delete(ctx, f.schemas["contact"], f.toTheirs); err != nil {
		t.Fatal(err)
	}

	bin, err := admin.RecycleBin(ctx, "", 1, 0)
	if err != nil || bin.Total != 2 || len(bin.Entries) != 2 || bin.PageSize != 50 {
		t.Fatalf("bin = %+v, %v", bin, err)
	}
	contact, account := bin.Entries[0], bin.Entries[1]
	if account.ID != f.mine || account.Name != "Acme" || account.ObjectLabel != "Account" ||
		account.AlsoDeleted != 1 || *account.DeletedByName != "Me" || contact.ID != f.toTheirs {
		t.Errorf("entries = %+v", bin.Entries)
	}
	if only, _ := admin.RecycleBin(ctx, "contact", 1, 0); only.Total != 1 {
		t.Errorf("by object = %+v", only)
	}

	restored, err := admin.Restore(ctx, f.mine)
	if err != nil || restored != 2 || !live(t, f, f.mine) || !live(t, f, f.toMine) {
		t.Fatalf("restore = %d, %v", restored, err)
	}
	if page, _ := me.List(ctx, f.schemas["account"], ListQuery{Search: "Acme"}); page.Total != 1 {
		t.Error("a restored record is not searchable")
	}
	if n := countRows(t, f, `SELECT COUNT(*) FROM events WHERE type = 'created'`); n != 2 {
		t.Errorf("restore events = %d", n)
	}
	if _, err := admin.Restore(ctx, f.mine); api.StatusOf(err) != http.StatusNotFound {
		t.Errorf("restore twice: %v", err)
	}

	if err := me.Delete(ctx, f.schemas["account"], f.mine); err != nil {
		t.Fatal(err)
	}
	purged, err := admin.Purge(ctx, f.mine)
	if err != nil || purged != 2 {
		t.Fatalf("purge = %d, %v", purged, err)
	}
	if n := countRows(t, f, `SELECT COUNT(*) FROM records WHERE id IN ($1, $2)`, f.d.ID(f.mine), f.d.ID(f.toMine)); n != 0 {
		t.Error("purged records remain")
	}
	if n := countRows(t, f, `SELECT COUNT(*) FROM files`); n != 1 {
		t.Errorf("files left = %d, want the shared one", n)
	}
	if n := countRows(t, f, `SELECT COUNT(*) FROM record_comments`); n != 1 {
		t.Errorf("comments left = %d, want the one on the contact", n)
	}
	if n := countRows(t, f, `SELECT COUNT(*) FROM comment_mentions`); n != 0 {
		t.Errorf("mentions of purged records left = %d", n)
	}
	if _, err := admin.Purge(ctx, "nope"); api.StatusOf(err) != http.StatusNotFound {
		t.Errorf("bad id: %v", err)
	}
}

func TestRestoreRefusesATakenUniqueValue(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	schema := f.schemas["note"]
	for i := range schema.Fields {
		if schema.Fields[i].APIName == "title" {
			schema.Fields[i].Unique = true
		}
	}
	f.schemas["note"] = schema
	admin := &Service{DB: f.d, Cipher: testCipher, Caller: &auth.Context{UserID: meID, IsAdmin: true}, schemas: f.schemas}
	first := f.insert(t, "note", meID, meta.Data{"title": "Plan"}, 5)
	if err := admin.Delete(ctx, schema, first); err != nil {
		t.Fatal(err)
	}
	f.insert(t, "note", meID, meta.Data{"title": "Plan"}, 6)
	if _, err := admin.Restore(ctx, first); api.StatusOf(err) != http.StatusConflict {
		t.Errorf("restore over a taken value: %v", err)
	}
	if live(t, f, first) {
		t.Error("a refused restore still restored")
	}
}

func TestBinNameUsesStoredFieldsForAFormulaName(t *testing.T) {
	schema := meta.ObjectSchema{NameField: "full", Fields: []meta.FieldDef{
		{APIName: "first", Type: meta.TypeText}, {APIName: "last", Type: meta.TypeText},
		{APIName: "full", Type: meta.TypeFormula}, {APIName: "email", Type: meta.TypeEmail},
	}}
	if got := binName(meta.Data{"last": "Lovelace", "email": "a@b.c"}, schema); got != "Lovelace a@b.c" {
		t.Errorf("name = %q", got)
	}
}
