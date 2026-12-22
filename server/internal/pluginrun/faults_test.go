package pluginrun

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/actions"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
)

// A finished payment is marked paid however the database fails: when a
// webhook can't be taken in it is refused, so the service sends it again,
// and the scheduled check finds what webhooks miss.
func TestNoPaymentIsLostWhenTheDatabaseFails(t *testing.T) {
	ctx := context.Background()
	f, p, c := paymentSetup(t)
	a, err := start(t, f, "25")
	if err != nil {
		t.Fatal(err)
	}
	p.set("completed", "25.00")
	// Old enough for the scheduled check to ask about it.
	if _, err := f.d.Write.Exec(`UPDATE plugin_actions SET updated_at = $1`, f.d.Time(time.Now().Add(-5*time.Minute))); err != nil {
		t.Fatal(err)
	}
	if due, err := f.runner.Actions().Due(ctx, 5); err != nil || len(due) != 1 {
		t.Fatalf("%d payments are due, %v", len(due), err)
	}
	webhook := func(r *Runner) error {
		err := r.Webhook(ctx, "shop", "pay", c.WebhookToken(), http.Header{}, `{"order":"ORDER-1"}`)
		if errors.Is(err, errNoWebhook) {
			t.Error("a database failure was answered as an unknown address")
		}
		return err
	}
	for name, work := range map[string]func(*Runner) error{
		"taking a payment notice": webhook,
		"checking payments":       func(r *Runner) error { return r.CheckActions(ctx) },
	} {
		on := func(d *db.DB) *Runner { return &Runner{DB: d, Cipher: testCipher, HTTP: f.runner.HTTP} }
		dbtest.Take(t, f.d).Sweep(t, dbtest.SweepOptions{
			Name: name,
			// The keys, when read for a request the plugin makes: the plugin
			// sees the request fail, and the payment waits for the next check.
			MaySwallow: []string{"plugin_logs", "FROM plugin_connections"},
			Finish: func(d *db.DB) string {
				r := on(d)
				if err := webhook(r); err != nil {
					return err.Error()
				}
				if got, err := r.Actions().Get(ctx, a.ID); err != nil || got.Status != actions.Completed {
					return "the payment is not marked paid"
				}
				return ""
			},
		}, func(d *db.DB) dbtest.Outcome { return dbtest.Outcome{Failed: work(on(d)) != nil} })
	}
}

// A refund the service made but MissionFlow couldn't save can be asked for
// again: the service refuses, but its answer about the payment settles it.
func TestARefundThatCouldNotBeSavedCanBeTriedAgain(t *testing.T) {
	ctx := context.Background()
	f, p, _ := paymentSetup(t)
	a, err := start(t, f, "25")
	if err != nil {
		t.Fatal(err)
	}
	p.set("completed", "25.00")
	if err := f.runner.CheckPayment(ctx, a, "check"); err != nil || a.Status != actions.Completed {
		t.Fatal(err, a.Status)
	}
	dbtest.Take(t, f.d).Sweep(t, dbtest.SweepOptions{
		Name:       "refunding",
		MaySwallow: []string{"plugin_logs"},
		Finish: func(d *db.DB) string {
			r := &Runner{DB: d, Cipher: testCipher, HTTP: f.runner.HTTP}
			again, err := r.Actions().Get(ctx, a.ID)
			if err == nil && again.Status == actions.Completed {
				err = r.RefundPayment(ctx, again, adminID)
			}
			if err != nil {
				return err.Error()
			}
			if again.Status != actions.Refunded {
				return "the payment is " + string(again.Status)
			}
			return ""
		},
	}, func(d *db.DB) dbtest.Outcome {
		p.set("completed", "25.00")
		r := &Runner{DB: d, Cipher: testCipher, HTTP: f.runner.HTTP}
		paid, err := r.Actions().Get(ctx, a.ID)
		if err == nil {
			err = r.RefundPayment(ctx, paid, adminID)
		}
		return dbtest.Outcome{Failed: err != nil}
	})
}
