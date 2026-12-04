package auth

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/api"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
)

func TestAdministratorsBypassPermissions(t *testing.T) {
	none := meta.PermissionSet{Fields: map[string]meta.FieldAccess{"person.salary": meta.FieldHidden}}
	admin := &Context{IsAdmin: true, Permissions: none}
	user := &Context{Permissions: none}
	if !admin.Object("person").ModifyAll || user.Object("person").Read {
		t.Error("object access")
	}
	if admin.FieldAccess("person", "salary") != meta.FieldEdit || user.FieldAccess("person", "salary") != meta.FieldHidden {
		t.Error("field access")
	}
}

func TestRequiringASignedInCaller(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	if _, err := Require(r); err.(api.Abort).Status != 401 {
		t.Error(err)
	}
	r = With(r, &Context{UserID: "U"})
	if caller, err := Require(r); err != nil || caller.UserID != "U" {
		t.Error(err)
	}
	if _, err := RequireAdmin(r); err.(api.Abort).Status != 403 {
		t.Error(err)
	}
}

// Hashes must match the Swift server's, so existing tokens keep working.
func TestTokenHashesAreHexSHA256(t *testing.T) {
	if got := HashAPIToken("mf_abc"); got != "d15e64b93a596dd3e1a2b1614ae5e92f7501acf1dfc38f53c49d6e2b39ad0719" {
		t.Error(got)
	}
	plaintext, hash, prefix := NewAPIToken()
	if !strings.HasPrefix(plaintext, "mf_") || len(plaintext) != 46 || strings.ContainsAny(plaintext, "+/=") ||
		hash != HashAPIToken(plaintext) || prefix != plaintext[:11] {
		t.Error(plaintext, hash, prefix)
	}
	if token := NewSessionToken(); len(token) != 44 || strings.Contains(token, "/") {
		t.Error(token)
	}
}
