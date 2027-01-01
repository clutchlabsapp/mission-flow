// Assembles the browser demo in demo/dist, a folder any static host can
// serve: the web app, with index.html pointed at runtime/boot.js, and the
// server compiled to WebAssembly. Run it with make demo.
//
// It is built for the address it will be served at, "/" unless DEMO_BASE
// says otherwise: DEMO_BASE=/demo/ for the website, where it lives at
// getmissionflow.org/demo/.
//
//   dist/index.html, assets/...        the web app
//   dist/sw.js                         the service worker, at the top for its scope
//   dist/runtime/boot.js, worker.js... the demo's own scripts and sample data
//   dist/runtime/server.wasm.gz        the server, gzipped
//   dist/runtime/sqlite/               SQLite's WebAssembly build
//   dist/404.html                      the app again, only when served at "/"

import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import zlib from 'node:zlib';

const here = path.dirname(fileURLToPath(import.meta.url));
const root = path.dirname(here);
const dist = path.join(here, 'dist');
const base = `/${(process.env.DEMO_BASE ?? '/').replace(/^\/+|\/+$/g, '')}/`.replace('//', '/');

// The web app, built for this address. Its own precompressed copies are
// dropped: the demo's host compresses, or doesn't, on its own.
fs.rmSync(dist, { recursive: true, force: true });
execFileSync('npx', ['vite', 'build', '--base', base, '--outDir', dist, '--emptyOutDir'], {
  cwd: path.join(root, 'web'),
  stdio: 'inherit',
});
for (const file of fs.readdirSync(dist, { recursive: true })) {
  if (/\.(br|gz)$/.test(file)) fs.rmSync(path.join(dist, file));
}

// index.html loads boot.js instead of the app; boot.js loads the app once
// the server is running.
const indexPath = path.join(dist, 'index.html');
let index = fs.readFileSync(indexPath, 'utf8');
const app = index.match(/<script type="module" crossorigin src="([^"]+)"><\/script>/);
if (!app) throw new Error('the built index.html has no module script to start the app with');
index = index.replace(app[0], `<script type="module" src="${base}runtime/boot.js" data-app="${app[1]}"></script>`);
fs.writeFileSync(indexPath, index);
// A static host answers an unknown address with 404.html: the app, so a
// first visit to a deep link still opens it. Under another site, that
// site's own 404 page is left alone.
if (base === '/') fs.writeFileSync(path.join(dist, '404.html'), index);

const out = path.join(dist, 'runtime');
fs.mkdirSync(out, { recursive: true });
for (const file of ['boot.js', 'worker.js', 'sqlite-bridge.js', 'sample-data.js', 'sample-data.json']) {
  fs.copyFileSync(path.join(here, file), path.join(out, file));
}
fs.copyFileSync(path.join(here, 'sw.js'), path.join(dist, 'sw.js'));
const sqlite = path.join(here, 'node_modules', '@sqlite.org', 'sqlite-wasm', 'dist');
fs.mkdirSync(path.join(out, 'sqlite'));
for (const file of fs.readdirSync(sqlite)) {
  // Types and the Node.js build aren't needed in a browser.
  if (file.endsWith('.d.mts') || file === 'node.mjs') continue;
  fs.copyFileSync(path.join(sqlite, file), path.join(out, 'sqlite', file));
}

const server = path.join(root, 'server');
const goroot = execFileSync('go', ['env', 'GOROOT'], { cwd: server, encoding: 'utf8' }).trim();
fs.copyFileSync(path.join(goroot, 'lib', 'wasm', 'wasm_exec.js'), path.join(out, 'wasm_exec.js'));
const wasm = path.join(out, 'server.wasm');
execFileSync('go', ['build', '-trimpath', '-ldflags=-s -w', '-o', wasm, './cmd/demo'], {
  cwd: server,
  stdio: 'inherit',
  env: { ...process.env, GOOS: 'js', GOARCH: 'wasm' },
});
const raw = fs.readFileSync(wasm);
const zipped = zlib.gzipSync(raw, { level: 9 });
fs.writeFileSync(`${wasm}.gz`, zipped);
fs.rmSync(wasm);
const mb = (n) => `${(n / 1e6).toFixed(1)} MB`;
console.log(`demo/dist is ready for ${base} (server.wasm.gz is ${mb(zipped.length)}, ${mb(raw.length)} unzipped)`);
