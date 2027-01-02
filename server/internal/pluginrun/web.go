package pluginrun

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/connections"
	"github.com/clutchlabsapp/mission-flow/server/internal/must"
	"github.com/clutchlabsapp/mission-flow/server/internal/netguard"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

// Limits on a plugin's web requests.
const (
	// MaxResponse is the most a web request may bring back, unless as a
	// file, which may be as large as an administrator allows.
	MaxResponse  = 1 << 20
	maxRedirects = 3
)

// fetchOptions are what a plugin may set on a request.
type fetchOptions struct {
	Method  string            `json:"method"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
	// Connection sends the request with that connection's keys, which the
	// server adds; it may go only to the connection's hosts.
	Connection string `json:"connection"`
	// File is the handle of a file to send as the body, and Download keeps
	// the response's body as a file.
	File     string `json:"file"`
	Download bool   `json:"download"`
	// open are the run's files; nil where the code can't use any.
	open *held
}

// fetched is a response as the plugin sees it.
type fetched struct {
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
	File    *fileView         `json:"file,omitempty"`
}

// webHosts are the hosts a plugin's http permissions name.
func webHosts(m plugins.Manifest) []string {
	var hosts []string
	for _, p := range m.Permissions {
		if host, ok := strings.CutPrefix(p, "http:"); ok {
			hosts = append(hosts, strings.ToLower(host))
		}
	}
	return hosts
}

// client makes plugins' web requests, only ever to public addresses.
var client = &http.Client{Transport: netguard.Transport()}

// allowedURL is an https address on one of the hosts.
func allowedURL(raw string, hosts []string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return nil, errors.New("plugins may only fetch https addresses")
	}
	if !plugins.MatchHost(hosts, u.Hostname()) {
		return nil, fmt.Errorf("this plugin may not reach %s", u.Hostname())
	}
	return u, nil
}

// httpClient is the client plugins' requests go through.
// HTTPClient makes web requests that reach only public addresses.
func (r *Runner) HTTPClient() *http.Client { return r.httpClient() }

func (r *Runner) httpClient() *http.Client {
	if r.HTTP != nil {
		return r.HTTP
	}
	return client
}

// request is a plugin's request to an allowed address.
func request(ctx context.Context, hosts []string, raw string, options fetchOptions) (*http.Request, error) {
	u, err := allowedURL(raw, hosts)
	if err != nil {
		return nil, err
	}
	method := strings.ToUpper(options.Method)
	if method == "" {
		method = http.MethodGet
	}
	if !slices.Contains([]string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD"}, method) {
		return nil, fmt.Errorf("the method %s is not allowed", method)
	}
	var body io.Reader
	if options.Body != "" {
		body = strings.NewReader(options.Body)
	}
	if options.File != "" {
		f, err := options.open.find(options.File)
		if err != nil {
			return nil, err
		}
		if f.tooBig {
			return nil, errors.New("that file is too big to send")
		}
		body = bytes.NewReader(f.data)
	}
	if options.Download && options.open == nil {
		return nil, errors.New("files can't be used here")
	}
	req := must.Get(http.NewRequestWithContext(ctx, method, u.String(), body)) // both were just checked
	for name, value := range options.Headers {
		req.Header.Set(name, value)
	}
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", "MissionFlow plugin")
	}
	return req, nil
}

// fetch makes one request for a plugin, only to its hosts.
func (r *Runner) fetch(ctx context.Context, hosts []string, raw string, options fetchOptions) (any, error) {
	req, err := request(ctx, hosts, raw, options)
	if err != nil {
		return nil, err
	}
	guarded := *r.httpClient()
	guarded.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if len(via) >= maxRedirects {
			return errors.New("too many redirects")
		}
		_, err := allowedURL(next.URL.String(), hosts)
		return err
	}
	resp, err := guarded.Do(req)
	if err != nil {
		return nil, err
	}
	return read(ctx, resp, options)
}

// fetchConnected makes a request with a connection's keys, which the
// server adds. It goes only to the connection's hosts and follows no
// redirect, so the keys can't be led anywhere else.
func (r *Runner) fetchConnected(ctx context.Context, def plugins.Connection, c *connections.Connection, raw string,
	options fetchOptions) (any, error) {
	req, err := request(ctx, def.Hosts, raw, options)
	if err != nil {
		return nil, err
	}
	tokens := r.connectionTokens()
	if err := tokens.Authorize(ctx, def, c, req); err != nil {
		return nil, err
	}
	direct := *r.httpClient()
	direct.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := direct.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusUnauthorized {
		tokens.Forget(def, c)
		// A token that ran out early is traded for a new one, and the
		// request sent once more.
		if def.Auth.Kind == plugins.AuthOAuth2 || def.Auth.Kind == plugins.AuthJWT {
			resp.Body.Close()
			if req, err = request(ctx, def.Hosts, raw, options); err != nil {
				return nil, err
			}
			if err := tokens.Authorize(ctx, def, c, req); err != nil {
				return nil, err
			}
			if resp, err = direct.Do(req); err != nil {
				return nil, err
			}
			if resp.StatusCode == http.StatusUnauthorized {
				tokens.Forget(def, c)
			}
		}
	}
	if def.Auth.Kind == plugins.AuthSigV4 && (resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusBadRequest) {
		if err := clockOff(resp, def.Label); err != nil {
			return nil, err
		}
	}
	return read(ctx, resp, options)
}

// clockOff is an error when a SigV4 service refused a request because this
// server's clock is wrong, which no key can fix. The body it read is put
// back for the plugin.
func clockOff(resp *http.Response, label string) error {
	peeked, _ := io.ReadAll(io.LimitReader(resp.Body, 16<<10))
	resp.Body = struct {
		io.Reader
		io.Closer
	}{io.MultiReader(bytes.NewReader(peeked), resp.Body), resp.Body}
	text := string(peeked)
	if strings.Contains(text, "RequestTimeTooSkewed") || strings.Contains(text, "Signature expired") {
		return fmt.Errorf("%s refused the request because this server's clock is wrong. "+
			"Set the server's clock to the right time, such as by turning on network time", label)
	}
	return nil
}

// connectionTokens adds connections' keys, keeping OAuth tokens.
func (r *Runner) connectionTokens() *connections.Tokens {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.tokens == nil {
		r.tokens = &connections.Tokens{Client: r.httpClient()}
	}
	return r.tokens
}

// read is a response as the plugin sees it.
func read(ctx context.Context, resp *http.Response, options fetchOptions) (any, error) {
	defer resp.Body.Close()
	out := fetched{Status: resp.StatusCode, Headers: flat(resp.Header)}
	// What a failure says is a message, not the file asked for.
	if options.Download && resp.StatusCode/100 == 2 {
		file, err := options.open.download(ctx, resp)
		out.File = &file
		return out, err
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, MaxResponse+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxResponse {
		return nil, fmt.Errorf("the response is larger than %d MB", MaxResponse>>20)
	}
	out.Body = string(data)
	return out, nil
}
