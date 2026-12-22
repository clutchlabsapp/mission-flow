// A partner's website, on an address of its own, that shows whatever code
// it is given for each page.
import { createServer } from 'node:http'
import type { AddressInfo } from 'node:net'

export interface PartnerSite {
  url: string
  /** Puts `code` on the page at `path`. */
  paste(path: string, code: string): void
  stop(): Promise<void>
}

/** The partner's own button colour, which only a form in their look takes. */
export const PARTNER_BUTTON = 'rgb(120, 20, 60)'

const pageWith = (code: string) => `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Harbor Hall</title><style>body { font-family: Georgia, serif; margin: 16px } button { background: ${PARTNER_BUTTON}; color: white }</style></head>
<body><main><p>Harbor Hall is home to the arts center’s open studios.</p>${code}</main></body></html>`

export async function startPartnerSite(): Promise<PartnerSite> {
  const pages = new Map<string, string>()
  const site = createServer((req, res) => {
    const html = pages.get(req.url!.split('?')[0])
    res.writeHead(html ? 200 : 404, { 'Content-Type': 'text/html; charset=utf-8' }).end(html ?? '')
  })
  await new Promise<void>((done) => site.listen(0, '127.0.0.1', done))
  return {
    // By name, not number, so it is another site to the browser as well.
    url: `http://localhost:${(site.address() as AddressInfo).port}`,
    paste: (path, code) => void pages.set(path, pageWith(code)),
    stop: () => {
      site.closeAllConnections()
      return new Promise((done) => site.close(() => done()))
    },
  }
}
