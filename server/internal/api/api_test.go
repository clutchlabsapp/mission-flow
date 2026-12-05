package api

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testRouter(release bool) *Router {
	router := NewRouter(&Server{Release: release, Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	router.Handle("GET /health", func(*http.Request) (any, error) { return map[string]string{"status": "ok"}, nil })
	router.Handle("GET /secret", func(*http.Request) (any, error) { return nil, Fail(401, "Not signed in") })
	router.Handle("GET /broken", func(*http.Request) (any, error) { return nil, errors.New("disk on fire") })
	router.Handle("GET /panics", func(*http.Request) (any, error) { panic("oh no") })
	router.Handle("POST /echo", func(r *http.Request) (any, error) {
		var body map[string]any
		return body, Decode(r, &body)
	})
	router.Handle("POST /invalid", func(*http.Request) (any, error) {
		name := "name"
		return nil, ValidationFailure{Errors: []FieldError{{Field: &name, Message: "Name is required"}, {Message: "Too many"}}}
	})
	return router
}

func call(handler http.Handler, method, path, body string, headers ...string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	for i := 0; i+1 < len(headers); i += 2 {
		request.Header.Set(headers[i], headers[i+1])
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func expect(t *testing.T, got *httptest.ResponseRecorder, status int, body string) {
	t.Helper()
	if got.Code != status || got.Body.String() != body {
		t.Errorf("got %d %s\nwant %d %s", got.Code, got.Body.String(), status, body)
	}
	if body != "" && got.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Errorf("content type %q", got.Header().Get("Content-Type"))
	}
}

func TestResponsesMatchTheSwiftServers(t *testing.T) {
	router := testRouter(true)
	expect(t, call(router, "GET", "/health", ""), 200, `{"status":"ok"}`)
	expect(t, call(router, "GET", "/secret", ""), 401, `{"error":true,"reason":"Not signed in","errors":[]}`)
	expect(t, call(router, "GET", "/nope", ""), 404, `{"error":true,"reason":"Not Found","errors":[]}`)
	expect(t, call(router, "DELETE", "/health", ""), 404, `{"error":true,"reason":"Not Found","errors":[]}`)
	expect(t, call(router, "POST", "/invalid", ""), 422,
		`{"error":true,"reason":"Name is required; Too many","errors":[{"field":"name","message":"Name is required"},{"message":"Too many"}]}`)
	expect(t, call(router, "POST", "/echo", `{"a":"<b>"}`), 200, `{"a":"<b>"}`)
	expect(t, call(router, "POST", "/echo", `{bad`), 400, `{"error":true,"reason":"The given data was not valid JSON.","errors":[]}`)
}

func TestUnexpectedErrorsAreHiddenInRelease(t *testing.T) {
	expect(t, call(testRouter(true), "GET", "/broken", ""), 500, `{"error":true,"reason":"Something went wrong.","errors":[]}`)
	expect(t, call(testRouter(false), "GET", "/broken", ""), 500, `{"error":true,"reason":"disk on fire","errors":[]}`)
	expect(t, call(testRouter(true), "GET", "/panics", ""), 500, `{"error":true,"reason":"Something went wrong.","errors":[]}`)
}

func TestBodiesOverTenMegabytesAreRefused(t *testing.T) {
	big := `{"a":"` + strings.Repeat("a", MaxBodySize) + `"}`
	expect(t, call(testRouter(true), "POST", "/echo", big), 413, `{"error":true,"reason":"Payload Too Large","errors":[]}`)
	// A body that does not say its length is cut off as it is read.
	request := httptest.NewRequest("POST", "/echo", io.NopCloser(strings.NewReader(big)))
	request.ContentLength = -1
	recorder := httptest.NewRecorder()
	testRouter(true).ServeHTTP(recorder, request)
	expect(t, recorder, 413, `{"error":true,"reason":"Payload Too Large","errors":[]}`)
}

func TestRequiredKeysMustBePresent(t *testing.T) {
	router := testRouter(true)
	router.Handle("POST /login", func(r *http.Request) (any, error) {
		var input struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		return input, DecodeRequired(r, &input, "email", "password")
	})
	expect(t, call(router, "POST", "/login", `{"email":"a@b.c","password":null}`), 400,
		`{"error":true,"reason":"Value required for key 'password'.","errors":[]}`)
	expect(t, call(router, "POST", "/login", `{"email":1,"password":"x"}`), 400,
		`{"error":true,"reason":"Wrong type for 'email': expected string.","errors":[]}`)
	expect(t, call(router, "POST", "/login", `{"email":"a@b.c","password":"x"}`), 200, `{"email":"a@b.c","password":"x"}`)
}
