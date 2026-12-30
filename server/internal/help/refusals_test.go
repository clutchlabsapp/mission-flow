package help

import (
	"context"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/files"
	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

func TestPagesAndPicturesThatCannotBeSaved(t *testing.T) {
	d := testdb.Migrated(t)
	ctx := context.Background()
	want := func(err error, text string) {
		t.Helper()
		if err == nil || !strings.Contains(err.Error(), text) {
			t.Errorf("%v, want %q", err, text)
		}
	}
	for size, text := range map[int]string{0: "is empty", files.MaximumBytes + 1: "must be under"} {
		_, err := SaveImage(ctx, d, docs(), "a.png", make([]byte, size), "image/png", nil)
		want(err, text)
	}
	gone := "00000000-0000-0000-0000-0000000000FF"
	want(Save(ctx, d, &Page{Title: " ", Slug: "a"}, nil), "needs a title")
	want(Save(ctx, d, &Page{Title: "A", Slug: "a", ParentID: &gone}, nil), "no longer exists")
}
