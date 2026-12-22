package meta

import (
	"fmt"
	"slices"
)

// AdminType is one part of Setup a profile can open to its people. A profile
// holds any mix; the Admin profile always has them all. They are rights over
// how the organization is set up, never over records.
type AdminType string

const (
	AdminProfiles   AdminType = "profiles"
	AdminPlugins    AdminType = "plugins"
	AdminUsers      AdminType = "users"
	AdminData       AdminType = "data"
	AdminEmail      AdminType = "email"
	AdminForms      AdminType = "forms"
	AdminOperations AdminType = "operations"
	AdminLook       AdminType = "look"
	AdminOversight  AdminType = "oversight"
)

var adminTypeLabels = map[AdminType]string{
	AdminProfiles:   "Profiles",
	AdminPlugins:    "Plugins and payments",
	AdminUsers:      "Users and access",
	AdminData:       "Data model",
	AdminEmail:      "Email",
	AdminForms:      "Forms",
	AdminOperations: "Operations",
	AdminLook:       "Look and navigation",
	AdminOversight:  "Oversight",
}

// AdminTypes is every admin permission type, highest risk first.
func AdminTypes() []AdminType {
	return []AdminType{AdminProfiles, AdminPlugins, AdminUsers, AdminData, AdminEmail, AdminForms,
		AdminOperations, AdminLook, AdminOversight}
}

// Label is the type's name on screen.
func (t AdminType) Label() string { return adminTypeLabels[t] }

// HasAdmin is whether the profile holds any of the types.
func (p PermissionSet) HasAdmin(types ...AdminType) bool {
	return slices.ContainsFunc(types, func(t AdminType) bool { return slices.Contains(p.AdminTypes, t) })
}

// HoldsAdmin is whether the profile holds any admin permission type at all.
func (p PermissionSet) HoldsAdmin() bool { return p.HasAdmin(AdminTypes()...) }

// CheckAdminTypes refuses a type that doesn't exist, and puts the rest in
// order, each once.
func (p *PermissionSet) CheckAdminTypes() error {
	for _, t := range p.AdminTypes {
		if t.Label() == "" {
			return fmt.Errorf("there is no admin permission type '%s'", t)
		}
	}
	if p.AdminTypes == nil {
		return nil
	}
	held := p.AdminTypes
	p.AdminTypes = []AdminType{}
	for _, t := range AdminTypes() {
		if slices.Contains(held, t) {
			p.AdminTypes = append(p.AdminTypes, t)
		}
	}
	return nil
}
