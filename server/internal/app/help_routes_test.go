package app

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
	"github.com/clutchlabsapp/mission-flow/server/internal/help"
)

func helpDocs() fstest.MapFS {
	return fstest.MapFS{
		"README.md":       {Data: []byte("# Documentation\n\n[Guide](guide/README.md) [Admin](admin/README.md)\n")},
		"guide/README.md": {Data: []byte("# User Guide\n\n[Money](money.md)\n")},
		"guide/money.md":  {Data: []byte("# Money\n\nRecord a pledge. ![gift](../images/gift.png)\n")},
		"admin/README.md": {Data: []byte("# Administrator Guide\n\n[Forms](forms.md)\n")},
		"admin/forms.md":  {Data: []byte("# Forms\n\nBuild a pledge form.\n")},
		"images/gift.png": {Data: []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")},
	}
}

type helpList struct{ Pages []helpEntry }

func slugsOf(list helpList) string {
	var slugs []string
	for _, p := range list.Pages {
		slugs = append(slugs, p.Slug)
	}
	return strings.Join(slugs, ",")
}

func TestHelpIsReadByEveryoneAndWrittenByAdmins(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	a.HelpDocs = helpDocs()
	shipped, _ := help.Read(a.HelpDocs)
	if _, err := help.Sync(t.Context(), a.DB, shipped); err != nil {
		t.Fatal(err)
	}
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	user := &auth.Context{UserID: adaID, Name: "Ada"}

	// The administrator guide, and what is under it, is for admins.
	var list helpList
	if w := callAs(t, a, user, "GET", "/api/help", "", &list); w.Code != 200 || slugsOf(list) != "index,guide,guide/money" {
		t.Fatalf("a user's pages: %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, user, "GET", "/api/help/pages/admin/forms", "", nil); w.Code != 404 {
		t.Errorf("an admin page for a user: %d", w.Code)
	}
	if w := callAs(t, a, nil, "GET", "/api/help", "", nil); w.Code != 401 {
		t.Errorf("signed out: %d", w.Code)
	}
	var found struct{ Results []helpFound }
	if w := callAs(t, a, user, "GET", "/api/help/search?q=pledge", "", &found); w.Code != 200 || len(found.Results) != 1 {
		t.Errorf("a user's search: %d %s", w.Code, w.Body)
	}
	var page helpPageBody
	if w := callAs(t, a, user, "GET", "/api/help/pages/guide/money", "", &page); w.Code != 200 ||
		!strings.Contains(page.HTML, `src="/api/help/images/gift.png"`) || page.Body != "" || !page.Shipped {
		t.Fatalf("a page: %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, user, "GET", "/api/help/images/gift.png", "", nil); w.Code != 200 || w.Header().Get("Content-Type") != "image/png" {
		t.Errorf("a shipped picture: %d %v", w.Code, w.Header())
	}
	if w := callAs(t, a, user, "POST", "/api/admin/help", `{"title":"x","slug":"x"}`, nil); w.Code != 403 {
		t.Errorf("a user wrote: %d", w.Code)
	}

	// An admin edits a shipped page, then puts it back.
	callAs(t, a, admin, "GET", "/api/help/pages/guide/money", "", &page)
	edit := `{"title":"Money","slug":"guide/money","body":"Our own words.","adminOnly":false}`
	if w := callAs(t, a, admin, "PUT", "/api/admin/help/"+page.ID, edit, &page); w.Code != 200 || !page.Edited || page.HTML != "<p>Our own words.</p>\n" {
		t.Fatalf("edit: %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/help/"+page.ID+"/reset", "", &page); w.Code != 200 || page.Edited || !strings.Contains(page.Body, "Record a pledge") {
		t.Fatalf("reset: %d %s", w.Code, w.Body)
	}

	// A page of their own, moved first under the guide, then deleted.
	var guide helpPageBody
	callAs(t, a, admin, "GET", "/api/help/pages/guide", "", &guide)
	var policy helpPageBody
	body, _ := json.Marshal(map[string]any{"title": "Volunteer policy", "slug": "volunteer-policy", "body": "See [money](guide/money.md).", "parentId": guide.ID})
	if w := callAs(t, a, admin, "POST", "/api/admin/help", string(body), &policy); w.Code != 200 || !strings.Contains(policy.HTML, `href="/help/guide/money"`) {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/help/"+policy.ID+"/reset", "", nil); w.Code != 400 {
		t.Errorf("reset a page with no original: %d", w.Code)
	}
	if w := callAs(t, a, admin, "POST", "/api/admin/help/"+policy.ID+"/move", `{"parentId":"`+guide.ID+`","position":0}`, nil); w.Code != 200 {
		t.Fatalf("move: %d %s", w.Code, w.Body)
	}
	callAs(t, a, user, "GET", "/api/help", "", &list)
	if slugsOf(list) != "index,guide,volunteer-policy,guide/money" {
		t.Errorf("after the move: %s", slugsOf(list))
	}
	if w := callAs(t, a, admin, "DELETE", "/api/admin/help/"+guide.ID, "", nil); w.Code != 409 {
		t.Errorf("a page with pages under it: %d", w.Code)
	}
	if w := callAs(t, a, admin, "DELETE", "/api/admin/help/"+policy.ID, "", nil); w.Code >= 300 {
		t.Errorf("delete: %d %s", w.Code, w.Body)
	}

	var preview map[string]string
	if w := callAs(t, a, admin, "POST", "/api/admin/help/preview", `{"body":"**hi** <script>x</script>","slug":"x"}`, &preview); w.Code != 200 ||
		strings.Contains(preview["html"], "<script") || !strings.Contains(preview["html"], "<strong>hi</strong>") {
		t.Errorf("preview: %d %s", w.Code, w.Body)
	}
	w := upload(t, a, admin, "/api/admin/help/images", "Team Photo.png", "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDRmore", "")
	var uploaded map[string]string
	json.Unmarshal(w.Body.Bytes(), &uploaded)
	if w.Code != 200 || uploaded["markdown"] != "![](/api/help/images/team-photo.png)" {
		t.Fatalf("upload: %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, user, "GET", "/api/help/images/team-photo.png", "", nil); w.Code != 200 {
		t.Errorf("an uploaded picture: %d", w.Code)
	}
	if got := auditActions(t, a); got != "help.updated help.reset help.created help.moved help.deleted help.imageUploaded" {
		t.Errorf("audit: %s", got)
	}
}
