package jobs

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
)

func TestAJobThatCannotRunIsLeftOut(t *testing.T) {
	var log bytes.Buffer
	s := &Scheduler{DB: testDB(t), Log: slog.New(slog.NewTextHandler(&log, nil))}
	s.Sources = []Source{func(context.Context) ([]Job, error) { return []Job{{ID: "nothing"}}, nil }}
	tick(s)
	if !strings.Contains(log.String(), "a job was left out") {
		t.Errorf("log = %s", log.String())
	}
}
