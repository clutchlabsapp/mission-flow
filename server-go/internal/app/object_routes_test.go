package app

import (
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/config"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/objects"
)

func TestObjectAdminRoutes(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	seedObjects(t, a)
	admin := &auth.Context{UserID: adaID, Name: "Ada", IsAdmin: true}
	if w := callAs(t, a, standardUser, "GET", "/api/admin/objects", "", nil); w.Code != http.StatusForbidden {
		t.Errorf("not an admin = %d", w.Code)
	}

	pet := `{"apiName":"pet","label":"Pet","labelPlural":"Pets","nameField":"name","fields":[
		{"apiName":"name","label":"Name","type":"text"},{"apiName":"legs","label":"Legs","type":"number"}]}`
	if w := callAs(t, a, admin, "POST", "/api/admin/objects", pet, nil); w.Code != http.StatusOK {
		t.Fatalf("create = %d %s", w.Code, w.Body)
	}
	var schema meta.ObjectSchema
	callAs(t, a, admin, "GET", "/api/admin/objects/pet", "", &schema)
	if schema.Label != "Pet" || len(schema.Fields) != 2 {
		t.Errorf("read = %+v", schema)
	}
	if w := callAs(t, a, admin, "PUT", "/api/admin/objects/person", pet, nil); w.Code != http.StatusBadRequest {
		t.Errorf("renamed = %d", w.Code)
	}
	changed := strings.Replace(pet, `"label":"Pet"`, `"label":"Animal"`, 1)
	if w := callAs(t, a, admin, "PUT", "/api/admin/objects/pet", changed, nil); w.Code != http.StatusOK {
		t.Errorf("update = %d %s", w.Code, w.Body)
	}
	var list []objects.Summary
	callAs(t, a, admin, "GET", "/api/admin/objects", "", &list)
	if len(list) != 4 {
		t.Errorf("list = %+v", list)
	}

	var check formulaResult
	callAs(t, a, admin, "POST", "/api/admin/objects/validate-formula", `{"expression":"legs * 2","objectApiName":"pet"}`, &check)
	if !check.Valid {
		t.Errorf("good formula = %+v", check)
	}
	callAs(t, a, admin, "POST", "/api/admin/objects/validate-formula", `{"expression":"wings","objectApiName":"pet"}`, &check)
	if check.Valid || check.Error == nil {
		t.Errorf("bad formula = %+v", check)
	}
	var report objects.IndexReport
	if w := callAs(t, a, admin, "POST", "/api/admin/objects/pet/reindex", "", &report); w.Code != http.StatusOK {
		t.Errorf("reindex = %d", w.Code)
	}
	var status map[string]any
	callAs(t, a, admin, "GET", "/api/admin/encryption", "", &status)
	if status["minimumKeyLength"] != 32.0 {
		t.Errorf("encryption = %v", status)
	}
	if w := callAs(t, a, admin, "DELETE", "/api/admin/objects/pet", "", nil); w.Code != http.StatusNoContent {
		t.Errorf("deactivate = %d %s", w.Code, w.Body)
	}
	if w := callAs(t, a, admin, "GET", "/api/records/pet", "", nil); w.Code != http.StatusNotFound {
		t.Errorf("records of an inactive object = %d", w.Code)
	}
	var actions int
	a.DB.Read.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE action LIKE 'object.%'`).Scan(&actions)
	if actions != 3 {
		t.Errorf("audited = %d", actions)
	}
}
