// The browser demo (demo/), served as any static host would serve it. The
// whole app, server and database included, then runs in the tab that opens it.
import { existsSync } from 'node:fs'
import { readFile } from 'node:fs/promises'
import { createServer } from 'node:http'
import type { AddressInfo } from 'node:net'
import { extname, join, normalize } from 'node:path'
import { ROOT, type Running } from './server.ts'

/** What `make demo` builds. */
const DIST = process.env.MF_DEMO_ROOT ?? join(ROOT, 'demo/dist')

// server.wasm.gz goes out as it is, with no Content-Encoding: the demo
// unzips it itself.
const TYPES: Record<string, string> = {
  '.html': 'text/html; charset=utf-8', '.js': 'text/javascript', '.mjs': 'text/javascript', '.css': 'text/css',
  '.json': 'application/json', '.svg': 'image/svg+xml', '.png': 'image/png', '.wasm': 'application/wasm', '.gz': 'application/gzip',
}

export async function startDemoSite(): Promise<Running> {
  if (!existsSync(join(DIST, 'runtime/server.wasm.gz'))) throw new Error(`Missing ${DIST}. Run \`make demo\` from the top of the repository first.`)
  const site = createServer(async (req, res) => {
    const path = normalize(decodeURIComponent(new URL(req.url!, 'http://demo').pathname))
    const name = path === '/' ? '/index.html' : path
    try {
      const body = await readFile(join(DIST, name))
      res.writeHead(200, { 'Content-Type': TYPES[extname(name)] ?? 'application/octet-stream', 'Content-Length': body.length }).end(body)
    } catch {
      res.writeHead(404, { 'Content-Type': 'text/plain' }).end('Not found')
    }
  })
  await new Promise<void>((done) => site.listen(0, '127.0.0.1', done))
  return {
    baseURL: `http://127.0.0.1:${(site.address() as AddressInfo).port}`,
    dbFile: '',
    snapshot: () => Promise.reject(new Error('The demo keeps its database in the browser tab, so there is no file to copy')),
    // Every page load starts the demo afresh, so there is nothing to restart.
    restart: async () => {},
    stop: () => {
      site.closeAllConnections()
      return new Promise((done) => site.close(() => done()))
    },
  }
}
