// Package auth works out who is calling: a browser session or an API token,
// both of which act as a user.
package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// CookieName is the browser session cookie.
const CookieName = "mf_session"

// Context is the caller's identity. A token acts as its user, so everything
// downstream treats the two the same.
type Context struct {
	UserID string
	Name   string
	Email  string
	// IsAdmin is someone on the Admin profile: every admin permission type,
	// and every record.
	IsAdmin bool
	// ProfileID is the user's profile, for views shared with named profiles.
	ProfileID   *string
	Permissions meta.PermissionSet
	// Groups are the ids of every group the caller is in, directly or
	// through groups inside groups. Access rules share records with groups.
	Groups []string
	// TokenID is set when the caller used an API token rather than a session.
	TokenID *string
	// Via is the plugin a person is acting through, from its screen. Their
	// changes are theirs, marked as made through it.
	Via string
}

// IsToken is true when the caller used an API token.
func (c *Context) IsToken() bool { return c.TokenID != nil }

// InAny is whether the caller is in any of the groups.
func (c *Context) InAny(groups []string) bool {
	for _, mine := range c.Groups {
		for _, g := range groups {
			if strings.EqualFold(mine, g) {
				return true
			}
		}
	}
	return false
}

// Object is the caller's access to an object. Administrators have it all.
func (c *Context) Object(apiName string) meta.ObjectPermission {
	if c.IsAdmin {
		return meta.FullAccess
	}
	return c.Permissions.Object(apiName)
}

// Can is whether the caller holds any of the admin permission types.
// Administrators hold them all.
func (c *Context) Can(types ...meta.AdminType) bool {
	return c.IsAdmin || c.Permissions.HasAdmin(types...)
}

// HoldsAdmin is whether the caller holds any admin permission type at all.
func (c *Context) HoldsAdmin() bool { return c.IsAdmin || c.Permissions.HoldsAdmin() }

// FieldAccess is the caller's access to a field. Administrators edit all.
func (c *Context) FieldAccess(object, field string) meta.FieldAccess {
	if c.IsAdmin {
		return meta.FieldEdit
	}
	return c.Permissions.FieldAccessFor(object, field)
}

type contextKey struct{}

// With is a request carrying the caller's identity.
func With(r *http.Request, caller *Context) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), contextKey{}, caller))
}

// From is the caller, or nil when nobody is signed in.
func From(r *http.Request) *Context {
	caller, _ := r.Context().Value(contextKey{}).(*Context)
	return caller
}

// Require is the caller, or a 401.
func Require(r *http.Request) (*Context, error) {
	if caller := From(r); caller != nil {
		return caller, nil
	}
	return nil, api.Fail(http.StatusUnauthorized, "Not signed in")
}

// RequireType is the caller if they hold any of the admin permission types,
// or a 401 or 403.
func RequireType(r *http.Request, types ...meta.AdminType) (*Context, error) {
	caller, err := Require(r)
	if err != nil {
		return nil, err
	}
	if !caller.Can(types...) {
		return nil, NeedsType(types[0])
	}
	return caller, nil
}

// NeedsType is the refusal of someone without an admin permission type.
func NeedsType(t meta.AdminType) error {
	return api.Fail(http.StatusForbidden, "This needs the "+t.Label()+" admin permission type")
}

// RequireAdmin is the caller if they are on the Admin profile, or a 401 or
// 403: for the few things no admin permission type covers.
func RequireAdmin(r *http.Request) (*Context, error) {
	caller, err := Require(r)
	if err != nil {
		return nil, err
	}
	if !caller.IsAdmin {
		return nil, api.Fail(http.StatusForbidden, "Administrator access required")
	}
	return caller, nil
}
