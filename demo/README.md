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

Then serve `demo/dist` from any static host. It's built for the root of the
host unless you set `DEMO_BASE`: `DEMO_BASE=/demo/ make demo` builds it for
`/demo/`, as on the website. To try it locally: `python3 -m http.server 8090
-d demo/dist`, then open <http://localhost:8090>.

## On the website

`.github/workflows/website-demo.yml` builds it for `/demo/` and copies it to
the `website` branch whenever a release is published, or when you start the
workflow by hand. GitHub Pages then serves it at
<https://getmissionflow.org/demo/>.

## Size

The server is about 35 MB of WebAssembly, stored gzipped as
`runtime/server.wasm.gz` (about 8 MB), which the worker unzips as it
downloads. To keep it small, the js build leaves out git, esbuild and the
QuickJS plugin runner (the `*_js.go` files in `server/internal/plugins`), and
the web app isn't embedded in the server.

## Sample data

`sample-data.json` is 123 made-up records, added through the API on every
start. `make-sample-data.py` writes it: change that and run it again.

## How it works

- `boot.js` (in `runtime/` once built) shows a loading screen, starts the server, then loads the
  unchanged web app.
- `worker.js` is a Web Worker running SQLite (`sqlite-bridge.js`) and the
  server (`server/cmd/demo`). It signs the visitor in as the demo admin.
- `sw.js` is a service worker that passes every `/api` and `/health` request,
  images and downloads included, to that worker.
- `server/internal/db/jssqlite` is the Go database driver that talks to
  SQLite in the browser.

## Not in the demo

Email is logged, never sent. Plugins, payments and scheduled jobs don't run.
The help pages have no pictures, to keep the download smaller. Under
`/demo/`, a link that opens an `/api` address in a new tab, such as a form
entry's PDF, reaches the website instead of the demo.
