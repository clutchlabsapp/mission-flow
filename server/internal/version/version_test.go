package version

import (
	"encoding/json"
	"os"
	"testing"
)

func TestTheVersionIsADate(t *testing.T) {
	if _, ok := Parse(Number); !ok {
		t.Fatalf("%q is not year.month.day", Number)
	}
	for text, want := range map[string]bool{
		"0.1.0": true, "v1.20.3": true, "0.1.0-beta.1": true, "v2026.12.21-rc6": true, "2026.01.05": false, "1.0": false, "01.0.0": false, "a.b.c": false, "": false,
	} {
		if _, ok := Parse(text); ok != want {
			t.Errorf("Parse(%q) = %v", text, ok)
		}
	}
}

func TestAtLeast(t *testing.T) {
	for minimum, want := range map[string]bool{
		"0.0.1": true, Number: true, "v" + Number: true, "v" + Number + "-rc1": true,
		"0.1.0": true, "2026.2.28": true, "2026.9.30": true, "v2099.1.1": false, "nonsense": false,
	} {
		if AtLeast(minimum) != want {
			t.Errorf("AtLeast(%q) = %v", minimum, !want)
		}
	}
}

// The web app's package carries the same number, so the two are released
// together.
func TestTheWebAppHasTheSameVersion(t *testing.T) {
	raw, err := os.ReadFile("../../../web/package.json")
	if err != nil {
		t.Skip("no web app beside the server:", err)
	}
	var pkg struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(raw, &pkg); err != nil {
		t.Fatal(err)
	}
	if pkg.Version != Number {
		t.Errorf("web/package.json is version %q; the server is %q", pkg.Version, Number)
	}
}
