package jobs

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/testdb"
)

func TestAJobThatCannotRunIsLeftOut(t *testing.T) {
	var log bytes.Buffer
	s := &Scheduler{DB: testdb.Migrated(t), Log: slog.New(slog.NewTextHandler(&log, nil))}
	s.Sources = []Source{func(context.Context) ([]Job, error) { return []Job{{ID: "nothing"}}, nil }}
	tick(s)
	if !strings.Contains(log.String(), "a job was left out") {
		t.Errorf("log = %s", log.String())
	}
}
