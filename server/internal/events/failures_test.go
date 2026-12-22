package events

import (
	"context"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

// A reader told that a page is whole moves past it for good, so a page with
// an event that can't be read must be an error.
func TestAFeedThatCannotBeReadIsAnError(t *testing.T) {
	ctx := context.Background()
	d, schemas := setup(t)
	admin := &auth.Context{UserID: meID, IsAdmin: true}
	s := &records.Service{DB: d, Cipher: testCipher, Caller: admin}
	made, err := s.Create(ctx, schemas["open"], meta.Data{"name": "a"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Update(ctx, schemas["open"], made.ID, meta.Data{"name": "b"}, nil); err != nil {
		t.Fatal(err)
	}
	read := func(d *db.DB) error {
		_, err := Feed{DB: d, Cipher: testCipher, Caller: admin}.Read(ctx, Query{})
		return err
	}
	if err := read(d); err != nil {
		t.Fatal(err)
	}
	dbtest.Take(t, d).Sweep(t, dbtest.SweepOptions{Name: "reading the feed"}, func(d *db.DB) dbtest.Outcome {
		return dbtest.Outcome{Failed: read(d) != nil}
	})
	dbtest.Take(t, d).Sweep(t, dbtest.SweepOptions{Name: "pruning"}, func(d *db.DB) dbtest.Outcome {
		_, err := Prune(ctx, d, 7)
		return dbtest.Outcome{Failed: err != nil}
	})
	for what, set := range map[string]string{
		"a record's values": `data = '"x"', object_api_name = 'open'`,
		"what they were":    `data = '{}', prior = '"x"', object_api_name = 'open'`,
		"a form's entry":    `data = '"x"', object_api_name = '` + forms.EventObject + `'`,
	} {
		if _, err := d.Write.Exec(`UPDATE events SET ` + set); err != nil {
			t.Fatal(err)
		}
		if err := read(d); err == nil {
			t.Errorf("%s: passed over", what)
		}
	}
}
