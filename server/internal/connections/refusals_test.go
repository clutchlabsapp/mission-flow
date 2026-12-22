package connections

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

func TestConnectionsMissionFlowCannotUseAreRefused(t *testing.T) {
	def := plugins.Connection{ID: "pay", Hosts: []string{"example.com"}, Fields: []plugins.ConnectionField{{Key: "key", Label: "Key", Secret: true}}, Auth: plugins.ConnectionAuth{Kind: "cookie"}}
	if _, err := Candidate(def, "shop", nil, map[string]string{"key": strings.Repeat("x", 4001)}); err == nil || !strings.Contains(err.Error(), "too long") {
		t.Errorf("a long key: %v", err)
	}
	c, err := Candidate(def, "shop", nil, map[string]string{"key": "k"})
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest("GET", "https://example.com", nil)
	if err := (&Tokens{}).Authorize(context.Background(), def, c, req); err == nil || !strings.Contains(err.Error(), "unknown auth") {
		t.Errorf("an unknown kind: %v", err)
	}
}
