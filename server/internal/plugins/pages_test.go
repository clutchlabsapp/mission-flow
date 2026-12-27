package plugins

import (
	"strings"
	"testing"
)

const siteManifest = `{"format":1,"id":"site","name":"Site","version":"1.0.0","permissions":["site.scripts"],
	"logic":{"entry":"logic/index.ts"},
	"pages":[{"id":"home","title":"Home","address":"/welcome-home"},{"id":"spring","title":"Spring fair","address":"/events/spring"}]}`

func TestPagesAreChecked(t *testing.T) {
	m, err := ParseManifest([]byte(siteManifest))
	if err != nil || m.FindPage("spring").Address != "/events/spring" || !m.RunsScripts() {
		t.Fatalf("%+v %v", m, err)
	}
	cases := map[string]struct{ from, to, want string }{
		"no logic":       {`"logic":{"entry":"logic/index.ts"},`, `"setup":{"objects":["a.json"]},`, "drawn by its logic"},
		"id":             {`"id":"home"`, `"id":"9home"`, "page's id"},
		"twice":          {`"id":"spring"`, `"id":"home"`, "listed twice"},
		"title":          {`"title":"Home"`, `"title":" "`, "needs a title"},
		"capitals":       {`/welcome-home`, `/Welcome`, "isn't a page address"},
		"dot":            {`/welcome-home`, `/donate.html`, "isn't a page address"},
		"no slash":       {`/welcome-home`, `donate`, "isn't a page address"},
		"too deep":       {`/welcome-home`, `/a/b/c/d/e`, "isn't a page address"},
		"app's":          {`/welcome-home`, `/login`, "uses the address"},
		"app's below":    {`/welcome-home`, `/admin/pages`, "uses the address"},
		"plugin screens": {`/welcome-home`, `/p/home`, "uses the address"},
		"same address":   {`/events/spring`, `/welcome-home`, "Two pages"},
		"scripts named":  {`"site.scripts"`, `"site.scripts:home"`, "names nothing"},
	}
	for name, c := range cases {
		changed := strings.Replace(siteManifest, c.from, c.to, 1)
		if changed == siteManifest {
			t.Fatalf("%s: nothing replaced", name)
		}
		if _, err := ParseManifest([]byte(changed)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for address, reserved := range map[string]bool{"/donate": false, "/api": true, "/api/x": true, "/apis": false, "/f/x": true} {
		if AddressReserved(address) != reserved {
			t.Errorf("%s reserved = %v", address, !reserved)
		}
	}
}
