package app

import (
	"encoding/json"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/pluginrun"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

const trackerFolder = "../../../examples/plugins/public-tracker"

// The Public Tracker sample plugin makes a page, and sends whoever opens it
// a published tracker's tasks: only those it picks, and only the details it
// shows.
func TestThePublicTrackerSendsOnlyWhatItsTrackerShows(t *testing.T) {
	if _, err := os.Stat(trackerFolder + "/" + plugins.ManifestFile); err != nil {
		t.Skip("the sample plugin isn't here")
	}
	a, admin := endpointApp(t)
	release, err := plugins.ReadRelease(os.DirFS(trackerFolder), "https://example.com/public-tracker")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := a.pluginInstaller().Plan(t.Context(), release)
	if err != nil {
		t.Fatal(err)
	}
	plan.Enabled = true
	if _, err := a.pluginInstaller().Install(t.Context(), plan, nil); err != nil {
		t.Fatal(err)
	}
	a.Plugins.Reset()

	service := a.Plugins.Service(admin)
	schemas, err := service.Schemas(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	create := func(object string, data meta.Data) string {
		t.Helper()
		record, err := service.Create(t.Context(), schemas[object], data, nil)
		if err != nil {
			t.Fatalf("%s %v: %v", object, data, err)
		}
		return record.ID
	}
	gala := create("initiative", meta.Data{"name": "Spring Gala"})
	mei := create("person", meta.Data{"firstName": "Mei", "lastName": "Chen", "email": "mei@example.org"})
	create("task", meta.Data{"subject": "Book the hall", "status": "inProgress", "priority": "high", "dueDate": "2027-03-05",
		"initiative": gala, "person": mei, "notes": "Ask for the discount"})
	create("task", meta.Data{"subject": "Print <b>programs</b>", "status": "open", "initiative": gala})
	create("task", meta.Data{"subject": "Dropped idea", "status": "cancelled", "initiative": gala})
	create("task", meta.Data{"subject": "Call about a gift", "status": "open"})

	const object = "publictracker__tracker"
	tracker := create(object, meta.Data{"title": "Gala </script> progress", "initiative": gala, "showPriority": true,
		"siteAddress": "https://Flow.example.org/setup"})
	change := func(data meta.Data) {
		t.Helper()
		if _, err := service.Update(t.Context(), schemas[object], tracker, data, nil); err != nil {
			t.Fatal(err)
		}
	}

	const address = "/api/plugins/publictracker/tasks?tracker="
	status := func(id string) int {
		return outside(t, a, "GET", address+id, "", "Origin", "https://neighbors.example.org").Code
	}
	if got := status(tracker); got != http.StatusNotFound {
		t.Errorf("before the endpoint is on: %d", got)
	}
	if err := a.Plugins.SetEndpoint(t.Context(), "publictracker", *release.Manifest.FindEndpoint("tasks"), true); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{tracker, gala, "", "nonsense"} {
		if got := status(id); got != http.StatusNotFound {
			t.Errorf("tracker %q, not published: %d", id, got)
		}
	}

	change(meta.Data{"published": true})
	ask := func() (string, map[string]any) {
		t.Helper()
		w := outside(t, a, "GET", address+tracker, "", "Origin", "https://neighbors.example.org")
		if w.Code != http.StatusOK || w.Header().Get("Access-Control-Allow-Origin") != "*" {
			t.Fatalf("published: %d %v %s", w.Code, w.Header(), w.Body)
		}
		var out map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return w.Body.String(), out
	}
	body, sent := ask()
	want := `[{"dueDate":"2027-03-05","heading":"Under way","priority":"High","title":"Book the hall"},` +
		`{"heading":"Planned","priority":"Normal","title":"Print \u003cb\u003eprograms\u003c/b\u003e"}]`
	if got, _ := json.Marshal(sent["tasks"]); string(got) != want {
		t.Errorf("tasks = %s\nwant    %s", got, want)
	}
	for _, secret := range []string{"Mei", mei, gala, "discount", "Dropped", "gift", "Spring Gala"} {
		if strings.Contains(body, secret) {
			t.Errorf("%q was sent: %s", secret, body)
		}
	}

	// A roadmap says the month, but the day only when it shows due dates.
	change(meta.Data{"layout": "roadmap", "showDueDate": false, "showNotes": true, "showInitiative": true, "showPriority": false,
		"statuses": "In Progress: Now\nWaiting: Now"})
	_, sent = ask()
	want = `[{"heading":"Now","initiative":"Spring Gala","month":"2027-03","notes":"Ask for the discount","title":"Book the hall"}]`
	if got, _ := json.Marshal(sent["tasks"]); string(got) != want {
		t.Errorf("roadmap tasks = %s\nwant            %s", got, want)
	}
	if got, _ := json.Marshal(sent["headings"]); string(got) != `["Now"]` {
		t.Errorf("headings = %s", got)
	}

	// The screen makes the page, with the address to ask in it and no task.
	view, err := a.Plugins.Screen(t.Context(), admin, "publictracker", "pages", pluginrun.ScreenRequest{})
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range []pluginrun.ScreenEvent{{Handler: "pick", Name: "tracker", Value: tracker}, {Handler: "make"}} {
		view, err = a.Plugins.Screen(t.Context(), admin, "publictracker", "pages",
			pluginrun.ScreenRequest{State: view.State, Token: view.Token, Event: &event})
		if err != nil {
			t.Fatal(err)
		}
	}
	found, err := service.Attachments(t.Context(), schemas[object], tracker)
	if err != nil || len(found) != 1 || found[0].Filename != "gala-script-progress.html" {
		t.Fatalf("files = %+v, %v", found, err)
	}
	file, err := service.File(t.Context(), found[0].FileID)
	if err != nil {
		t.Fatal(err)
	}
	html := string(file.Bytes)
	if !strings.Contains(html, `const address = "https://flow.example.org`+address+tracker+`"`) ||
		strings.Contains(html, "Gala </script>") || strings.Contains(html, "Book the hall") ||
		len(regexp.MustCompile(`</script>`).FindAllString(html, -1)) != 1 {
		t.Errorf("the page = %s", html)
	}

	// The next tracker copies the address. Mistakes are named on their field.
	next, err := service.Create(t.Context(), schemas[object], meta.Data{"title": "Roadmap"}, nil)
	if err != nil || next.Data["siteAddress"] != "https://flow.example.org" || next.Data["published"] == true {
		t.Errorf("the next tracker = %v, %v", next.Data, err)
	}
	for field, value := range map[string]string{"siteAddress": "http://flow.example.org", "statuses": "Open: A\nopen: B"} {
		if _, err := service.Create(t.Context(), schemas[object], meta.Data{"title": "Bad", field: value}, nil); err == nil {
			t.Errorf("%s %q was saved", field, value)
		}
	}
	// Without its initiative, the tracker would show every task.
	if err := service.Delete(t.Context(), schemas["initiative"], gala); err == nil {
		t.Error("an initiative a tracker is limited to was deleted")
	}
}
