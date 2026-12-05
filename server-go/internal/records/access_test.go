package records

import (
	"testing"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
)

func TestSharingRules(t *testing.T) {
	me, other := "ME", "OTHER"
	caller := func(perm meta.ObjectPermission) *auth.Context {
		return &auth.Context{UserID: me, Permissions: meta.PermissionSet{Objects: map[string]meta.ObjectPermission{"o": perm}}}
	}
	schema := func(model meta.SharingModel) meta.ObjectSchema {
		return meta.ObjectSchema{APIName: "o", SharingModel: model}
	}
	basic := meta.ObjectPermission{Read: true, Edit: true, Delete: true}

	if Visible(caller(basic), schema(meta.SharingPrivate), &other) || !Visible(caller(basic), schema(meta.SharingPrivate), &me) {
		t.Error("private records show to their owner only")
	}
	if !Visible(caller(meta.ObjectPermission{Read: true, ViewAll: true}), schema(meta.SharingPrivate), &other) {
		t.Error("viewAll sees everything")
	}
	if !Visible(caller(basic), schema(meta.SharingPublicRead), nil) {
		t.Error("public records show to everyone")
	}
	if CanEdit(caller(basic), schema(meta.SharingPublicRead), &other) || !CanEdit(caller(basic), schema(meta.SharingPublicReadWrite), &other) {
		t.Error("others' records are editable on read/write objects only")
	}
	if CanEdit(caller(meta.ObjectPermission{Read: true}), schema(meta.SharingPublicReadWrite), &me) {
		t.Error("editing needs the edit permission")
	}
	if CanDelete(caller(basic), schema(meta.SharingPublicReadWrite), &other) || !CanDelete(caller(basic), schema(meta.SharingPrivate), &me) {
		t.Error("only owners delete without modifyAll")
	}
	if !CanDelete(&auth.Context{UserID: me, IsAdmin: true}, schema(meta.SharingPrivate), nil) {
		t.Error("administrators delete anything")
	}
}
