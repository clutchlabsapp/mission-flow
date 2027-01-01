// Assembles the browser demo in demo/dist, a folder any static host can
// serve: the built web app, with index.html pointed at demo/boot.js, and the
// server compiled to WebAssembly. Run it with make demo, which builds the
// web app and the docs first.
//
//   dist/index.html, 404.html, assets/...   the web app
//   dist/sw.js                              the service worker (at / for its scope)
//   dist/demo/boot.js, worker.js, ...       the demo's own scripts
//   dist/demo/server.wasm                   the server
//   dist/demo/sqlite/                       SQLite's WebAssembly build

import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const here = path.dirname(fileURLToPath(import.meta.url));
const root = path.dirname(here);
const dist = path.join(here, 'dist');
const web = path.join(root, 'web', 'dist');

if (!fs.existsSync(path.join(web, 'index.html'))) {
  throw new Error('web/dist has no index.html: build the web app first (make build-web)');
}
fs.rmSync(dist, { recursive: true, force: true });
fs.cpSync(web, dist, { recursive: true });
// The demo answers /api in the browser, so the server's precompressed copies
// of the web app are not needed; a static host compresses on its own.
for (const file of fs.readdirSync(dist, { recursive: true })) {
  if (/\.(br|gz)$/.test(file)) fs.rmSync(path.join(dist, file));
}

// index.html loads boot.js instead of the app; boot.js loads the app once
// the server is running.
const indexPath = path.join(dist, 'index.html');
let index = fs.readFileSync(indexPath, 'utf8');
const app = index.match(/<script type="module" crossorigin src="([^"]+)"><\/script>/);
if (!app) throw new Error("web/dist/index.html has no module script to start the app with");
index = index.replace(app[0], `<script type="module" src="/demo/boot.js" data-app="${app[1]}"></script>`);
fs.writeFileSync(indexPath, index);
// A static host answers an unknown address with 404.html: the app, so a
// first visit to a deep link still opens it.
fs.writeFileSync(path.join(dist, '404.html'), index);

const out = path.join(dist, 'demo');
fs.mkdirSync(out, { recursive: true });
for (const file of ['boot.js', 'worker.js', 'sqlite-bridge.js', 'sample-data.js', 'sample-data.json']) {
  fs.copyFileSync(path.join(here, file), path.join(out, file));
}
fs.copyFileSync(path.join(here, 'sw.js'), path.join(dist, 'sw.js'));
fs.cpSync(path.join(here, 'node_modules', '@sqlite.org', 'sqlite-wasm', 'dist'), path.join(out, 'sqlite'), { recursive: true });

const server = path.join(root, 'server');
const goroot = execFileSync('go', ['env', 'GOROOT'], { cwd: server, encoding: 'utf8' }).trim();
fs.copyFileSync(path.join(goroot, 'lib', 'wasm', 'wasm_exec.js'), path.join(out, 'wasm_exec.js'));
execFileSync('go', ['build', '-trimpath', '-ldflags=-s -w', '-o', path.join(out, 'server.wasm'), './cmd/demo'], {
  cwd: server,
  stdio: 'inherit',
  env: { ...process.env, GOOS: 'js', GOARCH: 'wasm' },
});
const size = fs.statSync(path.join(out, 'server.wasm')).size;
console.log(`demo/dist is ready (server.wasm is ${(size / 1e6).toFixed(1)} MB before compression)`);
