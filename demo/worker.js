// The demo's server, in a Web Worker: SQLite, then the Go server compiled to
// WebAssembly. It lives as long as the tab does, and so does its database.
//
// Messages in:  {id, method, url, headers, body}   a request to answer
// Messages out: {type: 'progress', loaded, total}  while server.wasm.gz downloads
//               {type: 'step', text}               what it is doing now
//               {type: 'ready'}                    signed in and answering
//               {type: 'failed', message}
//               {id, status, headers, body}        an answer

import sqlite3InitModule from './sqlite/index.mjs';
import { installSQLiteBridge } from './sqlite-bridge.js';
import { loadSampleData } from './sample-data.js';
import './wasm_exec.js';

// download fetches the server, reporting progress, and unzips it. It is
// stored gzipped (about 8 MB rather than 35) so any static host serves it
// small, whether or not it compresses files itself.
async function download(url) {
  const response = await fetch(url);
  if (!response.ok) throw new Error(`could not download ${url}: ${response.status}`);
  const total = Number(response.headers.get('Content-Length')) || 0;
  let loaded = 0;
  const counted = response.body.pipeThrough(new TransformStream({
    transform(chunk, controller) {
      loaded += chunk.length;
      postMessage({ type: 'progress', loaded, total });
      controller.enqueue(chunk);
    },
  }));
  return new Response(counted.pipeThrough(new DecompressionStream('gzip'))).arrayBuffer();
}

async function start() {
  installSQLiteBridge(await sqlite3InitModule());
  const started = new Promise((resolve, reject) => {
    globalThis.missionFlowReady = resolve;
    globalThis.missionFlowFailed = (message) => reject(new Error(message));
  });
  const go = new Go();
  const { instance } = await WebAssembly.instantiate(await download('./server.wasm.gz'), go.importObject);
  go.run(instance);
  const demo = await started;
  // Sign in as the demo's administrator, so the visitor starts in the app.
  const login = await globalThis.missionFlowServe('POST', `${location.origin}/api/auth/login`,
    [['Content-Type', 'application/json']],
    new TextEncoder().encode(JSON.stringify({ email: demo.email, password: demo.password })));
  if (login.status !== 200) throw new Error(`the demo could not sign in (${login.status})`);
  postMessage({ type: 'step', text: 'Adding sample records…' });
  const rows = await (await fetch('./sample-data.json')).json();
  await loadSampleData(globalThis.missionFlowServe, location.origin, rows);
}

const starting = start();
starting.then(
  () => postMessage({ type: 'ready' }),
  (error) => postMessage({ type: 'failed', message: String(error?.message ?? error) }),
);

onmessage = async ({ data }) => {
  const { id, method, url, headers, body } = data;
  try {
    await starting;
    const answer = await globalThis.missionFlowServe(method, url, headers, body ? new Uint8Array(body) : null);
    const bytes = answer.body.buffer;
    postMessage({ id, status: answer.status, headers: answer.headers, body: bytes }, [bytes]);
  } catch (error) {
    const bytes = new TextEncoder().encode(JSON.stringify({ error: true, reason: String(error?.message ?? error) })).buffer;
    postMessage({ id, status: 500, headers: [['Content-Type', 'application/json']], body: bytes }, [bytes]);
  }
};
