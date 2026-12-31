package seed

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// A birthday in the future is refused, today's is not, and an install from
// before the rule gets it once.
func TestABirthdayInTheFutureIsRefused(t *testing.T) {
	f := newRelationshipFixture(t)
	ctx := context.Background()
	schema, _ := store.Schema(ctx, f.d, "person")
	schema.ValidationRules = slices.DeleteFunc(schema.ValidationRules, func(r meta.ValidationRule) bool { return r.APIName == "birthdayNotFuture" })
	if _, err := (objects.Admin{DB: f.d, Log: f.s.Log}).Update(ctx, *schema); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := f.s.Upgrade(ctx); err != nil {
			t.Fatal(err)
		}
	}
	schema, _ = store.Schema(ctx, f.d, "person")
	rules := 0
	for _, r := range schema.ValidationRules {
		if r.APIName == "birthdayNotFuture" {
			rules++
		}
	}
	if rules != 1 {
		t.Fatalf("birthday rules = %d, want 1", rules)
	}
	person := func(birthday time.Time) error {
		_, err := f.service.Create(ctx, *schema, meta.Data{"firstName": "Cy", "lastName": "Diaz", "email": "cy@example.org", "birthday": birthday.Format(meta.DateLayout)}, nil)
		return err
	}
	var refused api.ValidationFailure
	if err := person(time.Now().AddDate(0, 0, 2)); !asValidation(err, &refused) || !strings.Contains(err.Error(), "Birthday cannot be in the future") {
		t.Errorf("a future birthday: %v", err)
	}
	if err := person(time.Now().AddDate(0, 0, -1)); err != nil {
		t.Errorf("yesterday: %v", err)
	}
}
