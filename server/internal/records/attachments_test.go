package records

import (
	"context"
	"net/http"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

func pdf(text string) Upload {
	return Upload{Bytes: []byte("%PDF-" + text), Filename: "../" + text + ".txt"}
}

func TestAttachStoresEachFileOnce(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.as(meID, nil)
	mine2 := f.insert(t, "account", meID, meta.Data{"name": "Second"}, 5)

	first, err := s.Attach(ctx, f.schemas["account"], f.mine, pdf("report"))
	if err != nil {
		t.Fatal(err)
	}
	a := first.Attachment
	if first.Deduplicated || a.Filename != "report.txt" || a.ContentType != "application/pdf" ||
		a.Size != 11 || a.Role != RoleAttachment || *a.AttachedByName != "Me" || a.AttachedElsewhere != 0 {
		t.Errorf("first = %+v", first)
	}
	again, err := s.Attach(ctx, f.schemas["account"], f.mine, pdf("report"))
	if err != nil || again.Attachment.ID != a.ID || !again.Deduplicated {
		t.Errorf("same file twice = %+v, %v", again, err)
	}
	other, err := s.Attach(ctx, f.schemas["account"], mine2, Upload{Bytes: []byte("%PDF-report"), Filename: "copy.pdf", Role: RoleInline})
	if err != nil || !other.Deduplicated || other.Attachment.FileID != a.FileID || other.Attachment.AttachedElsewhere != 1 ||
		other.Attachment.Filename != "report.txt" || other.Attachment.Role != RoleInline {
		t.Errorf("on another record = %+v, %v", other, err)
	}
	if n := countRows(t, f, `SELECT COUNT(*) FROM files`); n != 1 {
		t.Errorf("files stored = %d", n)
	}
	if n := countRows(t, f, `SELECT COUNT(*) FROM events WHERE type = 'fileAttached'`); n != 2 {
		t.Errorf("attach events = %d", n)
	}
	second, _ := s.Attach(ctx, f.schemas["account"], f.mine, pdf("notes"))
	list, err := s.Attachments(ctx, f.schemas["account"], f.mine)
	if err != nil || len(list) != 2 || list[0].ID != a.ID || list[1].ID != second.Attachment.ID || list[0].AttachedElsewhere != 1 {
		t.Errorf("list = %+v, %v", list, err)
	}
}

func TestAttachRefusesBadFilesAndRecords(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.as(meID, nil)
	big := make([]byte, 10*1024*1024+1)
	cases := []struct {
		name   string
		object string
		id     string
		upload Upload
		want   int
	}{
		{"empty", "account", f.mine, Upload{Filename: "a"}, http.StatusBadRequest},
		{"too big", "account", f.mine, Upload{Bytes: big}, http.StatusRequestEntityTooLarge},
		{"private, someone else's", "account", f.theirs, pdf("a"), http.StatusNotFound},
		{"readable, not editable", "contact", f.toMine, pdf("a"), http.StatusForbidden},
		{"no such record", "account", otherID, pdf("a"), http.StatusNotFound},
		{"bad id", "account", "nope", pdf("a"), http.StatusNotFound},
	}
	for _, c := range cases {
		if _, err := s.Attach(ctx, f.schemas[c.object], c.id, c.upload); api.StatusOf(err) != c.want {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	if n := countRows(t, f, `SELECT COUNT(*) FROM files`); n != 0 {
		t.Errorf("a refused upload left %d files", n)
	}
}

func TestDetachDeletesTheLastCopy(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.as(meID, nil)
	one, _ := s.Attach(ctx, f.schemas["account"], f.mine, pdf("x"))
	two, _ := s.Attach(ctx, f.schemas["contact"], f.toTheirs, pdf("x"))

	if _, err := s.Detach(ctx, f.schemas["contact"], f.toMine, two.Attachment.ID); api.StatusOf(err) != http.StatusNotFound {
		t.Errorf("wrong record: %v", err)
	}
	file, err := s.Detach(ctx, f.schemas["account"], f.mine, one.Attachment.ID)
	if err != nil || file.Filename != "x.txt" {
		t.Fatalf("detach = %+v, %v", file, err)
	}
	if n := countRows(t, f, `SELECT COUNT(*) FROM files`); n != 1 {
		t.Error("a file still in use was deleted")
	}
	if _, err := s.Detach(ctx, f.schemas["contact"], f.toTheirs, two.Attachment.ID); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, f, `SELECT COUNT(*) FROM files`); n != 0 {
		t.Error("the last copy was kept")
	}
	if n := countRows(t, f, `SELECT COUNT(*) FROM events WHERE type = 'fileDetached'`); n != 2 {
		t.Errorf("detach events = %d", n)
	}
}

// A help picture with the same bytes as a record's file shares the stored
// file, so taking the file off the record must keep it.
func TestDetachKeepsAFileHelpShows(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.as(meID, nil)
	one, err := s.Attach(ctx, f.schemas["account"], f.mine, pdf("x"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.d.Write.ExecContext(ctx, `INSERT INTO file_links (id, file_id, role, name) VALUES ($1, $2, 'help', 'x.png')`,
		f.d.ID(db.NewID()), f.d.ID(one.Attachment.FileID)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Detach(ctx, f.schemas["account"], f.mine, one.Attachment.ID); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, f, `SELECT COUNT(*) FROM files`); n != 1 {
		t.Error("the help picture's file was deleted")
	}
}

func TestFileIsReadableThroughARecord(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	attached, err := f.as(meID, nil).Attach(ctx, f.schemas["account"], f.mine, pdf("secret"))
	if err != nil {
		t.Fatal(err)
	}
	id := attached.Attachment.FileID

	file, err := f.as(meID, nil).File(ctx, id)
	if err != nil || string(file.Bytes) != "%PDF-secret" || file.ContentType != "application/pdf" {
		t.Errorf("owner reads = %+v, %v", file, err)
	}
	if _, err := f.as(otherID, nil).File(ctx, id); api.StatusOf(err) != http.StatusNotFound {
		t.Errorf("private record's file: %v", err)
	}
	if _, err := f.as(meID, map[string]meta.ObjectPermission{}).File(ctx, id); api.StatusOf(err) != http.StatusNotFound {
		t.Errorf("no object access: %v", err)
	}
	admin := &Service{DB: f.d, Cipher: testCipher, Caller: &auth.Context{UserID: otherID, IsAdmin: true}}
	if _, err := admin.File(ctx, id); err != nil {
		t.Errorf("admin: %v", err)
	}
	if _, err := admin.File(ctx, "nope"); api.StatusOf(err) != http.StatusNotFound {
		t.Errorf("bad id: %v", err)
	}
	// A file on a deleted record is not reachable through it.
	if err := f.as(meID, nil).Delete(ctx, f.schemas["account"], f.mine); err != nil {
		t.Fatal(err)
	}
	if _, err := f.as(meID, nil).File(ctx, id); api.StatusOf(err) != http.StatusNotFound {
		t.Errorf("deleted record's file: %v", err)
	}
}

func TestAttachmentsNeedAVisibleRecord(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if _, err := f.as(meID, nil).Attachments(ctx, f.schemas["account"], f.theirs); api.StatusOf(err) != http.StatusNotFound {
		t.Errorf("private: %v", err)
	}
	if _, err := f.as(meID, map[string]meta.ObjectPermission{}).Attachments(ctx, f.schemas["account"], f.mine); api.StatusOf(err) != http.StatusForbidden {
		t.Errorf("no access: %v", err)
	}
	list, err := f.as(meID, nil).Attachments(ctx, f.schemas["account"], f.mine)
	if err != nil || list == nil || len(list) != 0 {
		t.Errorf("empty = %#v, %v", list, err)
	}
}
