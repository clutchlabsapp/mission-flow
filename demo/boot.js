// Starts the demo before the web app: shows a loading screen, starts the
// server's Web Worker, puts the service worker in place to carry /api
// requests to it, and then loads the app. The app itself is unchanged; the
// demo build points index.html here and names the app's script in data-app.

const appScript = document.querySelector('script[data-app]').dataset.app;
// The demo's scripts are in runtime/ under the address the app is served at
// ("/" on its own host, "/demo/" on the website).
const here = new URL('.', import.meta.url);
const base = new URL('..', here).pathname;

const screen = document.createElement('div');
screen.id = 'demo-loading';
screen.innerHTML = `
  <style>
    #demo-loading { position: fixed; inset: 0; display: grid; place-items: center; z-index: 10000;
      background: var(--bs-body-bg, #fff); color: var(--bs-body-color, #212529);
      font: 16px system-ui, sans-serif; }
    [data-theme=dark] #demo-loading { background: #1a1d21; color: #e6e6e6; }
    #demo-loading .box { width: min(360px, 80vw); text-align: center; }
    #demo-loading .bar { height: 6px; border-radius: 3px; background: #8884; margin-top: 16px; overflow: hidden; }
    #demo-loading .fill { height: 100%; width: 0; background: #2f6fde; transition: width .2s; }
    #demo-loading .error { color: #c0392b; margin-top: 16px; }
  </style>
  <div class="box">
    <div><strong>MissionFlow demo</strong></div>
    <div class="step">Downloading the app…</div>
    <div class="bar"><div class="fill"></div></div>
  </div>`;
document.body.append(screen);
const step = screen.querySelector('.step');
const fill = screen.querySelector('.fill');

function failed(message) {
  step.textContent = 'The demo could not start.';
  const error = document.createElement('div');
  error.className = 'error';
  error.textContent = message;
  screen.querySelector('.box').append(error);
}

async function start() {
  if (!('serviceWorker' in navigator)) throw new Error('This browser cannot run the demo (no service workers).');

  const worker = new Worker(new URL('worker.js', here), { type: 'module' });
  const waiting = new Map();
  let next = 0;
  const ready = new Promise((resolve, reject) => {
    worker.onmessage = ({ data }) => {
      if (data.type === 'progress') {
        if (data.total) fill.style.width = `${Math.round((data.loaded / data.total) * 90)}%`;
        if (data.total && data.loaded >= data.total) step.textContent = 'Setting up your demo database…';
      } else if (data.type === 'step') {
        step.textContent = data.text;
      } else if (data.type === 'ready') {
        resolve();
      } else if (data.type === 'failed') {
        reject(new Error(data.message));
      } else {
        waiting.get(data.id)?.(data);
        waiting.delete(data.id);
      }
    };
  });

  // The service worker hands each /api request here; the server answers it.
  navigator.serviceWorker.addEventListener('message', ({ data, ports }) => {
    if (data?.type !== 'mission-flow-request') return;
    const id = next++;
    waiting.set(id, (answer) => ports[0].postMessage(answer, [answer.body]));
    const { method, url, headers, body } = data;
    worker.postMessage({ id, method, url, headers, body }, body ? [body] : []);
  });
  navigator.serviceWorker.startMessages();

  await navigator.serviceWorker.register(`${base}sw.js`, { scope: base });
  if (!navigator.serviceWorker.controller) {
    await new Promise((resolve) => navigator.serviceWorker.addEventListener('controllerchange', resolve, { once: true }));
  }
  await ready;
  fill.style.width = '100%';
  await import(appScript);
  screen.remove();
  showBanner();
}

// showBanner puts one line above the app, in Bootstrap's warning style, so
// no visitor is surprised when a reload throws their changes away.
function showBanner() {
  const banner = document.createElement('div');
  banner.className = 'alert alert-warning rounded-0 border-0 border-bottom m-0 py-1 px-3 text-center small';
  banner.setAttribute('role', 'status');
  banner.innerHTML = '<strong>This is a demo.</strong> It runs in your browser with made-up data, '
    + 'and nothing is saved: reloading or closing this tab starts over.';
  document.body.prepend(banner);
}

start().catch((error) => failed(String(error?.message ?? error)));
