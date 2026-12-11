package pluginrun

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/netguard"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
)

// Limits on a plugin's web requests.
const (
	// MaxResponse is the most a web request may bring back.
	MaxResponse  = 1 << 20
	maxRedirects = 3
)

// fetchOptions are what a plugin may set on a request.
type fetchOptions struct {
	Method  string            `json:"method"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
}

// fetched is a response as the plugin sees it.
type fetched struct {
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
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
	if !slices.Contains(hosts, strings.ToLower(u.Hostname())) {
		return nil, fmt.Errorf("this plugin may not reach %s", u.Hostname())
	}
	return u, nil
}

// fetch makes one request for a plugin, only to its hosts.
func (r *Runner) fetch(ctx context.Context, hosts []string, raw string, options fetchOptions) (any, error) {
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
	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, err
	}
	for name, value := range options.Headers {
		req.Header.Set(name, value)
	}
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", "Mission Flow plugin")
	}
	guarded := *client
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
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, MaxResponse+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxResponse {
		return nil, fmt.Errorf("the response is larger than %d MB", MaxResponse>>20)
	}
	out := fetched{Status: resp.StatusCode, Headers: map[string]string{}, Body: string(data)}
	for name := range resp.Header {
		out.Headers[strings.ToLower(name)] = resp.Header.Get(name)
	}
	return out, nil
}
