package records

import (
	"context"
	"net/http"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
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
	owned := func(id *string) Stored { return Stored{OwnerID: id} }

	if Visible(caller(basic), schema(meta.SharingPrivate), owned(&other)) || !Visible(caller(basic), schema(meta.SharingPrivate), owned(&me)) {
		t.Error("private records show to their owner only")
	}
	if !Visible(caller(meta.ObjectPermission{Read: true, ViewAll: true}), schema(meta.SharingPrivate), owned(&other)) {
		t.Error("viewAll sees everything")
	}
	if !Visible(caller(basic), schema(meta.SharingPublicRead), owned(nil)) {
		t.Error("public records show to everyone")
	}
	if CanEdit(caller(basic), schema(meta.SharingPublicRead), owned(&other)) || !CanEdit(caller(basic), schema(meta.SharingPublicReadWrite), owned(&other)) {
		t.Error("others' records are editable on read/write objects only")
	}
	if CanEdit(caller(meta.ObjectPermission{Read: true}), schema(meta.SharingPublicReadWrite), owned(&me)) {
		t.Error("editing needs the edit permission")
	}
	if CanDelete(caller(basic), schema(meta.SharingPublicReadWrite), &other) || !CanDelete(caller(basic), schema(meta.SharingPrivate), &me) {
		t.Error("only owners delete without modifyAll")
	}
	if !CanDelete(&auth.Context{UserID: me, IsAdmin: true}, schema(meta.SharingPrivate), nil) {
		t.Error("administrators delete anything")
	}
}

func TestAccessRulesShareRecordsWithGroups(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	initech := f.insert(t, "account", otherID, meta.Data{"name": "Initech", "tier": "gold"}, 5)
	const golds = "5D7E9A10-2B3C-4D5E-8F90-A1B2C3D4E5F6"
	accounts := f.schemas["account"]
	accounts.AccessRules = []meta.AccessRule{{APIName: "gold", Label: "Gold accounts", Groups: []string{golds},
		Access: meta.AccessRead, Active: true, Filters: []meta.ViewFilter{{Field: "tier", Op: meta.OpEq, Value: "gold"}}}}
	names := func(s *Service) []string {
		t.Helper()
		page, err := s.List(ctx, accounts, ListQuery{SortField: "name"})
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, r := range page.Records {
			out = append(out, meta.DisplayString(r.Data["name"]))
		}
		return out
	}
	outsider := f.as(meID, nil)
	if got := names(outsider); len(got) != 1 || got[0] != "Acme" {
		t.Errorf("outside the group = %v", got)
	}
	member := f.as(meID, nil)
	member.Caller.Groups = []string{golds}
	if got := names(member); len(got) != 2 || got[0] != "Acme" || got[1] != "Initech" {
		t.Errorf("in the group = %v", got)
	}
	shared, err := member.Get(ctx, accounts, initech)
	if err != nil || shared.CanEdit || shared.CanDelete {
		t.Errorf("read-only share = %+v, %v", shared, err)
	}
	if _, err := member.Get(ctx, accounts, f.theirs); api.StatusOf(err) != http.StatusForbidden {
		t.Errorf("silver account: %v", err)
	}
	if _, err := member.Update(ctx, accounts, initech, meta.Data{"name": "Initech 2"}, nil); api.StatusOf(err) != http.StatusForbidden {
		t.Errorf("edit on a read rule: %v", err)
	}
	accounts.AccessRules[0].Access = meta.AccessEdit
	if r, err := member.Update(ctx, accounts, initech, meta.Data{"name": "Initech 2"}, nil); err != nil || !r.CanEdit || r.CanDelete {
		t.Errorf("edit rule = %+v, %v", r, err)
	}
	// A rule with no filters shares every record; an inactive one none.
	accounts.AccessRules[0].Filters = nil
	if got := names(member); len(got) != 3 {
		t.Errorf("whole object = %v", got)
	}
	accounts.AccessRules[0].Active = false
	if got := names(member); len(got) != 1 {
		t.Errorf("inactive rule = %v", got)
	}
}

func TestShareAsKeepsTheSystemToWhatSomeoneMaySee(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	initech := f.insert(t, "account", otherID, meta.Data{"name": "Initech", "tier": "gold"}, 5)
	const golds = "5D7E9A10-2B3C-4D5E-8F90-A1B2C3D4E5F6"
	accounts := f.schemas["account"]
	accounts.AccessRules = []meta.AccessRule{{APIName: "gold", Label: "Gold accounts", Groups: []string{golds},
		Access: meta.AccessRead, Active: true, Filters: []meta.ViewFilter{{Field: "tier", Op: meta.OpEq, Value: "gold"}}}}
	person := f.as(meID, nil).Caller
	person.Groups = []string{golds}
	system := &Service{DB: f.d, Cipher: testCipher, Caller: &auth.Context{IsAdmin: true}, ShareAs: person}
	page, err := system.List(ctx, accounts, ListQuery{SortField: "name"})
	if err != nil || page.Total != 2 || page.Records[1].ID != initech {
		t.Fatalf("shared = %+v, %v", page, err)
	}
	// The system reads every field, even one the person's profile hides.
	if page.Records[0].Data["tier"] != "gold" {
		t.Errorf("data = %v", page.Records[0].Data)
	}
	if _, err := system.Get(ctx, accounts, f.theirs); api.StatusOf(err) != http.StatusForbidden {
		t.Errorf("unshared record: %v", err)
	}
	if _, err := system.Get(ctx, accounts, initech); err != nil {
		t.Errorf("shared record: %v", err)
	}
	// Without Read on the object, nothing private shows; public objects do.
	system.ShareAs = &auth.Context{UserID: meID, Groups: []string{golds}}
	if page, _ := system.List(ctx, accounts, ListQuery{}); page.Total != 0 {
		t.Errorf("without read = %d", page.Total)
	}
	if page, _ := system.List(ctx, f.schemas["contact"], ListQuery{}); page.Total != 2 {
		t.Errorf("public contacts = %d", page.Total)
	}
}
