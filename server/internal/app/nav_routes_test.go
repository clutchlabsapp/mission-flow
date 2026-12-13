package app

import (
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

func TestSidebarFollowsProfileAndAccess(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	readPeople := meta.PermissionSet{Objects: map[string]meta.ObjectPermission{"person": {Read: true}}}
	staff := &store.Profile{Name: "Staff", Permissions: readPeople}
	if err := store.SaveProfile(t.Context(), a.DB, staff); err != nil {
		t.Fatal(err)
	}
	worker := &auth.Context{UserID: "worker", ProfileID: &staff.ID, Permissions: readPeople}
	var people viewSummary
	callAs(t, a, admin, "POST", "/api/views", `{"name":"Everyone","visibility":"shared","definition":{"objectApiName":"person","columns":["name"]}}`, &people)

	titles := func(groups []navGroupOut) string {
		var parts []string
		for _, g := range groups {
			var links []string
			for _, l := range g.Items {
				links = append(links, l.Title)
			}
			parts = append(parts, g.Title+":"+strings.Join(links, ","))
		}
		return strings.Join(parts, " | ")
	}

	// The standard sidebar, before anyone arranges one.
	var mine myNavOut
	if w := callAs(t, a, worker, "GET", "/api/nav", "", &mine); w.Code != http.StatusOK {
		t.Fatalf("nav = %d %s", w.Code, w.Body)
	}
	if got := titles(mine.Groups); got != ":Home | Objects:People | Analyze:Views,Dashboards,Help" || len(mine.Pins) != 0 {
		t.Errorf("standard = %q", got)
	}

	// The builder offers only what the profile can open.
	var built profileNavOut
	if w := callAs(t, a, admin, "GET", "/api/admin/profiles/"+staff.ID+"/nav", "", &built); w.Code != http.StatusOK || built.Custom {
		t.Fatalf("builder = %d %+v", w.Code, built)
	}
	offered := map[string]bool{}
	for _, o := range built.Options {
		offered[string(o.Type)+":"+o.Ref] = true
	}
	if !offered["object:person"] || offered["object:group"] || !offered["view:"+people.ID] || !offered["page:home"] {
		t.Errorf("options = %+v", built.Options)
	}

	nav := func(items string) string {
		return `{"groups":[{"title":"Work","items":[` + items + `]},{"title":"Empty","items":[]}]}`
	}
	for items, want := range map[string]string{
		`{"type":"object","ref":"group"}`:                         "Staff can't read Groups",
		`{"type":"object","ref":"spaceship"}`:                     "There is no object 'spaceship'",
		`{"type":"view","ref":"` + adaID + `"}`:                   "names a view that Staff can't open",
		`{"type":"record","ref":"person/` + adaID + `"}`:          "Records can be pinned",
		`{"type":"link","ref":"javascript:alert(1)","title":"x"}`: "could not be read",
	} {
		if w := callAs(t, a, admin, "PUT", "/api/admin/profiles/"+staff.ID+"/nav", nav(items), nil); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), want) {
			t.Errorf("%s: %d %s", items, w.Code, w.Body)
		}
	}
	if w := callAs(t, a, worker, "PUT", "/api/admin/profiles/"+staff.ID+"/nav", nav(""), nil); w.Code != http.StatusForbidden {
		t.Errorf("as staff = %d", w.Code)
	}
	good := nav(`{"type":"view","ref":"` + people.ID + `","title":"Our people"},{"type":"object","ref":"person"},
		{"type":"link","ref":"https://example.org/handbook","title":"Handbook"}`)
	if w := callAs(t, a, admin, "PUT", "/api/admin/profiles/"+staff.ID+"/nav", good, &built); w.Code != http.StatusOK || !built.Custom || len(built.Groups) != 2 {
		t.Fatalf("save = %d %s", w.Code, w.Body)
	}

	// The worker gets the arranged sidebar, without its empty group.
	callAs(t, a, worker, "GET", "/api/nav", "", &mine)
	if got := titles(mine.Groups); got != "Work:Our people,People,Handbook" {
		t.Errorf("arranged = %q", got)
	}
	if l := mine.Groups[0].Items; l[0].To != "/views/"+people.ID || l[1].To != "/o/person" || l[2].Href != "https://example.org/handbook" {
		t.Errorf("links = %+v", l)
	}
	// Losing read access takes the object, and its view, out of the sidebar.
	reader := &auth.Context{UserID: "reader", ProfileID: &staff.ID}
	callAs(t, a, reader, "GET", "/api/nav", "", &mine)
	if got := titles(mine.Groups); got != "Work:Handbook" {
		t.Errorf("without access = %q", got)
	}

	// Pins: in order, without repeats, records by their current name.
	var ada records.Record
	callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"Ada"}}`, &ada)
	pins := `{"pins":[{"type":"record","ref":"person/` + ada.ID + `"},{"type":"page","ref":"dashboards"},{"type":"page","ref":"dashboards"}]}`
	var saved []navLink
	if w := callAs(t, a, admin, "PUT", "/api/nav/pins", pins, &saved); w.Code != http.StatusOK || len(saved) != 2 {
		t.Fatalf("pins = %d %s", w.Code, w.Body)
	}
	callAs(t, a, admin, "PATCH", "/api/records/person/"+ada.ID, `{"data":{"name":"Ada Lovelace"}}`, nil)
	callAs(t, a, admin, "GET", "/api/nav", "", &mine)
	if len(mine.Pins) != 2 || mine.Pins[0].Title != "Ada Lovelace" || mine.Pins[0].To != "/o/person/"+ada.ID || mine.Pins[1].Title != "Dashboards" {
		t.Errorf("pins = %+v", mine.Pins)
	}
	many := ""
	for i := range 51 {
		many += `{"type":"link","title":"x","ref":"https://example.org/` + string(rune('a'+i%26)) + strings.Repeat("x", i/26) + `"},`
	}
	if w := callAs(t, a, admin, "PUT", "/api/nav/pins", `{"pins":[`+strings.TrimSuffix(many, ",")+`]}`, nil); w.Code != http.StatusBadRequest {
		t.Errorf("51 pins = %d", w.Code)
	}

	// Back to the standard sidebar.
	if w := callAs(t, a, admin, "DELETE", "/api/admin/profiles/"+staff.ID+"/nav", "", &built); w.Code != http.StatusOK || built.Custom {
		t.Errorf("reset = %d %+v", w.Code, built)
	}
	callAs(t, a, worker, "GET", "/api/nav", "", &mine)
	if got := titles(mine.Groups); !strings.HasPrefix(got, ":Home") {
		t.Errorf("after reset = %q", got)
	}
}
