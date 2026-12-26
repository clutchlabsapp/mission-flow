package pluginrun

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

// anyLogic checks and hears about whatever it is given.
const anyLogic = `export function beforeSave(record: any) {
  if (record.object === "person") return { changes: { firstName: record.data.firstName + "!" } }
}
export function onEvent(event: any) { console.log("heard", event.type, event.object) }
`

func TestAnAdministratorsAccessCoversEveryObjectHooks(t *testing.T) {
	ctx := context.Background()
	f := setupWith(t, plugins.Manifest{Format: 1, ID: "grants", Name: "Grants", Version: "1.0.0",
		Setup: plugins.Setup{Objects: []string{"objects/grant.json"}},
		Logic: &plugins.Logic{Entry: "logic/index.ts", BeforeSave: []string{"*"}, Events: []string{"*"}}}, anyLogic)
	heard := func() int {
		t.Helper()
		time.Sleep(10 * time.Millisecond)
		if err := f.runner.Events(ctx); err != nil {
			t.Fatal(err)
		}
		f.runner.FlushLogs()
		lines, err := Logs(ctx, f.d, "grants", 50)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, line := range lines {
			if strings.HasPrefix(line.Message, "heard created person") {
				n++
			}
		}
		return n
	}
	save := func(name string) string {
		t.Helper()
		record, err := f.admin.Create(ctx, f.person, meta.Data{"firstName": name}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return record.Data["firstName"].(string)
	}
	give := func(access ...plugins.ObjectAccess) {
		t.Helper()
		if _, err := (plugins.Installer{DB: f.d}).SetAccess(ctx, "grants", access); err != nil {
			t.Fatal(err)
		}
		f.runner.Reset()
	}

	// With nothing given, People's saves and changes don't reach it.
	if got := save("Ada"); got != "Ada" {
		t.Errorf("checked a person it can't change: %q", got)
	}
	if n := heard(); n != 0 {
		t.Errorf("heard %d changes to People it can't read", n)
	}

	// Read lets it hear about them, but not check them.
	give(plugins.ObjectAccess{APIName: "person", Read: true})
	if got := save("Bo"); got != "Bo" {
		t.Errorf("checked a person it may only read: %q", got)
	}
	if n := heard(); n != 1 {
		t.Errorf("with read, heard %d", n)
	}

	// Change lets it check them too.
	give(plugins.ObjectAccess{APIName: "person", Write: true})
	if got := save("Cy"); got != "Cy!" {
		t.Errorf("with change, the save was %q", got)
	}
	if n := heard(); n != 2 {
		t.Errorf("with change, heard %d in all", n)
	}

	// Taking it away stops both.
	give()
	if got := save("Di"); got != "Di" {
		t.Errorf("checked after access was taken away: %q", got)
	}
	if n := heard(); n != 2 {
		t.Errorf("heard after access was taken away: %d in all", n)
	}
}
