package objects

import (
	"context"
	"net/http"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// checkAccessRules checks each rule names groups and filters on stored
// fields only. A formula is worked out when read, and an encrypted value
// can't be compared, so the database could not tell which records a rule
// shares.
func checkAccessRules(schema meta.ObjectSchema) error {
	seen := map[string]bool{}
	query := records.Query{Schema: schema, Dialect: records.Dialect{Flavor: db.SQLite}}
	for _, rule := range schema.AccessRules {
		if err := checkAPIName(rule.APIName, "Access rule"); err != nil {
			return err
		}
		if seen[rule.APIName] {
			return fail("Duplicate access rule '%s'", rule.APIName)
		}
		seen[rule.APIName] = true
		if strings.TrimSpace(rule.Label) == "" {
			return fail("Access rule '%s' needs a label", rule.APIName)
		}
		if len(rule.Groups) == 0 {
			return fail("Access rule '%s' needs at least one group to share with", rule.Label)
		}
		for _, filter := range rule.Filters {
			target, ok := schema.Field(filter.Field)
			if !ok && !records.IsSystemField(filter.Field) {
				return fail("Access rule '%s' filters on unknown field '%s'", rule.Label, filter.Field)
			}
			if filter.Field == "createdBy" || filter.Field == "updatedBy" {
				return fail("Access rule '%s' cannot filter on who created or last changed a record; use its owner", rule.Label)
			}
			if ok && target.IsComputed() {
				return fail("Access rule '%s' cannot filter on '%s': a formula is worked out when read, so records can't be shared by it", rule.Label, target.Label)
			}
			if ok && target.Incomparable() != "" {
				return fail("Access rule '%s' cannot filter on '%s', which is %s", rule.Label, target.Label, target.Incomparable())
			}
			if _, err := query.Clause(filter); err != nil {
				return fail("Access rule '%s': %s", rule.Label, reason(err))
			}
			if filter.Op.IsRelativeDate() {
				if err := records.CheckDateFilter(filter, target, records.IsSystemField(filter.Field)); err != nil {
					return fail("Access rule '%s': %s", rule.Label, reason(err))
				}
			}
		}
	}
	return nil
}

// checkAccessGroups checks every group the access rules name exists, and
// tidies their ids.
func (a Admin) checkAccessGroups(ctx context.Context, schema *meta.ObjectSchema) error {
	if len(schema.AccessRules) == 0 {
		return nil
	}
	groups, err := store.Groups(ctx, a.DB)
	if err != nil {
		return err
	}
	known := map[string]bool{}
	for _, g := range groups {
		known[g.ID] = true
	}
	for i, rule := range schema.AccessRules {
		for j, id := range rule.Groups {
			id = strings.ToUpper(strings.TrimSpace(id))
			if !known[id] {
				return api.Fail(http.StatusBadRequest, "Access rule '"+rule.Label+"' shares with a group that doesn't exist")
			}
			schema.AccessRules[i].Groups[j] = id
		}
	}
	return nil
}
