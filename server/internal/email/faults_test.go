package email

import (
	"bytes"
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
)

// However sending is interrupted, the email goes out by a later run, and
// goes twice only when the first could not be marked sent.
func TestNoEmailIsLostWhenTheDatabaseFails(t *testing.T) {
	first, account, clock := worker(t, &fakeSender{})
	m := queue(t, first, account)
	var sender *fakeSender
	var log *bytes.Buffer
	on := func(d *db.DB, now time.Time) *Worker {
		w := NewWorker(Store{DB: d, Cipher: testKey("k")}, sender, slog.New(slog.NewTextHandler(log, nil)))
		w.Now = func() time.Time { return now }
		return w
	}
	dbtest.Take(t, first.Outbox.DB).Sweep(t, dbtest.SweepOptions{
		Name: "sending email",
		Finish: func(d *db.DB) string {
			unmarked := bytes.Contains(log.Bytes(), []byte("not marked sent"))
			w := on(d, clock.Add(time.Hour))
			if err := w.Send(context.Background()); err != nil {
				return err.Error()
			}
			if got := status(t, w, m.ID); got.Status != Sent {
				return "the message is " + string(got.Status)
			}
			if len(sender.sent) != 1 && !(unmarked && len(sender.sent) == 2) {
				return "it was not sent exactly once"
			}
			return ""
		},
	}, func(d *db.DB) dbtest.Outcome {
		sender, log = &fakeSender{}, &bytes.Buffer{}
		err := on(d, *clock).Send(context.Background())
		return dbtest.Outcome{Failed: err != nil || log.Len() > 0}
	})
}
