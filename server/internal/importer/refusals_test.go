package importer

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

func TestMoreImportsAreRefused(t *testing.T) {
	want := func(err error, text string) {
		t.Helper()
		if err == nil || !strings.Contains(err.Error(), text) {
			t.Errorf("%v, want %q", err, text)
		}
	}
	_, err := ReadFile(nil)
	want(err, "no rows")

	service, schemas := setup(t)
	for range 2 {
		if _, err := service.Create(context.Background(), schemas["company"], meta.Data{"name": "Acme"}, nil); err != nil {
			t.Fatal(err)
		}
	}
	name := "name"
	result, err := (Importer{Service: service, Schema: schemas["company"]}).Run(context.Background(), [][]string{{"Acme"}},
		Mapping{Columns: map[int]string{0: "name"}, MatchField: &name}, false)
	if err != nil || !strings.Contains(fmt.Sprintf("%+v", result), "matches more than one record") {
		t.Errorf("two matches: %+v %v", result, err)
	}
	secret := meta.ObjectSchema{APIName: "person", LabelPlural: "People", Fields: []meta.FieldDef{
		{APIName: "code", Label: "Code", Type: meta.TypeText, Encrypted: true}}}
	im := Importer{Service: service, Schema: secret}
	rows := [][]string{{"code"}, {"x"}}
	match := "code"
	_, err = im.Run(context.Background(), rows, Mapping{Columns: map[int]string{-1: "code"}}, true)
	want(err, "start at 0")
	_, err = im.Run(context.Background(), rows, Mapping{Columns: map[int]string{0: "code"}, MatchField: &match}, true)
	want(err, "is encrypted")
	im.Service = &records.Service{DB: service.DB, Caller: &auth.Context{}}
	_, err = im.Run(context.Background(), rows, Mapping{Columns: map[int]string{0: "code"}}, true)
	want(err, "You cannot create People")
}
