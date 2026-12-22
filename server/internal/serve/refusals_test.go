package serve

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/clutchlabsapp/mission-flow/server/internal/config"
)

func TestStartingWarnsAboutWhatIsMissing(t *testing.T) {
	var out bytes.Buffer
	log := slog.New(slog.NewTextHandler(&out, nil))
	emailWorker(config.Config{EmailLogOnly: true}, nil, nil, log)
	syncHelp(context.Background(), nil, fstest.MapFS{}, log)
	for _, want := range []string{"never delivered", "no docs to start"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("didn't warn: %s", want)
		}
	}
}
