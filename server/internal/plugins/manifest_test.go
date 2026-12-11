package plugins

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

const goodManifest = `{"format":1,"id":"dupes","name":"Duplicate checker","version":"1.2.0",
	"permissions":["records.read:person","email.send"],"setup":{"objects":["setup/match.json"]}}`

func TestManifestsAreChecked(t *testing.T) {
	m, err := ParseManifest([]byte(goodManifest))
	if err != nil || m.Prefix() != "dupes__" {
		t.Fatalf("%+v %v", m, err)
	}
	cases := map[string]struct{ from, to, want string }{
		"format":       {`"format":1`, `"format":2`, "format 2"},
		"id":           {`"id":"dupes"`, `"id":"Dupes"`, "lowercase"},
		"reserved":     {`"id":"dupes"`, `"id":"system"`, "reserved"},
		"version":      {`"1.2.0"`, `"latest"`, "1.2.3"},
		"permission":   {`"email.send"`, `"files.delete"`, "Unknown permission"},
		"bare http":    {`"email.send"`, `"http"`, "needs what it is for"},
		"bare read":    {`"email.send"`, `"records.read"`, "needs what it is for"},
		"escape":       {`setup/match.json`, `../match.json`, "inside the plugin"},
		"absolute":     {`setup/match.json`, `/etc/match.json`, "inside the plugin"},
		"not json":     {`setup/match.json`, `setup/match.js`, "inside the plugin"},
		"empty":        {`"setup/match.json"`, ``, "adds nothing"},
		"screens":      {`"setup":`, `"screens":[{"id":"x","title":"X"}],"setup":`, "drawn by its logic"},
		"screen id":    {`"setup":`, `"logic":{"entry":"logic/index.ts"},"screens":[{"id":"9","title":"X"}],"setup":`, "screen's id"},
		"screen twice": {`"setup":`, `"logic":{"entry":"logic/index.ts"},"screens":[{"id":"a","title":"X"},{"id":"a","title":"Y"}],"setup":`, "listed twice"},
		"no title":     {`"setup":`, `"logic":{"entry":"logic/index.ts"},"screens":[{"id":"a","title":" "}],"setup":`, "needs a title"},
		"audience":     {`"setup":`, `"logic":{"entry":"logic/index.ts"},"screens":[{"id":"a","title":"X","audience":"all"}],"setup":`, "use admins or everyone"},
		"screen fetch": {`"setup":`, `"logic":{"entry":"logic/index.ts"},"screens":[{"id":"a","title":"X","fetch":true}],"setup":`, "needs an http permission"},
		"entry root":   {`"setup":`, `"logic":{"entry":"index.ts"},"setup":`, "inside a folder"},
		"entry json":   {`"setup":`, `"logic":{"entry":"logic/index.json"},"setup":`, "inside a folder"},
		"entry out":    {`"setup":`, `"logic":{"entry":"../logic/index.ts"},"setup":`, "inside a folder"},
		"save needs":   {`"setup":`, `"logic":{"entry":"logic/index.ts","beforeSave":["person"]},"setup":`, "records.write:person"},
		"event needs":  {`"setup":`, `"logic":{"entry":"logic/index.ts","events":["task"]},"setup":`, "records.read:task"},
		"schedule":     {`"setup":`, `"logic":{"entry":"logic/index.ts","schedules":[{"name":"n","every":"week"}]},"setup":`, "every \"hour\""},
		"sched name":   {`"setup":`, `"logic":{"entry":"logic/index.ts","schedules":[{"name":"9x","every":"day"}]},"setup":`, "letters"},
		"unknown":      {`"setup":`, `"sneaky":true,"setup":`, "not valid"},
		"too new":      {`"setup":`, `"minMissionFlowVersion":"99.0.0","setup":`, "needs Mission Flow 99.0.0"},
		"bad minimum":  {`"setup":`, `"minMissionFlowVersion":"soon","setup":`, "look like 0.1.0"},
	}
	if _, err := ParseManifest([]byte(strings.Replace(goodManifest, `"setup":`, `"minMissionFlowVersion":"0.0.1","setup":`, 1))); err != nil {
		t.Errorf("an older minimum: %v", err)
	}
	logic := `"logic":{"entry":"logic/index.ts","beforeSave":["dupes__match"],"events":["person","dupes__match"],
		"schedules":[{"name":"nightly","every":"day"},{"name":"hourly","every":"hour"}]},"setup":`
	if _, err := ParseManifest([]byte(strings.Replace(goodManifest, `"setup":`, logic, 1))); err != nil {
		t.Errorf("good logic: %v", err)
	}
	withScreen := strings.Replace(goodManifest, `"setup":`, `"logic":{"entry":"logic/index.ts"},"screens":[{"id":"overview","title":"Overview"}],"setup":`, 1)
	if m, err := ParseManifest([]byte(withScreen)); err != nil || m.FindScreen("overview") == nil || m.FindScreen("other") != nil {
		t.Errorf("a screen: %v", err)
	}
	logicOnly := strings.Replace(strings.Replace(goodManifest, `"setup":`, logic, 1), `"setup/match.json"`, ``, 1)
	if _, err := ParseManifest([]byte(logicOnly)); err != nil {
		t.Errorf("logic with no objects: %v", err)
	}
	for name, c := range cases {
		_, err := ParseManifest([]byte(strings.Replace(goodManifest, c.from, c.to, 1)))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestPluginObjectsCarryThePrefix(t *testing.T) {
	m, _ := ParseManifest([]byte(goodManifest))
	object := func(apiName, lookup string) meta.ObjectSchema {
		var schema meta.ObjectSchema
		err := json.Unmarshal([]byte(`{"apiName":"`+apiName+`","label":"Match","labelPlural":"Matches","nameField":"name",
			"sharingModel":"publicReadWrite","fields":[{"apiName":"name","label":"Name","type":"text"},
			{"apiName":"other","label":"Other","type":"reference","referenceTo":"`+lookup+`"}]}`), &schema)
		if err != nil {
			t.Fatal(err)
		}
		return schema
	}
	if err := m.CheckObject(object("dupes__match", "person")); err != nil {
		t.Errorf("own prefix, core lookup: %v", err)
	}
	if err := m.CheckObject(object("dupes__match", "dupes__group")); err != nil {
		t.Errorf("own object lookup: %v", err)
	}
	for name, schema := range map[string]meta.ObjectSchema{
		"no prefix":      object("match", "person"),
		"bare prefix":    object("dupes__", "person"),
		"another's":      object("other__match", "person"),
		"another lookup": object("dupes__match", "other__thing"),
	} {
		if m.CheckObject(schema) == nil {
			t.Errorf("%s: passed", name)
		}
	}
}
