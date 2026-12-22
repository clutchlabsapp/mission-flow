package plugins

import (
	"strings"
	"testing"
)

func TestTheCatalogLeavesOutWhatItCantUse(t *testing.T) {
	good := "  - {id: grants, name: Grants, repo: github.com/acme/grants, version: v1.0.0, commit: " + strings.Repeat("a", 40) + ", requires: v2026.12.21, extra: 1}\n"
	bad := []string{
		good, // the same id again
		strings.Replace(good, "id: grants", "id: G!", 1),
		strings.NewReplacer("id: grants", "id: other", "github.com", "file:///etc").Replace(good),
		strings.NewReplacer("id: grants", "id: other", "v1.0.0", "latest").Replace(good),
		strings.NewReplacer("id: grants", "id: other", strings.Repeat("a", 40), "abc1234").Replace(good),
		strings.NewReplacer("id: grants", "id: other", "v2026.12.21", "soon").Replace(good),
		"  - just text\n",
	}
	list, err := ParseCatalog([]byte("format: 1\nplugins:\n" + good + strings.Join(bad, "")))
	if err != nil || len(list) != 1 || list[0].Repo != "https://github.com/acme/grants" {
		t.Errorf("list = %+v, %v", list, err)
	}
	if list, err := ParseCatalog([]byte("format: 1\nplugins: []\n")); err != nil || len(list) != 0 {
		t.Errorf("an empty list = %v, %v", list, err)
	}
	for _, text := range []string{"format: 2\nplugins: []", "version: v2026.12.20\n", "<html>", "format: [", ""} {
		if _, err := ParseCatalog([]byte(text)); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
}

func TestNewerReadsDatesAndOldNumbers(t *testing.T) {
	for _, c := range []struct {
		tag, than string
		want      bool
	}{{"v2026.12.22", "v2026.12.21", true}, {"v2027.1.5", "v2026.12.21", true}, {"v2026.12.21", "v1.0.0", true},
		{"v1.0.0", "1.0.0", false}, {"v2026.12.21-rc1", "v2026.12.21", false}} {
		if Newer(c.tag, c.than) != c.want {
			t.Errorf("Newer(%s, %s) = %v", c.tag, c.than, !c.want)
		}
	}
}
