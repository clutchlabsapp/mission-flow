package migrate

import (
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
)

func TestAnUnknownColumnTypeStopsTheMigration(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("made a column of no known type")
		}
	}()
	AddColumnSQL("t", Column{Name: "c", Type: 99}, db.SQLite)
}
