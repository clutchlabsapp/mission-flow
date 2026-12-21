package api

import "testing"

func TestCORSAllowsAnyOriginWithoutCredentials(t *testing.T) {
	handler := CORS(testRouter(true))
	preflight := call(handler, "OPTIONS", "/anything", "", "Origin", "https://x.example", "Access-Control-Request-Method", "POST")
	if preflight.Code != 200 || preflight.Body.Len() != 0 {
		t.Errorf("preflight %d %q", preflight.Code, preflight.Body.String())
	}
	for header, want := range map[string]string{
		"Access-Control-Allow-Origin":  "*",
		"Access-Control-Allow-Headers": "accept, authorization, content-type, origin, x-language, x-requested-with",
		"Access-Control-Allow-Methods": "GET, POST, PATCH, PUT, DELETE, OPTIONS",
		"Access-Control-Max-Age":       "600",
	} {
		if got := preflight.Header().Get(header); got != want {
			t.Errorf("%s: %q", header, got)
		}
	}
	if preflight.Header().Get("Access-Control-Allow-Credentials") != "" {
		t.Error("credentials must not be allowed")
	}
	denied := call(handler, "GET", "/secret", "", "Origin", "https://x.example")
	if denied.Code != 401 || denied.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Error("errors carry CORS headers too")
	}
	if call(handler, "GET", "/health", "").Header().Get("Access-Control-Allow-Origin") != "" {
		t.Error("no Origin, no CORS headers")
	}
}
