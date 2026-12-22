package desktop

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// atMessage does something as one message is logged.
type atMessage struct {
	slog.Handler
	text string
	do   func()
}

func (h atMessage) Handle(ctx context.Context, r slog.Record) error {
	if strings.Contains(r.Message, h.text) {
		h.do()
	}
	return nil
}

// When a bad backup can't be undone either, the app stops, and what was
// set aside is still there.
func TestABadBackupThatCannotBeUndoneStopsTheApp(t *testing.T) {
	p := testPaths(t)
	ctx := context.Background()
	shell := func() *fakeShell { return &fakeShell{saved: map[string][]byte{}, quit: make(chan struct{})} }
	first, err := Start(ctx, p, shell(), quiet)
	if err != nil {
		t.Fatal(err)
	}
	first.Stop()
	if err := os.WriteFile(p.Restore, []byte("not a database, whatever it is called"), 0o600); err != nil {
		t.Fatal(err)
	}
	log := slog.New(atMessage{quiet.Handler(), "restored backup won't open", func() {
		os.RemoveAll(p.Database)
		blocked(t, p.Database)
	}})
	if r, err := Start(ctx, p, shell(), log); err == nil {
		r.Stop()
		t.Fatal("started without its data")
	}
	kept, _ := filepath.Glob(filepath.Join(p.Data, "before-restore-*", filepath.Base(p.Database)))
	if len(kept) != 1 {
		t.Errorf("the data set aside is gone: %v", kept)
	}
}
