package plugins

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/plugins/jsvm"
)

func TestBundleJoinsTheEntryAndItsImports(t *testing.T) {
	files := map[string][]byte{
		"logic/index.ts": []byte(`import { records } from "mission-flow"
import { limit } from "./limits.js"
import settings from "./settings.json"
interface Grant { amount: number }
export function beforeSave(record: { data: Grant }) {
  if (record.data.amount > limit) return { errors: [{ field: "amount", message: settings.message }] }
  return { changes: { checked: true }, found: records.get("grants__grant", "1") }
}`),
		"logic/limits.ts":     []byte(`export const limit: number = 100`),
		"logic/settings.json": []byte(`{"message": "Too much"}`),
	}
	bundle, err := Bundle(files, "logic/index.ts")
	if err != nil {
		t.Fatal(err)
	}
	result, err := jsvm.Run(context.Background(), jsvm.Call{Bundle: bundle, Function: "beforeSave",
		Args: []any{map[string]any{"data": map[string]any{"amount": 500}}}})
	if err != nil {
		t.Fatal(err)
	}
	if string(result.Value) != `{"errors":[{"field":"amount","message":"Too much"}]}` {
		t.Fatalf("got %s", result.Value)
	}
	hosts := map[string]jsvm.Host{"records.get": func(context.Context, json.RawMessage) (any, error) { return "a grant", nil }}
	result, err = jsvm.Run(context.Background(), jsvm.Call{Bundle: bundle, Function: "beforeSave", Hosts: hosts,
		Args: []any{map[string]any{"data": map[string]any{"amount": 5}}}})
	if err != nil {
		t.Fatal(err)
	}
	if string(result.Value) != `{"changes":{"checked":true},"found":"a grant"}` {
		t.Fatalf("got %s", result.Value)
	}
}

func TestBundleRefusesOtherImports(t *testing.T) {
	cases := map[string]string{
		`import fs from "fs"`:                   "imports 'fs', which plugins may not use",
		`import x from "left-pad"`:              "imports 'left-pad', which plugins may not use",
		`import x from "../../secret.js"`:       "is outside the plugin",
		`import x from "./missing.js"`:          "is not in the plugin",
		`export const broken = (`:               "could not be built",
		`import x from "https://example.com/x"`: "which plugins may not use",
	}
	for code, want := range cases {
		_, err := Bundle(map[string][]byte{"logic/index.js": []byte(code)}, "logic/index.js")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", code, err, want)
		}
	}
	if _, err := Bundle(map[string][]byte{}, "logic/index.js"); err == nil {
		t.Error("a missing entry should fail")
	}
}

func TestKitValidationErrorCarriesFieldErrors(t *testing.T) {
	bundle, err := Bundle(map[string][]byte{"logic/index.js": []byte(`import { ValidationError } from "mission-flow"
export function check() {
  try { throw new ValidationError([{ field: "amount", message: "No" }]) } catch (e) { return [e.name, e.errors] }
}`)}, "logic/index.js")
	if err != nil {
		t.Fatal(err)
	}
	result, err := jsvm.Run(context.Background(), jsvm.Call{Bundle: bundle, Function: "check"})
	if err != nil {
		t.Fatal(err)
	}
	if string(result.Value) != `["ValidationError",[{"field":"amount","message":"No"}]]` {
		t.Fatalf("got %s", result.Value)
	}
}
