package objects

import (
	"context"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

func TestMoreRollupsAreRefused(t *testing.T) {
	last := func(def meta.RollupDef) meta.FieldDef {
		def.Object, def.Via = "gift", "account"
		return rollupField("x", def)
	}
	child := gift()
	child.Fields = append(child.Fields, meta.FieldDef{APIName: "tags", Label: "Tags", Type: meta.TypeText, Encrypted: true})
	for want, field := range map[string]meta.FieldDef{
		"say what it counts": {APIName: "x", Label: "X", Type: meta.TypeRollup},
		"default value": func() meta.FieldDef {
			f := last(meta.RollupDef{Function: meta.AggCount})
			f.DefaultValue = 1.0
			return f
		}(),
		"needs a function":       last(meta.RollupDef{Function: "median"}),
		"orders by unknown":      last(meta.RollupDef{Function: meta.AggLast, Field: ptr("note"), OrderBy: ptr("nope")}),
		"cannot take 'Tags'":     last(meta.RollupDef{Function: meta.AggLast, Field: ptr("tags"), OrderBy: ptr("given"), ResultType: meta.TypeText}),
		"gives number, not text": last(meta.RollupDef{Function: meta.AggCount, ResultType: meta.TypeText}),
	} {
		s := account()
		s.LabelPlural = "Accounts"
		err := checkRollup(field, s, graphOf(s, []meta.ObjectSchema{child}))
		if err == nil || !strings.Contains(api.ReasonOf(err), want) {
			t.Errorf("err = %v, want %q", err, want)
		}
	}
}

func TestRulesNamesAndListsAreChecked(t *testing.T) {
	unlabelled := sharedAccount()
	unlabelled.AccessRules[0].Label = " "
	named := withRollups(rollupField("x", meta.RollupDef{Object: "gift", Via: "account", Function: meta.AggCount}))
	named.NameField = "x"
	for want, schema := range map[string]meta.ObjectSchema{
		"needs a label": unlabelled,
		"use its owner": sharedAccount(meta.ViewFilter{Field: "createdBy", Op: meta.OpNotNull}),
		"be a roll-up":  named,
	} {
		if err := Validate(schema, nil, []meta.ObjectSchema{gift()}); err == nil || !strings.Contains(api.ReasonOf(err), want) {
			t.Errorf("err = %v, want %q", err, want)
		}
	}
	list := meta.RelatedList{ChildObject: "gift", ViaField: "account", Label: "Gifts", RowLimit: 5}
	err := ValidateLayout(meta.LayoutDef{RelatedLists: []meta.RelatedList{list, list}}, account(), map[string]meta.ObjectSchema{"gift": gift()})
	if err == nil || !strings.Contains(api.ReasonOf(err), "on the page twice") {
		t.Errorf("err = %v", err)
	}
}

// An object isn't removed while a roll-up elsewhere counts its records, or
// encrypted with a key that isn't the one in use.
func TestObjectsInUseAreKept(t *testing.T) {
	ctx := context.Background()
	d := migrated(t)
	key := &cipher.Cipher{Current: cipher.Derive("a key that is long enough to be used")}
	admin := Admin{DB: d, Cipher: key, Log: quiet}
	if _, err := d.Write.Exec(`INSERT INTO object_definitions (id, api_name, schema, is_active) VALUES ($1, 'gift', $2, $3), ($4, 'account', $5, $3)`,
		db.NewID(), `{"apiName":"gift","label":"Gift","labelPlural":"Gifts","nameField":"title","fields":[{"apiName":"title","label":"Title","type":"text"}]}`, true,
		db.NewID(), `{"apiName":"account","label":"Account","labelPlural":"Accounts","nameField":"name","fields":[{"apiName":"name","label":"Name","type":"text"},
			{"apiName":"total","label":"Total","type":"rollup","rollup":{"object":"gift","via":"account","function":"count"}}]}`); err != nil {
		t.Fatal(err)
	}
	if err := admin.Deactivate(ctx, "gift"); api.StatusOf(err) != 409 {
		t.Errorf("deactivate: %v", err)
	}
	if _, err := d.Write.Exec(`UPDATE object_definitions SET is_active = $1 WHERE api_name = 'gift'`, false); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Erase(ctx, "gift"); api.StatusOf(err) != 409 {
		t.Errorf("erase: %v", err)
	}

	secret := meta.ObjectSchema{Label: "S", Fields: []meta.FieldDef{{APIName: "pin", Label: "PIN", Encrypted: true}}}
	if err := RequireKey(ctx, d, key, secret); err != nil {
		t.Fatal(err)
	}
	if err := RequireKey(ctx, d, &cipher.Cipher{Current: cipher.Derive("quite another key, long enough too")}, secret); api.StatusOf(err) != 409 {
		t.Errorf("another key: %v", err)
	}
}
