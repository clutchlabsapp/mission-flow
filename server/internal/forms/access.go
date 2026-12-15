package forms

import (
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
)

// EntriesOpenTo is whether the caller may see and process the form's
// entries: an administrator, or someone whose profile the form names.
func (f Form) EntriesOpenTo(caller *auth.Context) bool {
	if caller == nil {
		return false
	}
	if caller.IsAdmin {
		return true
	}
	if caller.ProfileID == nil {
		return false
	}
	for _, profile := range f.EntryProfiles {
		if strings.EqualFold(profile, *caller.ProfileID) {
			return true
		}
	}
	return false
}
