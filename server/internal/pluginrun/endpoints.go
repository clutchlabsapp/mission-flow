package pluginrun

import (
	"context"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins/jsvm"
)

// A plugin's endpoint is a web address other systems call. The server
// checks who is calling before any plugin code runs, then calls
// endpoints.<id>(request, context), which returns { status, headers, body }.
//
// With an API token, the code acts as the token's user, with only what both
// they and the plugin may do, as on a screen. A public endpoint has no
// user: its code acts as the plugin, and only reads. The code never sees
// the token, or any header not in requestHeaders.

// Limits on an endpoint.
const (
	EndpointTime = 10 * time.Second
	// MaxEndpointRequest and MaxEndpointResponse are the largest bodies.
	MaxEndpointRequest  = 256 << 10
	MaxEndpointResponse = 1 << 20
	// Calls running at once, across all plugins. Each holds an interpreter
	// of up to 64 MB. Public ones are counted apart, so strangers cannot
	// crowd out callers with a token.
	maxTokenCalls  = 4
	maxPublicCalls = 4
	// callWait is how long a call waits for its turn.
	callWait = 2 * time.Second
)

// requestHeaders are the headers the code sees, in lowercase. Anything that
// could carry a credential, or a proxy's notes on the caller, stays out.
var requestHeaders = []string{"accept", "accept-language", "content-type", "if-none-match", "origin", "user-agent",
	"mcp-protocol-version", "mcp-session-id"}

// responseHeaders are the ones the code may set. Cookies, redirects and
// the server's own security headers are not among them.
var responseHeaders = []string{"Cache-Control", "Content-Language", "Content-Type", "Etag", "Last-Modified",
	"Mcp-Protocol-Version", "Mcp-Session-Id", "Retry-After"}

// responseTypes are what an endpoint may answer with. None is a page or a
// script a browser would run: this is the address people sign in at.
var responseTypes = []string{"application/json", "text/calendar", "text/csv", "text/plain"}

