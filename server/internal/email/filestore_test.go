package email

import (
	"context"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/filestore/filestoretest"
)

func TestAttachmentsGoToTheChosenStore(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	stores, remote, err := filestoretest.Chosen(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	m := message()
	m.Attachments = []Attachment{{Filename: "entry.pdf", ContentType: "application/pdf", Data: []byte("%PDF-1.4 hello")}}
	if err := Place(ctx, d, stores, &m); err != nil {
		t.Fatal(err)
	}
	if err := Queue(ctx, d.Write, d.Flavor, &m); err != nil {
		t.Fatal(err)
	}
	var held int
	d.Read.QueryRow(`SELECT COUNT(*) FROM files WHERE store = 'plugin:memory' AND LENGTH(bytes) = 0`).Scan(&held)
	if held != 1 || len(remote.Objects) != 1 {
		t.Errorf("rows naming the store %d, store holds %d", held, len(remote.Objects))
	}
	list, err := Outbox{DB: d, Files: stores}.Attachments(ctx, m.ID)
	if err != nil || len(list) != 1 || string(list[0].Data) != "%PDF-1.4 hello" {
		t.Errorf("read back %+v, %v", list, err)
	}
}
