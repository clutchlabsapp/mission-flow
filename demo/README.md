# Browser demo

MissionFlow running entirely in a browser tab, for people to try it without
installing anything. The Go server is compiled to WebAssembly and its
database is SQLite kept in memory, so every visit starts fresh and nothing is
saved. Reloading the page starts over.

Build it from the top of the repository (needs Go, Node.js and Make):

```bash
(cd web && npm ci)  # once
make demo
```

Then serve `demo/dist` from any static host, at the root of its domain. To
try it locally: `python3 -m http.server 8090 -d demo/dist`, then open
<http://localhost:8090>.

## How it works

- `boot.js` shows a loading screen, starts the server, then loads the
  unchanged web app.
- `worker.js` is a Web Worker running SQLite (`sqlite-bridge.js`) and the
  server (`server/cmd/demo`). It signs the visitor in as the demo admin.
- `sw.js` is a service worker that passes every `/api` and `/health` request,
  images and downloads included, to that worker.
- `server/internal/db/jssqlite` is the Go database driver that talks to
  SQLite in the browser.

## Not in the demo

Email is logged, never sent. Plugins, payments and scheduled jobs don't run.
The help pages have no pictures, to keep the download smaller.
