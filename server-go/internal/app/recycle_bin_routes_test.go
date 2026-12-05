package app

import (
	"net/http"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/config"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/records"
)

func TestRecycleBinRoutes(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	var person records.Record
	callAs(t, a, admin, "POST", "/api/records/person", `{"data":{"name":"Ada"}}`, &person)
	callAs(t, a, admin, "DELETE", "/api/records/person/"+person.ID, "", nil)

	if w := callAs(t, a, standardUser, "GET", "/api/admin/recycle-bin", "", nil); w.Code != http.StatusForbidden {
		t.Errorf("not an admin = %d", w.Code)
	}
	var bin records.BinPage
	callAs(t, a, admin, "GET", "/api/admin/recycle-bin?object=person&pageSize=500", "", &bin)
	if bin.Total != 1 || bin.Entries[0].Name != "Ada" || bin.PageSize != records.MaxBinPageSize {
		t.Fatalf("bin = %+v", bin)
	}
	var result binResult
	if callAs(t, a, admin, "POST", "/api/admin/recycle-bin/"+person.ID+"/restore", "{}", &result); result.Records != 1 {
		t.Errorf("restore = %+v", result)
	}
	callAs(t, a, admin, "DELETE", "/api/records/person/"+person.ID, "", nil)
	result = binResult{}
	if callAs(t, a, admin, "DELETE", "/api/admin/recycle-bin/"+person.ID, "", &result); result.Records != 1 {
		t.Errorf("purge = %+v", result)
	}
	if w := callAs(t, a, admin, "DELETE", "/api/admin/recycle-bin/"+person.ID, "", nil); w.Code != http.StatusNotFound {
		t.Errorf("purge again = %d", w.Code)
	}
	var n int
	a.DB.Read.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE action IN ('record.restored', 'record.purged')`).Scan(&n)
	if n != 2 {
		t.Errorf("audited = %d", n)
	}
}
