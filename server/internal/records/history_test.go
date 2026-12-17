package records

import (
	"context"
	"net/http"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

func TestHistoryReadsAsTheCallerWouldSeeTheRecord(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	admin := &Service{DB: f.d, Cipher: testCipher, Caller: &auth.Context{UserID: meID, IsAdmin: true}}
	created, err := admin.Create(ctx, f.schemas["account"], meta.Data{"name": "Hooli", "tier": "gold", "pin": "42"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range []meta.Data{{"tier": "silver"}, {"pin": "43"}, {"name": "Hooli XYZ"}} {
		if _, err := admin.Update(ctx, f.schemas["account"], created.ID, change, nil); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := admin.Update(ctx, f.schemas["account"], created.ID, meta.Data{}, &[]string{otherID}[0]); err != nil {
		t.Fatal(err)
	}

	full, err := admin.History(ctx, f.schemas["account"], created.ID, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if full.Total != 5 || len(full.Entries) != 5 {
		t.Fatalf("admin history = %+v", full)
	}
	owner, pin, first := full.Entries[0], full.Entries[2], full.Entries[4]
	if owner.ChangeType != "ownerChanged" || *owner.OldLabel != "Me" || *owner.NewLabel != "Other" || *owner.ActorName != "Me" {
		t.Errorf("owner change = %+v", owner)
	}
	if pin.OldValue != "42" || pin.NewValue != "43" || *pin.FieldLabel != "PIN" {
		t.Errorf("encrypted change = %+v", pin)
	}
	snapshot := first.NewValue.(map[string]any)
	if first.ChangeType != "created" || snapshot["Name"] != "Hooli" || snapshot["PIN"] != "42" || first.ActorKind != "user" {
		t.Errorf("created = %+v", first)
	}

	// Ownership moved to Other, who cannot see tiers.
	other := f.as(otherID, nil)
	limited, err := other.History(ctx, f.schemas["account"], created.ID, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if limited.Total != 4 || len(limited.Entries) != 2 || limited.PageSize != 2 {
		t.Errorf("limited = %+v", limited)
	}
	last, _ := other.History(ctx, f.schemas["account"], created.ID, 2, 2)
	if _, shown := last.Entries[1].NewValue.(map[string]any)["Tier"]; shown {
		t.Error("a hidden field showed in a snapshot")
	}
	if _, err := f.as(meID, nil).History(ctx, f.schemas["account"], created.ID, 1, 0); status(err) != http.StatusForbidden {
		t.Errorf("a record the caller cannot see: %v", err)
	}
}

func TestHistoryNamesTheRecordsALookupPointsAt(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	admin := &Service{DB: f.d, Cipher: testCipher, Caller: &auth.Context{UserID: meID, IsAdmin: true}}
	accounts := f.schemas["account"]
	first, err := admin.Create(ctx, accounts, meta.Data{"name": "Hooli"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	second, err := admin.Create(ctx, accounts, meta.Data{"name": "Pied Piper"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	child, err := admin.Create(ctx, accounts, meta.Data{"name": "Hooli East", "parent": first.ID}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Update(ctx, accounts, child.ID, meta.Data{"parent": second.ID}, nil); err != nil {
		t.Fatal(err)
	}

	history, err := admin.History(ctx, accounts, child.ID, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	changed, created := history.Entries[0], history.Entries[1]
	if changed.OldLabel == nil || *changed.OldLabel != "Hooli" || changed.NewLabel == nil || *changed.NewLabel != "Pied Piper" {
		t.Errorf("lookup change = %+v", changed)
	}
	if snapshot := created.NewValue.(map[string]any); snapshot["Parent"] != "Hooli" {
		t.Errorf("created snapshot = %+v", snapshot)
	}

	// Someone who can't see the parent accounts sees their ids, as in a
	// lookup column.
	if _, err := admin.Update(ctx, accounts, child.ID, meta.Data{}, &[]string{otherID}[0]); err != nil {
		t.Fatal(err)
	}
	limited, err := f.as(otherID, nil).History(ctx, accounts, child.ID, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	changed = limited.Entries[1]
	if changed.NewLabel != nil || changed.NewValue != second.ID {
		t.Errorf("a hidden record was named: %+v", changed)
	}
}
