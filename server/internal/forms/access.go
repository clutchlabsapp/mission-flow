package forms

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

// A form's entries are private: administrators see and process them all,
// and its access rules let groups in, to every entry or to those passing
// the rule's filters, read only or able to change an entry's status.

// rulesFor is the form's turned-on rules that share with one of the
// caller's groups.
func (f Form) rulesFor(caller *auth.Context) []meta.AccessRule {
	if caller == nil {
		return nil
	}
	var out []meta.AccessRule
	for _, rule := range f.AccessRules {
		if rule.Active && caller.InAny(rule.Groups) {
			out = append(out, rule)
		}
	}
	return out
}

// EntriesOpenTo is whether the caller may see any of the form's entries:
// an administrator, or someone in a group one of its rules shares with.
func (f Form) EntriesOpenTo(caller *auth.Context) bool {
	return caller != nil && (caller.IsAdmin || len(f.rulesFor(caller)) > 0)
}

// SharesWithGroups is whether the form lets any group in at all, rather
// than keeping its entries for administrators alone. A profile cannot match
// a rule, since groups hold people rather than profiles, so this is as much
// as a profile-based screen can know.
func (f Form) SharesWithGroups() bool {
	for _, rule := range f.AccessRules {
		if rule.Active && len(rule.Groups) > 0 {
			return true
		}
	}
	return false
}

// SeesAll is whether the caller sees every entry: an administrator, or
// someone a rule without filters shares with.
func (f Form) SeesAll(caller *auth.Context) bool {
	if caller != nil && caller.IsAdmin {
		return true
	}
	for _, rule := range f.rulesFor(caller) {
		if len(rule.Filters) == 0 {
			return true
		}
	}
	return false
}

// EntryAccess is what the caller may do with an entry, given with its
// encrypted answers opened: edit, read, or nothing ("").
func (f Form) EntryAccess(caller *auth.Context, e Entry) meta.AccessLevel {
	if caller == nil {
		return ""
	}
	if caller.IsAdmin {
		return meta.AccessEdit
	}
	var access meta.AccessLevel
	var line *records.Record
	var fields meta.ObjectSchema
	for _, rule := range f.rulesFor(caller) {
		if access == meta.AccessEdit || (access == meta.AccessRead && rule.Access != meta.AccessEdit) {
			continue
		}
		if len(rule.Filters) == 0 {
			access = rule.Access
			continue
		}
		if line == nil {
			all, _ := f.Definition.ReportFields("")
			fields = meta.ObjectSchema{Fields: all}
			line = &lines(f.Definition, []Entry{e}, "")[0]
		}
		if entryMatches(rule, *line, fields) {
			access = rule.Access
		}
	}
	return access
}

func entryMatches(rule meta.AccessRule, line records.Record, fields meta.ObjectSchema) bool {
	for _, filter := range rule.Filters {
		field, ok := fields.Field(filter.Field)
		if !ok {
			return false
		}
		if matched, err := records.MatchFilter(filter, line.Data[filter.Field], field); err != nil || !matched {
			return false
		}
	}
	return true
}

var ruleName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)

// CheckAccessRules checks each rule has a name, a label and groups, and
// filters on the entry's status, when it was sent, or a question that
// isn't a repeating one. Encrypted answers can be used: entries are
// matched once opened.
func (d Definition) CheckAccessRules(rules []meta.AccessRule) error {
	fields, _ := d.ReportFields("")
	schema := meta.ObjectSchema{Fields: fields}
	seen := map[string]bool{}
	for _, rule := range rules {
		if !ruleName.MatchString(rule.APIName) {
			return api.Fail(http.StatusBadRequest, fmt.Sprintf("Access rule API name '%s' must start with a letter and use only letters, digits and underscores", rule.APIName))
		}
		if seen[rule.APIName] {
			return api.Fail(http.StatusBadRequest, fmt.Sprintf("Duplicate access rule '%s'", rule.APIName))
		}
		seen[rule.APIName] = true
		if strings.TrimSpace(rule.Label) == "" {
			return api.Fail(http.StatusBadRequest, fmt.Sprintf("Access rule '%s' needs a label", rule.APIName))
		}
		if len(rule.Groups) == 0 {
			return api.Fail(http.StatusBadRequest, fmt.Sprintf("Access rule '%s' needs at least one group to share with", rule.Label))
		}
		if rule.Access != meta.AccessRead && rule.Access != meta.AccessEdit {
			return api.Fail(http.StatusBadRequest, fmt.Sprintf("Access rule '%s' must give read or edit access", rule.Label))
		}
		if err := CheckReport(meta.ViewDef{Filters: rule.Filters}, schema); err != nil {
			var abort api.Abort
			if errors.As(err, &abort) {
				return api.Fail(http.StatusBadRequest, fmt.Sprintf("Access rule '%s': %s", rule.Label, abort.Reason))
			}
			return err
		}
	}
	return nil
}

// Visible is the entries the caller may see, given with their encrypted
// answers opened, in the order given.
func (f Form) Visible(caller *auth.Context, entries []Entry) []Entry {
	if f.SeesAll(caller) {
		return entries
	}
	out := []Entry{}
	for _, e := range entries {
		if f.EntryAccess(caller, e) != "" {
			out = append(out, e)
		}
	}
	return out
}
