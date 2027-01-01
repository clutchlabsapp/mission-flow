//go:build js

// The browser demo: the whole server, compiled to WebAssembly, answering the
// web app's /api requests inside one browser tab. Its database is in memory
// (see internal/db/jssqlite), so each visit starts fresh and nothing is kept.
//
// The page loads SQLite first (demo/sqlite-bridge.js), then this program. It
// sets globalThis.missionFlowServe(method, url, headers, body), which answers
// a Promise of {status, headers, body}, and then calls
// globalThis.missionFlowReady() once the database is set up.
//
// Build it with make demo, from the top of the repository.
package main

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"syscall/js"
	_ "time/tzdata"

	"github.com/clutchlabsapp/mission-flow/server/internal/seed"
	"github.com/clutchlabsapp/mission-flow/server/internal/serve"
)

// The demo's administrator, who the page signs in as. The password is public
// on purpose: there is nothing behind it but this tab's own copy.
const (
	DemoEmail    = "demo@missionflow.local"
	DemoPassword = "try-missionflow-in-your-browser"
)

// settings stand in for the environment a server reads.
var settings = map[string]string{
	"DATABASE_URL":   "sqlite://demo.sqlite",
	"EMAIL_DELIVERY": "log",
}

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	ctx := context.Background()
	getenv := func(name string) string { return settings[name] }
	prepared, err := serve.PrepareFrom(ctx, log, getenv)
	if err != nil {
		fail(log, err)
		return
	}
	admin := seed.Admin{Email: DemoEmail, Password: DemoPassword}
	_, site, err := serve.Boot(ctx, prepared, &admin, log)
	if err != nil {
		fail(log, err)
		return
	}
	jar := &cookieJar{values: map[string]string{}}
	js.Global().Set("missionFlowServe", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return answer(site, jar, args)
	}))
	if ready := js.Global().Get("missionFlowReady"); ready.Type() == js.TypeFunction {
		ready.Invoke(map[string]any{"email": DemoEmail, "password": DemoPassword})
	}
	select {} // keep answering
}

func fail(log *slog.Logger, err error) {
	log.Error("the demo could not start", "error", err)
	if failed := js.Global().Get("missionFlowFailed"); failed.Type() == js.TypeFunction {
		failed.Invoke(err.Error())
	}
}

// cookieJar is the browser's cookies for the demo. A service worker can
// neither read the Cookie header nor pass on Set-Cookie, so the server's
// cookies are kept here and sent with every request.
type cookieJar struct {
	mu     sync.Mutex
	values map[string]string
}

func (j *cookieJar) addTo(r *http.Request) {
	j.mu.Lock()
	defer j.mu.Unlock()
	for name, value := range j.values {
		r.AddCookie(&http.Cookie{Name: name, Value: value})
	}
}

func (j *cookieJar) keep(header http.Header) {
	j.mu.Lock()
	defer j.mu.Unlock()
	for _, c := range (&http.Response{Header: header}).Cookies() {
		if c.MaxAge < 0 || c.Value == "" {
			delete(j.values, c.Name)
		} else {
			j.values[c.Name] = c.Value
		}
	}
}

// answer serves one request: args are the method, the full URL, the headers
// as [[name, value], ...] and the body as a Uint8Array or null.
func answer(site http.Handler, jar *cookieJar, args []js.Value) any {
	method, url, headers := args[0].String(), args[1].String(), args[2]
	var body []byte
	if len(args) > 3 && !args[3].IsNull() && !args[3].IsUndefined() {
		body = make([]byte, args[3].Get("length").Int())
		js.CopyBytesToGo(body, args[3])
	}
	promise := js.Global().Get("Promise")
	return promise.New(js.FuncOf(func(_ js.Value, settle []js.Value) any {
		resolve := settle[0]
		go func() {
			r := httptest.NewRequest(method, url, io.NopCloser(bytes.NewReader(body)))
			r.RemoteAddr = "127.0.0.1:1"
			for i := 0; i < headers.Length(); i++ {
				pair := headers.Index(i)
				r.Header.Add(pair.Index(0).String(), pair.Index(1).String())
			}
			r.Header.Del("Cookie")
			jar.addTo(r)
			w := httptest.NewRecorder()
			site.ServeHTTP(w, r)
			jar.keep(w.Header())
			w.Header().Del("Set-Cookie")

			out := []any{}
			for name, values := range w.Header() {
				for _, value := range values {
					out = append(out, []any{name, value})
				}
			}
			bytes := w.Body.Bytes()
			array := js.Global().Get("Uint8Array").New(len(bytes))
			js.CopyBytesToJS(array, bytes)
			resolve.Invoke(map[string]any{"status": w.Code, "headers": out, "body": array})
		}()
		return nil
	}))
}
