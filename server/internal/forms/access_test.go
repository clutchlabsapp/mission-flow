package forms

import (
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

func TestAccessRulesShareEntriesWithGroups(t *testing.T) {
	definition, entries := orders(t)
	form := Form{Definition: definition, AccessRules: []meta.AccessRule{
		{APIName: "bakers", Label: "Bakers", Groups: []string{"BAKERS"}, Access: meta.AccessRead, Active: true},
		{APIName: "rushDesk", Label: "Rush desk", Groups: []string{"DESK"}, Access: meta.AccessEdit, Active: true,
			Filters: []meta.ViewFilter{{Field: "rush", Op: meta.OpEq, Value: true}}},
		{APIName: "old", Label: "Old", Groups: []string{"OLD"}, Access: meta.AccessEdit},
	}}
	admin := &auth.Context{IsAdmin: true}
	baker := &auth.Context{Groups: []string{"BAKERS"}}
	desk := &auth.Context{Groups: []string{"DESK"}}
	both := &auth.Context{Groups: []string{"BAKERS", "DESK"}}
	stranger := &auth.Context{Groups: []string{"OLD"}}

	open := func(c *auth.Context) bool { return form.EntriesOpenTo(c) }
	if !open(admin) || !open(baker) || !open(desk) || open(stranger) || open(nil) {
		t.Fatal("entries should be open to admins and the groups of turned-on rules only")
	}
	if !form.SeesAll(baker) || form.SeesAll(desk) {
		t.Fatal("only a rule without filters shows every entry")
	}
	want := map[*auth.Context]string{admin: "edit edit edit", baker: "read read read", desk: "- edit -", both: "read edit read", stranger: "- - -"}
	for caller, expected := range want {
		got := ""
		for i, e := range entries {
			level := string(form.EntryAccess(caller, e))
			if level == "" {
				level = "-"
			}
			if i > 0 {
				got += " "
			}
			got += level
		}
		if got != expected {
			t.Errorf("%v: got %q, want %q", caller.Groups, got, expected)
		}
	}
}

func TestAccessRulesAreChecked(t *testing.T) {
	definition, _ := orders(t)
	rule := func(change func(*meta.AccessRule)) []meta.AccessRule {
		r := meta.AccessRule{APIName: "r", Label: "R", Groups: []string{"G"}, Access: meta.AccessRead, Active: true}
		change(&r)
		return []meta.AccessRule{r}
	}
	ok := []func(*meta.AccessRule){
		func(r *meta.AccessRule) {},
		func(r *meta.AccessRule) {
			r.Filters = []meta.ViewFilter{{Field: "status", Op: meta.OpEq, Value: "New"}}
		},
		func(r *meta.AccessRule) { r.Filters = []meta.ViewFilter{{Field: "submittedAt", Op: meta.OpThisYear}} },
	}
	for i, change := range ok {
		if err := definition.CheckAccessRules(rule(change)); err != nil {
			t.Errorf("rule %d: %v", i, err)
		}
	}
	bad := []func(*meta.AccessRule){
		func(r *meta.AccessRule) { r.APIName = "1x" },
		func(r *meta.AccessRule) { r.Label = " " },
		func(r *meta.AccessRule) { r.Groups = nil },
		func(r *meta.AccessRule) { r.Access = "own" },
		func(r *meta.AccessRule) { r.Filters = []meta.ViewFilter{{Field: "nope", Op: meta.OpEq, Value: 1}} },
		func(r *meta.AccessRule) { r.Filters = []meta.ViewFilter{{Field: "lines", Op: meta.OpNotNull}} },
	}
	for i, change := range bad {
		if err := definition.CheckAccessRules(rule(change)); err == nil {
			t.Errorf("bad rule %d passed", i)
		}
	}
	twice := append(rule(func(*meta.AccessRule) {}), rule(func(*meta.AccessRule) {})...)
	if err := definition.CheckAccessRules(twice); err == nil {
		t.Error("a repeated rule name passed")
	}
}
