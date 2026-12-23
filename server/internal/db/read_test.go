package db

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"testing"
)

func TestReadingRows(t *testing.T) {
	ctx := context.Background()
	d, err := Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "rows.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	const three = `SELECT value FROM (SELECT 1 AS value UNION SELECT 2 UNION SELECT 3) AS n WHERE value > $1 ORDER BY value`

	if list, err := List(ctx, d.Read, ScanValue[int], three, 1); err != nil || !slices.Equal(list, []int{2, 3}) {
		t.Error("the rows, in order", list, err)
	}
	if list, err := List(ctx, d.Read, ScanValue[int], three, 9); err != nil || list == nil || len(list) != 0 {
		t.Error("no rows is an empty list, not nil", list, err)
	}
	if one, err := One(ctx, d.Read, ScanValue[int], three, 1); err != nil || one == nil || *one != 2 {
		t.Error("the first row", one, err)
	}
	if one, err := One(ctx, d.Read, ScanValue[int], three, 9); err != nil || one != nil {
		t.Error("no row is nil, not an error", one, err)
	}
	if id, err := One(ctx, d.Read, ScanID, `SELECT 'ab-cd'`); err != nil || *id != "AB-CD" {
		t.Error("an id comes back uppercase", id, err)
	}

	stop := errors.New("stop")
	read := 0
	if err := Each(ctx, d.Read, func(Scan) error { read++; return stop }, three, 0); err != stop || read != 1 {
		t.Error("the first error ends it", read, err)
	}
	if _, err := List(ctx, d.Read, func(Scan) (int, error) { return 0, stop }, three, 0); err != stop {
		t.Error("a list passes the error on", err)
	}
	if _, err := One(ctx, d.Read, ScanValue[int], `SELECT * FROM no_such_table`); err == nil {
		t.Error("a query that fails is an error")
	}
	if _, err := List(ctx, d.Read, ScanValue[int], `SELECT * FROM no_such_table`); err == nil {
		t.Error("a query that fails is an error")
	}
	if used := d.Read.Stats().InUse; used != 0 {
		t.Error("connections not given back", used)
	}
}
