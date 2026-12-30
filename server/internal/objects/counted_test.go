package objects

import (
	"context"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// A roll-up on another object keeps the one it counts from being removed.
func TestAnObjectStillCountedIsNotRemoved(t *testing.T) {
	ctx := context.Background()
	d := migrated(t)
	admin := Admin{DB: d, Cipher: &cipher.Cipher{}, Log: quiet}
	plain := account()
	plain.APIName, plain.Label, plain.LabelPlural = "club", "Club", "Clubs"
	if err := admin.Create(ctx, plain); err != nil {
		t.Fatal(err)
	}
	visit := meta.ObjectSchema{APIName: "visit", Label: "Visit", LabelPlural: "Visits", SharingModel: meta.SharingPrivate, NameField: "name", Fields: []meta.FieldDef{
		{APIName: "name", Label: "Name", Type: meta.TypeText},
		{APIName: "club", Label: "Club", Type: meta.TypeReference, ReferenceTo: ptr("club")}}}
	if err := admin.Create(ctx, visit); err != nil {
		t.Fatal(err)
	}
	plain.Fields = append(plain.Fields, rollupField("visits", meta.RollupDef{Object: "visit", Via: "club", Function: meta.AggCount}))
	if _, err := admin.Update(ctx, plain); err != nil {
		t.Fatal(err)
	}
	if err := admin.Deactivate(ctx, "visit"); api.StatusOf(err) != 409 || !strings.Contains(err.Error(), "still count these records") {
		t.Errorf("turning it off: %v", err)
	}
	if _, err := admin.Erase(ctx, "visit"); api.StatusOf(err) != 409 || !strings.Contains(err.Error(), "still count these records") {
		t.Errorf("erasing it: %v", err)
	}
}

func TestAFieldIsNotEncryptedWithAnotherKey(t *testing.T) {
	ctx := context.Background()
	d := migrated(t)
	secret := func(name string) meta.ObjectSchema {
		return meta.ObjectSchema{APIName: name, Label: name, LabelPlural: name + "s", SharingModel: meta.SharingPrivate, NameField: "name", Fields: []meta.FieldDef{
			{APIName: "name", Label: "Name", Type: meta.TypeText}, {APIName: "pin", Label: "PIN", Type: meta.TypeText, Encrypted: true}}}
	}
	first := &cipher.Cipher{Current: cipher.Derive("the first key, long enough to use here")}
	if err := (Admin{DB: d, Cipher: first, Log: quiet}).Create(ctx, secret("one")); err != nil {
		t.Fatal(err)
	}
	other := &cipher.Cipher{Current: cipher.Derive("another key, also long enough to use")}
	if err := (Admin{DB: d, Cipher: other, Log: quiet}).Create(ctx, secret("two")); api.StatusOf(err) != 409 {
		t.Errorf("another key: %v", err)
	}
}
