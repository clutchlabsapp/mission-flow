package cipher

import (
	"context"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/dbtest"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/migrate"
)

func TestTheWrongKeyIsCaught(t *testing.T) {
	ctx := context.Background()
	d := dbtest.Empty(t)
	if _, err := migrate.Run(ctx, d, migrate.All()); err != nil {
		t.Fatal(err)
	}
	plain := []meta.ObjectSchema{{Label: "Person", Fields: []meta.FieldDef{{Label: "Name"}}}}
	encrypted := []meta.ObjectSchema{{Label: "Person", Fields: []meta.FieldDef{{Label: "SSN", Encrypted: true}}}}

	if err := (&Cipher{}).Verify(ctx, d, plain); err != nil {
		t.Error("no encrypted fields, no key needed:", err)
	}
	if err := (&Cipher{}).Verify(ctx, d, encrypted); err == nil || !strings.Contains(err.Error(), "These fields are encrypted: Person › SSN") {
		t.Error(err)
	}
	right := withKeys(secret, "")
	if err := right.Verify(ctx, d, encrypted); err != nil {
		t.Fatal("the first key writes the check:", err)
	}
	if err := right.Verify(ctx, d, encrypted); err != nil {
		t.Error("the same key passes:", err)
	}
	wrong := withKeys("some other key that is long enough too", "")
	if err := wrong.Verify(ctx, d, encrypted); err == nil || !strings.Contains(err.Error(), "is not the key") {
		t.Error(err)
	}
	rotated := withKeys("some other key that is long enough too", secret)
	if err := rotated.Verify(ctx, d, encrypted); err != nil {
		t.Error("the previous key still opens the check during a rotation:", err)
	}
}

func TestTheCheckNeedsAKey(t *testing.T) {
	if err := (&Cipher{}).WriteCheck(context.Background(), nil); err != ErrNoKey {
		t.Errorf("wrote a check with no key: %v", err)
	}
	short := func(name string) string {
		if name == "ENCRYPTION_KEY_PREVIOUS" {
			return "short"
		}
		return secret
	}
	if _, err := FromEnvironment(short); err == nil {
		t.Error("a short previous key was accepted")
	}
}
