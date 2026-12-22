package app

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/config"
)

// Every address under /api/admin refuses people who aren't administrators,
// and people who aren't signed in, before looking at what they sent. The
// list is read from the source, so a new address is checked too.
func TestEverySetupAddressRefusesEveryoneElse(t *testing.T) {
	a := testApp(t, config.Config{})
	seedAda(t, a, "x")
	files, _ := filepath.Glob("*_routes.go")
	route := regexp.MustCompile(`router\.Handle(?:Writer)?\("([A-Z]+) (/api/admin/[^"]*)"`)
	part := regexp.MustCompile(`\{[^}]*\}`)
	checked := 0
	for _, file := range files {
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, found := range route.FindAllStringSubmatch(string(source), -1) {
			checked++
			for who, want := range map[*auth.Context]int{standardUser: http.StatusForbidden, nil: http.StatusUnauthorized} {
				r := httptest.NewRequest(found[1], part.ReplaceAllString(found[2], adaID), strings.NewReader("{}"))
				if who != nil {
					r = auth.With(r, who)
				}
				w := httptest.NewRecorder()
				a.router().ServeHTTP(w, r)
				if w.Code != want {
					t.Errorf("%s %s = %d, not %d: %s", found[1], found[2], w.Code, want, w.Body)
				}
			}
		}
	}
	if checked < 60 {
		t.Errorf("only %d addresses were found", checked)
	}
}
