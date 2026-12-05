package records

import (
	"github.com/clutchlabsapp/mission-flow/server-go/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
)

// Visible is row-level sharing: whether the caller may see a record of the
// object with this owner, given they may read the object at all. A private
// object shows its records to their owner and to viewAll holders only.
func Visible(caller *auth.Context, schema meta.ObjectSchema, ownerID *string) bool {
	perm := caller.Object(schema.APIName)
	if caller.IsAdmin || perm.ViewAll || perm.ModifyAll {
		return true
	}
	if schema.SharingModel == meta.SharingPrivate {
		return ownerID != nil && *ownerID == caller.UserID
	}
	return true
}

// CanEdit is whether the caller may change a record with this owner: their
// own, any with modifyAll, or any on a public read/write object.
func CanEdit(caller *auth.Context, schema meta.ObjectSchema, ownerID *string) bool {
	perm := caller.Object(schema.APIName)
	if !perm.Edit {
		return false
	}
	if perm.ModifyAll || owns(caller, ownerID) {
		return true
	}
	return schema.SharingModel == meta.SharingPublicReadWrite
}

// CanDelete is whether the caller may delete a record with this owner:
// their own, or any with modifyAll.
func CanDelete(caller *auth.Context, schema meta.ObjectSchema, ownerID *string) bool {
	perm := caller.Object(schema.APIName)
	return perm.Delete && (perm.ModifyAll || owns(caller, ownerID))
}

func owns(caller *auth.Context, ownerID *string) bool {
	return ownerID != nil && *ownerID == caller.UserID
}
