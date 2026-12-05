package app

import (
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/config"
)

func TestDashboardsRunEachTileAsTheViewer(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"Ada","salary":10}}`, nil)

	var plain, grouped, private viewSummary
	callAs(t, a, admin, "POST", "/api/views", `{"name":"All","visibility":"shared","definition":{"objectApiName":"person","columns":["name"]}}`, &plain)
	callAs(t, a, admin, "POST", "/api/views", `{"name":"By name","visibility":"shared","definition":{"objectApiName":"person","columns":["name"],"summarizeBy":["name"]}}`, &grouped)
	callAs(t, a, admin, "POST", "/api/views", `{"name":"Mine","definition":{"objectApiName":"person","columns":["name"]}}`, &private)

	for body, want := range map[string]string{
		`{"name":"D","tiles":[{"viewId":"` + plain.ID + `","kind":"bar"}]}`:   "'All' is not summarized, so it has no groups to chart",
		`{"name":"D","tiles":[{"viewId":"` + plain.ID + `","kind":"gauge"}]}`: "A gauge needs a target to measure against",
		`{"name":"D","tiles":[{"viewId":"` + adaID + `"}]}`:                   "A tile names a view that does not exist",
		`{"name":" ","tiles":[]}`:                                             "A dashboard needs a name",
	} {
		if w := callAs(t, a, admin, "POST", "/api/dashboards", body, nil); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), want) {
			t.Errorf("%s: %d %s", body, w.Code, w.Body)
		}
	}

	var board dashboardSummary
	w := callAs(t, a, admin, "POST", "/api/dashboards", `{"name":"Board","visibility":"shared","tiles":[
		{"viewId":"`+plain.ID+`","kind":"table","width":2},
		{"viewId":"`+grouped.ID+`","kind":"pie"},
		{"viewId":"`+private.ID+`"}]}`, &board)
	if w.Code != http.StatusOK || len(board.Tiles) != 3 || board.Tiles[0].Width != 2 {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}

	reader := *standardUser
	reader.UserID = "7C9E6679-7425-40DE-944B-E07FC1F90AE7"
	var tiles []tileResult
	callAs(t, a, &reader, "GET", "/api/dashboards/"+board.ID+"/run", "", &tiles)
	if len(tiles) != 3 || tiles[0].Page.Total != 1 || tiles[1].Summary == nil || len(tiles[1].Summary.Groups) != 1 {
		t.Fatalf("tiles = %+v", tiles)
	}
	if tiles[2].Error == nil || *tiles[2].Error != "This tile's view is gone, or is not shared with you" || tiles[2].Page != nil {
		t.Errorf("private tile = %+v", tiles[2])
	}
	if w := callAs(t, a, &reader, "DELETE", "/api/dashboards/"+board.ID, "", nil); w.Code != http.StatusForbidden {
		t.Errorf("someone else's dashboard deleted: %d", w.Code)
	}
	var list []dashboardSummary
	callAs(t, a, &reader, "GET", "/api/dashboards", "", &list)
	if len(list) != 1 || list[0].CanEdit {
		t.Errorf("list = %+v", list)
	}
	if w := callAs(t, a, admin, "DELETE", "/api/dashboards/"+board.ID, "", nil); w.Code != http.StatusNoContent {
		t.Errorf("delete: %d", w.Code)
	}
}