// EndpointRequest is a call, as the plugin's code sees it.
type EndpointRequest struct {
	Method  string            `json:"method"`
	Query   map[string]string `json:"query"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
}

// EndpointResponse is the answer to send.
type EndpointResponse struct {
	Status  int
	Headers map[string]string
	Body    []byte
}

// NewEndpointRequest is what the code may see of a request.
func NewEndpointRequest(r *http.Request, body string) EndpointRequest {
	req := EndpointRequest{Method: r.Method, Query: map[string]string{}, Headers: map[string]string{}, Body: body}
	if r.Method == http.MethodHead {
		req.Method = http.MethodGet
	}
	for key, values := range r.URL.Query() {
		req.Query[key] = values[0]
	}
	for _, name := range requestHeaders {
		if value := r.Header.Get(name); value != "" {
			req.Headers[name] = value
		}
	}
	return req
}

// OpenEndpoint is an endpoint that is turned on, of a plugin that is, or a
// 404 that does not say which was missing.
func (r *Runner) OpenEndpoint(ctx context.Context, pluginID, endpointID string) (*plugins.Loaded, *plugins.Endpoint, error) {
	active, err := r.Active(ctx)
	if err != nil {
		return nil, nil, err
	}
	for _, l := range active {
		if l.Manifest.ID != pluginID {
			continue
		}
		e := l.Manifest.FindEndpoint(endpointID)
		if e == nil {
			break
		}
		on, err := r.EndpointOn(ctx, pluginID, *e)
		if err != nil {
			return nil, nil, err
		}
		if on {
			return l, e, nil
		}
	}
	return nil, nil, api.Fail(http.StatusNotFound, "Not Found")
}

// EndpointOn is whether an administrator turned the endpoint on as it now
// is. One that has since become public, or begun to write, is off.
func (r *Runner) EndpointOn(ctx context.Context, pluginID string, e plugins.Endpoint) (bool, error) {
	raw, err := r.state(ctx, pluginID, plugins.EndpointKeys+e.ID)
	if raw == nil || err != nil {
		return false, err
	}
	var grant string
	if err := json.Unmarshal(raw, &grant); err != nil {
		return false, err
	}
	return grant == e.Grant(), nil
}

// SetEndpoint turns an endpoint on, as it now is, or off.
func (r *Runner) SetEndpoint(ctx context.Context, pluginID string, e plugins.Endpoint, on bool) error {
	grant := ""
	if on {
		grant = e.Grant()
	}
	raw := must.Get(json.Marshal(grant))
	return r.setState(ctx, pluginID, plugins.EndpointKeys+e.ID, raw, "", 0)
}

// Endpoint answers a call. caller is the token's user, and is ignored on a
// public endpoint.
func (r *Runner) Endpoint(ctx context.Context, l *plugins.Loaded, e *plugins.Endpoint, caller *auth.Context,
	req EndpointRequest) (EndpointResponse, error) {
	if e.IsPublic() {
		caller = nil
	} else if caller == nil {
		return EndpointResponse{}, api.Fail(http.StatusUnauthorized, "This address needs an API token")
	}
	done, err := r.takeTurn(ctx, e.IsPublic())
	if err != nil {
		return EndpointResponse{}, err
	}
	defer done()

	started := time.Now()
	response, err := r.answer(ctx, l, e, caller, req)
	who, status, level := "Public", response.Status, "info"
	if caller != nil {
		who = caller.Name
	}
	if err != nil {
		// Why is in the plugin's log, for administrators; a stranger only
		// learns that it failed.
		status, level = http.StatusBadGateway, "error"
		err = api.Fail(status, fmt.Sprintf("The %s plugin could not answer", l.Manifest.Name))
	}
	r.queueLogs(logBatch{pluginID: l.Manifest.ID, hook: callPrefix + e.ID, logs: []jsvm.Log{{Level: level,
		Message: fmt.Sprintf("%s by %s: %d in %d ms", req.Method, who, status, time.Since(started).Milliseconds())}}})
	return response, err
}

func (r *Runner) answer(ctx context.Context, l *plugins.Loaded, e *plugins.Endpoint, caller *auth.Context,
	req EndpointRequest) (EndpointResponse, error) {
	acting, m := Caller(l), readOnly
	var on *onScreen
	who := map[string]any{"user": nil}
	if caller != nil {
		acting = Intersect(caller, acting, l.Manifest.ID)
		on = &onScreen{viewer: caller, screen: &plugins.Screen{ID: e.ID}}
		who["user"] = map[string]any{"id": caller.UserID, "name": caller.Name, "email": caller.Email, "isAdmin": caller.IsAdmin}
		if e.Write {
			m = readWrite
		}
	}
	name := "endpoints." + e.ID
	value, err := r.run(ctx, l, name, name, []any{req, who}, r.hosts(l, acting, m, on), EndpointTime)
	if err != nil {
		return EndpointResponse{}, err
	}
	response, err := readResponse(value)
	if err != nil {
		r.queueLogs(logBatch{pluginID: l.Manifest.ID, hook: name, logs: []jsvm.Log{{Level: "error", Message: err.Error()}}})
	}
	return response, err
}

// takeTurn waits for one of the calls allowed at once, and returns how to
// give it back.
func (r *Runner) takeTurn(ctx context.Context, public bool) (func(), error) {
	r.callsOnce.Do(func() {
		r.tokenCalls, r.publicCalls = make(chan struct{}, maxTokenCalls), make(chan struct{}, maxPublicCalls)
	})
	turns := r.tokenCalls
	if public {
		turns = r.publicCalls
	}
	return waitTurn(ctx, turns)
}

// waitTurn waits a little for a place in turns, and returns how to give it
// back.
func waitTurn(ctx context.Context, turns chan struct{}) (func(), error) {
	timer := time.NewTimer(callWait)
	defer timer.Stop()
	select {
	case turns <- struct{}{}:
		return func() { <-turns }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-timer.C:
		return nil, api.Fail(http.StatusServiceUnavailable, "Too many calls at once. Try again shortly")
	}
}

// readResponse checks what the code returned. Nothing is 204; a body that
// is not text is sent as JSON.
func readResponse(value json.RawMessage) (EndpointResponse, error) {
	response := EndpointResponse{Status: http.StatusOK, Headers: map[string]string{}}
	if len(value) == 0 || string(value) == "null" {
		response.Status = http.StatusNoContent
		return response, nil
	}
	var raw struct {
		Status  *int              `json:"status"`
		Headers map[string]string `json:"headers"`
		Body    json.RawMessage   `json:"body"`
	}
	decoder := json.NewDecoder(strings.NewReader(string(value)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&raw); err != nil {
		return response, fmt.Errorf("an endpoint must return { status, headers, body }: %v", err)
	}
	if raw.Status != nil {
		response.Status = *raw.Status
	}
	if response.Status < 200 || response.Status > 599 || response.Status/100 == 3 && response.Status != http.StatusNotModified {
		return response, fmt.Errorf("an endpoint can't answer with status %d", response.Status)
	}
	for name, text := range raw.Headers {
		canonical := http.CanonicalHeaderKey(name)
		if !slices.Contains(responseHeaders, canonical) {
			return response, fmt.Errorf("an endpoint can't set the header %s", name)
		}
		response.Headers[canonical] = text
	}
	kind := "application/json; charset=utf-8"
	if len(raw.Body) > 0 && string(raw.Body) != "null" {
		response.Body = raw.Body
		var text string
		if json.Unmarshal(raw.Body, &text) == nil {
			kind, response.Body = "text/plain; charset=utf-8", []byte(text)
		}
	}
	if len(response.Body) > MaxEndpointResponse {
		return response, fmt.Errorf("the answer is larger than %d MB", MaxEndpointResponse>>20)
	}
	if set, ok := response.Headers["Content-Type"]; ok {
		media, _, err := mime.ParseMediaType(set)
		if err != nil || !slices.Contains(responseTypes, media) {
			return response, fmt.Errorf("an endpoint can't answer with the type %s", set)
		}
	} else if len(response.Body) > 0 {
		response.Headers["Content-Type"] = kind
	}
	return response, nil
}
