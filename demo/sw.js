// The demo's service worker. It answers nothing itself: each request for the
// server (/api and /health, as webapp.ReservedPrefixes lists them),
// whether from fetch, an <img> or a download link, is passed to the page that
// made it, whose Web Worker runs the server (runtime/worker.js). The browser may
// stop this worker whenever it is idle, which loses nothing: it keeps no state.
//
// It also sends every page address under its scope back to index.html, as
// the real server does, so a reload of a deep link opens the app. The scope
// is where the demo is served: "/" on its own host, "/demo/" on the website.
// /api and /health stay at the top of the site, where the app asks for them.

const serverPaths = ['/api', '/health'];
const forServer = (path) => serverPaths.some((p) => path === p || path.startsWith(`${p}/`));

self.addEventListener('install', () => self.skipWaiting());
self.addEventListener('activate', (event) => event.waitUntil(self.clients.claim()));

self.addEventListener('fetch', (event) => {
  const url = new URL(event.request.url);
  if (url.origin !== location.origin) return;
  if (forServer(url.pathname)) {
    event.respondWith(relay(event));
  } else if (event.request.mode === 'navigate' && !url.pathname.includes('.')) {
    event.respondWith(fetch(new URL('index.html', self.registration.scope)));
  }
});

// The window whose server should answer: the one that asked, else (for a
// link opened in a new tab) any open demo window.
async function windowFor(event) {
  if (event.clientId) {
    const client = await self.clients.get(event.clientId);
    if (client) return client;
  }
  const windows = await self.clients.matchAll({ type: 'window' });
  return windows.find((w) => w.id !== event.resultingClientId) ?? windows[0];
}

async function relay(event) {
  const request = event.request;
  const client = await windowFor(event);
  if (!client) return new Response('The demo is not open in any tab.', { status: 503 });
  const body = ['GET', 'HEAD'].includes(request.method) ? null : await request.arrayBuffer();
  const channel = new MessageChannel();
  const answered = new Promise((resolve) => { channel.port1.onmessage = ({ data }) => resolve(data); });
  client.postMessage({
    type: 'mission-flow-request',
    method: request.method,
    url: request.url,
    headers: [...request.headers],
    body,
  }, [channel.port2, ...(body ? [body] : [])]);
  const answer = await answered;
  const empty = [101, 204, 205, 304].includes(answer.status) || request.method === 'HEAD';
  return new Response(empty ? null : answer.body, { status: answer.status, headers: answer.headers });
}
