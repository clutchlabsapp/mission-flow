package dbtest_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
)

func TestAnActionsSavesAreKeptOrDroppedTogether(t *testing.T) {
	ctx := context.Background()
	d := dbtest.Empty(t)
	if _, err := d.Write.Exec(`CREATE TABLE notes (note TEXT)`); err != nil {
		t.Fatal(err)
	}
	add := func(d *db.DB, note string) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, `INSERT INTO notes (note) VALUES ($1)`, note); err != nil {
			t.Fatal(err)
		}
	}
	notes := func(d *db.DB) string {
		t.Helper()
		rows, err := d.Read.Query(`SELECT note FROM notes ORDER BY note`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var all []string
		for rows.Next() {
			var note string
			if err := rows.Scan(&note); err != nil {
				t.Fatal(err)
			}
			all = append(all, note)
		}
		return strings.Join(all, " ")
	}
	stop := errors.New("stop")

	var then []string
	err := d.InTx(ctx, func(d *db.DB) error {
		add(d, "a")
		d.AfterCommit(func(*db.DB) { then = append(then, "a") })
		// A part that fails is undone alone, with what was to follow it.
		if err := d.InTx(ctx, func(d *db.DB) error {
			add(d, "b")
			d.AfterCommit(func(*db.DB) { then = append(then, "b") })
			return stop
		}); err != stop {
			t.Errorf("inner = %v", err)
		}
		if err := d.InTx(ctx, func(d *db.DB) error { add(d, "c"); return nil }); err != nil {
			t.Error(err)
		}
		if got := notes(d); got != "a c" {
			t.Errorf("inside, notes = %q", got)
		}
		if len(then) != 0 {
			t.Error("work for after the commit ran before it")
		}
		return nil
	})
	if err != nil || notes(d) != "a c" || strings.Join(then, " ") != "a" {
		t.Errorf("err %v, notes %q, then %v", err, notes(d), then)
	}

	// Failing at the end undoes the parts that succeeded too.
	err = d.InTx(ctx, func(d *db.DB) error {
		d.AfterCommit(func(*db.DB) { t.Error("ran after a failed action") })
		if err := d.InTx(ctx, func(d *db.DB) error { add(d, "d"); return nil }); err != nil {
			t.Error(err)
		}
		return stop
	})
	if err != stop || notes(d) != "a c" {
		t.Errorf("err %v, notes %q", err, notes(d))
	}
}
