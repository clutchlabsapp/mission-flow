package formula

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

type caseFile struct {
	Variables map[string]any `json:"variables"`
	Now       time.Time      `json:"now"`
	Cases     []struct {
		Formula string          `json:"formula"`
		Fields  map[string]any  `json:"fields"`
		Result  json.RawMessage `json:"result"`
		Error   string          `json:"error"`
	} `json:"cases"`
}

// TestSharedCases runs testdata/cases.json, which any other implementation of
// the language must pass too.
func TestSharedCases(t *testing.T) {
	raw, err := os.ReadFile("testdata/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var file caseFile
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	for _, c := range file.Cases {
		got, err := Evaluate(c.Formula, Context{Fields: c.Fields, Variables: file.Variables, Now: file.Now})
		if c.Error != "" {
			if err == nil || !strings.HasPrefix(err.Error(), c.Error) {
				t.Errorf("%s: want error %q, got %v %v", c.Formula, c.Error, got, err)
			}
			continue
		}
		var want any
		json.Unmarshal(c.Result, &want)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: want %#v, got %#v %v", c.Formula, want, got, err)
		}
	}
}
