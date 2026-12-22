package app

import (
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// User groups, which access rules share private records with.
func (a *App) groupRoutes(router *api.Router) {
	router.Handle("GET /api/admin/groups", a.adminGroups)
	router.Handle("POST /api/admin/groups", a.createGroup)
	router.Handle("GET /api/admin/groups/{id}", a.adminGroup)
	router.Handle("PUT /api/admin/groups/{id}", a.updateGroup)
	router.Handle("DELETE /api/admin/groups/{id}", a.deleteGroup)
}

// adminGroups is every group. Data model and Forms pick groups for access
// rules, so they get the names without who is in them.
func (a *App) adminGroups(r *http.Request) (any, error) {
	caller, err := auth.RequireType(r, meta.AdminUsers, meta.AdminData, meta.AdminForms)
	if err != nil {
		return nil, err
	}
	groups, err := store.Groups(r.Context(), a.DB)
	if !caller.Can(meta.AdminUsers) {
		for i := range groups {
			groups[i].Users, groups[i].Groups = []string{}, []string{}
		}
	}
	return groups, err
}

func (a *App) findGroup(r *http.Request) (*store.Group, error) {
	if _, err := auth.RequireType(r, meta.AdminUsers); err != nil {
		return nil, err
	}
	group, err := store.GroupByID(r.Context(), a.DB, r.PathValue("id"))
	if err == nil && group == nil {
		err = api.Fail(http.StatusNotFound, "Group not found")
	}
	return group, err
}

func (a *App) adminGroup(r *http.Request) (any, error) {
	return a.findGroup(r)
}

// groupInput is a group as the admin screen sends it.
type groupInput struct {
	Name        string   `json:"name"`
	Description *string  `json:"description"`
	Users       []string `json:"users"`
	Groups      []string `json:"groups"`
}

func readGroup(r *http.Request, into *store.Group) error {
	var input groupInput
	if err := api.DecodeRequired(r, &input, "name"); err != nil {
		return err
	}
	if strings.TrimSpace(input.Name) == "" {
		return api.Fail(http.StatusBadRequest, "A group needs a name")
	}
	into.Name, into.Description = strings.TrimSpace(input.Name), input.Description
	into.Users, into.Groups = input.Users, input.Groups
	return nil
}

func (a *App) saveGroup(r *http.Request, group *store.Group) error {
	err := store.SaveGroup(r.Context(), a.DB, group)
	switch {
	case errors.Is(err, store.ErrGroupNameTaken):
		return api.Fail(http.StatusConflict, "A group with that name already exists")
	case errors.Is(err, store.ErrGroupLoop):
		return api.Fail(http.StatusBadRequest, "A group can't be inside itself, even through other groups")
	case errors.Is(err, store.ErrGroupUnknownMember):
		return api.Fail(http.StatusBadRequest, "A group can only hold people and groups that exist")
	}
	return err
}

func groupDetail(g *store.Group) map[string]any {
	return map[string]any{"name": g.Name, "users": g.Users, "groups": g.Groups}
}

func (a *App) createGroup(r *http.Request) (any, error) {
	if _, err := auth.RequireType(r, meta.AdminUsers); err != nil {
		return nil, err
	}
	var group store.Group
	if err := readGroup(r, &group); err != nil {
		return nil, err
	}
	if err := a.saveGroup(r, &group); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditGroupCreated, AuditOptions{Target: "group", TargetID: group.ID, Detail: groupDetail(&group)})
	return group, nil
}

func (a *App) updateGroup(r *http.Request) (any, error) {
	group, err := a.findGroup(r)
	if err != nil {
		return nil, err
	}
	if err := readGroup(r, group); err != nil {
		return nil, err
	}
	if err := a.saveGroup(r, group); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditGroupUpdated, AuditOptions{Target: "group", TargetID: group.ID, Detail: groupDetail(group)})
	return group, nil
}

// deleteGroup refuses while an access rule shares with the group: taking
// it away would quietly change who sees those records.
func (a *App) deleteGroup(r *http.Request) (any, error) {
	group, err := a.findGroup(r)
	if err != nil {
		return nil, err
	}
	schemas, err := store.Schemas(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	var users []string
	for _, schema := range schemas {
		for _, rule := range schema.AccessRules {
			if slices.Contains(rule.Groups, group.ID) {
				users = append(users, schema.LabelPlural+" › "+rule.Label)
			}
		}
	}
	all, err := forms.List(r.Context(), a.DB)
	if err != nil {
		return nil, err
	}
	for _, f := range all {
		for _, rule := range f.AccessRules {
			if slices.Contains(rule.Groups, group.ID) {
				users = append(users, "Form "+f.Name+" › "+rule.Label)
			}
		}
	}
	if len(users) > 0 {
		return nil, api.Fail(http.StatusConflict, "Access rules share records or entries with this group, so take it out of them first: "+strings.Join(users, ", "))
	}
	if err := store.DeleteGroup(r.Context(), a.DB, group.ID); err != nil {
		return nil, err
	}
	a.Audit(r, store.AuditGroupDeleted, AuditOptions{Target: "group", TargetID: group.ID, Detail: map[string]any{"name": group.Name}})
	return nil, nil
}
