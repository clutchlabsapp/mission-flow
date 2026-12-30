package plugins

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/go-git/go-git/v5/plumbing/transport"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/netguard"
)

func refused(t *testing.T, what string, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("%s: %v, want %q", what, err, want)
	}
}

func TestMoreManifestsAreRefused(t *testing.T) {
	endpoints := ""
	for i := range 21 {
		endpoints += fmt.Sprintf(`{"id":"e%d","title":"E"},`, i)
	}
	for _, c := range []struct{ manifest, from, to, want string }{
		{goodManifest, `"name":"Duplicate checker"`, `"name":" "`, "needs a name"},
		{goodManifest, `"setup":`, `"logic":{"entry":"logic/index.ts"},"endpoints":[` + strings.TrimSuffix(endpoints, ",") + `],"setup":`, "up to 20 endpoints"},
		{goodManifest, `"setup":`, `"logic":{"entry":"logic/index.ts","schedules":[{"name":"n","every":"day"},{"name":"n","every":"day"}]},"setup":`, "listed twice"},
		{payManifest, `"id":"paypal",`, `"id":"pay pal",`, "connection's id"},
		{payManifest, `"key":"secret"`, `"key":"clientId"`, "lists the field 'clientId' twice"},
		{payManifest, `"key":"secret"`, `"key":"a b"`, "A field's key"},
		{payManifest, `["USD"]`, `[]`, "must list the currencies"},
	} {
		changed := strings.Replace(c.manifest, c.from, c.to, 1)
		if changed == c.manifest {
			t.Fatalf("%s: nothing replaced", c.want)
		}
		_, err := ParseManifest([]byte(changed))
		refused(t, c.to, err, c.want)
	}

	good := Connection{ID: "pay", Label: "Pay", Hosts: []string{"a.example.com"}, Auth: ConnectionAuth{Kind: AuthHeader, Header: "X-Key", Token: "key"},
		Fields: []ConnectionField{{Key: "key", Label: "Key", Secret: true}}}
	for want, change := range map[string]func(m *Manifest, c *Connection){
		"needs a label of up to 60 characters":   func(_ *Manifest, c *Connection) { c.Label = "" },
		"needs 1 to 10 hosts":                    func(_ *Manifest, c *Connection) { c.Hosts = nil },
		"needs 1 to 10 fields":                   func(_ *Manifest, c *Connection) { c.Fields = nil },
		"The field 'key' in the connection":      func(_ *Manifest, c *Connection) { c.Fields = []ConnectionField{{Key: "key", Secret: true}} },
		"the header its token goes in":           func(_ *Manifest, c *Connection) { c.Auth.Header = "a b" },
		"A plugin takes payments with its logic": func(m *Manifest, _ *Connection) { m.Logic, m.Connections, m.Payments = nil, nil, &Payments{} },
	} {
		c := good
		m := Manifest{Logic: &Logic{Entry: "logic/index.ts"}, Connections: []Connection{c}}
		change(&m, &c)
		if len(m.Connections) > 0 {
			m.Connections[0] = c
		}
		refused(t, want, m.checkConnections(), want)
	}
}

func objectsList(n int) string {
	names := make([]string, n)
	for i := range names {
		names[i] = fmt.Sprintf(`"objects/o%d.json"`, i)
	}
	return strings.Join(names, ",")
}

// Limits keep a release small, read from a repository or from a folder.
func TestReleasesPastTheirLimitsAreRefused(t *testing.T) {
	const manifest = `{"format":1,"id":"grants","name":"Grants","version":"1.0.0",%s}`
	logic := fmt.Sprintf(manifest, `"logic":{"entry":"logic/main.ts"}`)
	many := map[string]string{ManifestFile: logic, "logic/main.ts": "export default {}"}
	for i := range maxFiles {
		many[fmt.Sprintf("logic/f%d.ts", i)] = ""
	}
	large := map[string]string{ManifestFile: logic, "logic/main.ts": "export default {}"}
	for i := range maxCodeSize/maxFileSize + 1 {
		large[fmt.Sprintf("logic/f%d.ts", i)] = strings.Repeat("//", maxFileSize/2)
	}
	for want, files := range map[string]map[string]string{
		"lists more than 200 files": {ManifestFile: fmt.Sprintf(manifest, `"setup":{"objects":[`+objectsList(maxFiles+1)+`]}`)},
		"holds more than 200 code":  many,
		"is larger than 2 MB":       large,
	} {
		repo := newPluginRepo(t)
		repo.tag("v1.0.0", repo.commit(files), false)
		_, err := Fetch(context.Background(), repo.url(), "v1.0.0", "")
		refused(t, "repository", err, want)
		folder := fstest.MapFS{}
		for name, text := range files {
			folder[name] = &fstest.MapFile{Data: []byte(text)}
		}
		_, err = ReadRelease(folder, "builtin:x")
		refused(t, "folder", err, want)
	}
	repo := newPluginRepo(t)
	repo.tag("v1.0.0", repo.commit(map[string]string{ManifestFile: logic, "logic/main.ts": strings.Repeat("/", maxFileSize+1)}), false)
	_, err := Fetch(context.Background(), repo.url(), "v1.0.0", "")
	refused(t, "one large file", err, "is larger than 256 KB")
}

func TestUnreachableRepositoriesSayWhy(t *testing.T) {
	for want, cause := range map[string]error{
		"was not found":     transport.ErrAuthenticationRequired,
		"took too long":     context.DeadlineExceeded,
		"is larger than":    fmt.Errorf("x: %w", netguard.ErrTooLarge),
		"could not be read": errors.New("odd"),
	} {
		refused(t, want, unreachable(cause), want)
	}
	if got := api.ReasonOf(errors.New("plain")); got != "plain" {
		t.Errorf("reason = %q", got)
	}
}

func TestPackagesCannotReachIntoThePlugin(t *testing.T) {
	approvedPackages["shipped"] = `import x from "./index.js"; export default x`
	defer delete(approvedPackages, "shipped")
	_, err := Bundle(map[string][]byte{"logic/index.js": []byte(`import x from "shipped"; export { x }`)}, "logic/index.js")
	refused(t, "a package", err, "cannot be imported from here")
}

func TestACatalogThatIsNotThereIsAnError(t *testing.T) {
	status := http.StatusNotFound
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status); w.Write([]byte("format: 1")) }))
	defer server.Close()
	_, err := fetchCatalog(context.Background(), server.URL, http.DefaultTransport)
	refused(t, "missing", err, "answered 404")
	status = http.StatusOK
	if text, err := fetchCatalog(context.Background(), server.URL, http.DefaultTransport); err != nil || !bytes.Equal(text, []byte("format: 1")) {
		t.Errorf("%s %v", text, err)
	}
}

func TestOnlyPluginsWithoutObjectsAreUpdatedInPlace(t *testing.T) {
	ctx := context.Background()
	i, _ := installer(t)
	const repo = "https://github.com/acme/grants"
	_, err := i.Update(ctx, release(repo))
	refused(t, "not installed", err, "Only an installed plugin")
	plan, err := i.Plan(ctx, release(repo, funderJSON))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := i.Install(ctx, plan, nil); err != nil {
		t.Fatal(err)
	}
	_, err = i.Update(ctx, release(repo, funderJSON))
	refused(t, "with objects", err, "can't be updated in place")
}
