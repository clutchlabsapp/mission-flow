package db

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestADatabaseThatCannotBeOpenedSaysSo(t *testing.T) {
	ctx := context.Background()
	folder := filepath.Join(t.TempDir(), "data.sqlite")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, address := range []string{
		"sqlite://" + folder,
		"sqlite://" + filepath.Join(folder, "missing", "data.sqlite"),
		"postgres://%zz",
		"postgres://nobody@127.0.0.1:1/none?connect_timeout=2",
	} {
		if d, err := Open(ctx, address); err == nil {
			d.Close()
			t.Errorf("opened %s", address)
		}
	}
}

func TestAStepThatCannotBeUndoneSaysSo(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	d, err := Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "a.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	d.InTx(context.Background(), func(d *DB) error {
		step, err := d.Write.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		stop()
		if step.Rollback() == nil {
			t.Error("undid a step after its context ended")
		}
		return context.Canceled
	})
}
