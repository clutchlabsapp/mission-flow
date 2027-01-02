// A pretend OpenID Connect identity provider, on this machine: the
// discovery document, signing keys and token exchange MissionFlow's server
// asks for, reached through WEB_STAND_IN, and a sign-in page with one button
// for the browser. MissionFlow's side is the real one; only the provider is
// made up. It checks the PKCE verifier and client secret as a real one would.
import { createHash, generateKeyPairSync, randomUUID, sign } from 'node:crypto'
import { type IncomingMessage, createServer } from 'node:http'
import type { AddressInfo } from 'node:net'
import type { BrowserContext } from '@playwright/test'

export const ISSUER = 'https://idp.example'
export const CLIENT_ID = 'missionflow'
export const CLIENT_SECRET = 'stand-in-secret'
const HOST = new URL(ISSUER).hostname

/** Who the provider says is signing in. */
export interface Person { sub: string; email: string; name: string; groups?: string[] }

export interface IdPStandIn {
  url: string
  /** The person the next sign-in is for. */
  signsIn(person: Person): void
  /** Shows the provider's sign-in page in this browser when it is sent there. */
  serveSignIn(context: BrowserContext): Promise<void>
  stop(): Promise<void>
}

const b64 = (data: Buffer | string) => Buffer.from(data).toString('base64url')

async function form(req: IncomingMessage) {
  let text = ''
  for await (const chunk of req) text += chunk
  return new URLSearchParams(text)
}

export async function startIdP(): Promise<IdPStandIn> {
  const { privateKey, publicKey } = generateKeyPairSync('rsa', { modulusLength: 2048 })
  const jwk = publicKey.export({ format: 'jwk' })
  let person: Person = { sub: 'nobody', email: 'nobody@example.org', name: 'Nobody' }
  /** What each code was given for, until it is traded. */
  const codes = new Map<string, { nonce: string; challenge: string; person: Person }>()

  const token = (claims: object) => {
    const text = `${b64(JSON.stringify({ alg: 'RS256', kid: 'k1' }))}.${b64(JSON.stringify(claims))}`
    return `${text}.${b64(sign('sha256', Buffer.from(text), privateKey))}`
  }

  const server = createServer(async (req, res) => {
    const send = (status: number, body: object) => res.writeHead(status, { 'Content-Type': 'application/json' }).end(JSON.stringify(body))
    if (req.headers['x-meant-for'] !== HOST) return send(404, { error: `not the provider: ${req.headers['x-meant-for']}` })
    const path = new URL(req.url!, 'http://x').pathname
    if (path === '/.well-known/openid-configuration') {
      return send(200, { issuer: ISSUER, authorization_endpoint: `${ISSUER}/authorize`, token_endpoint: `${ISSUER}/token`, jwks_uri: `${ISSUER}/keys` })
    }
    if (path === '/keys') return send(200, { keys: [{ kty: 'RSA', use: 'sig', kid: 'k1', n: jwk.n, e: jwk.e }] })
    if (req.method === 'POST' && path === '/token') {
      const asked = await form(req)
      const given = codes.get(asked.get('code') ?? '')
      codes.delete(asked.get('code') ?? '')
      const verifier = createHash('sha256').update(asked.get('code_verifier') ?? '').digest('base64url')
      if (!given || asked.get('client_secret') !== CLIENT_SECRET || asked.get('client_id') !== CLIENT_ID || verifier !== given.challenge) {
        return send(400, { error: 'invalid_grant' })
      }
      const now = Math.floor(Date.now() / 1000)
      const { groups, ...who } = given.person
      return send(200, {
        id_token: token({ iss: ISSUER, aud: CLIENT_ID, iat: now, exp: now + 300, nonce: given.nonce, email_verified: true, ...who,
          ...(groups ? { groups } : {}) }),
      })
    }
    return send(404, { error: `${req.method} ${req.url}` })
  })
  await new Promise<void>((done) => server.listen(0, '127.0.0.1', done))

  return {
    url: `http://127.0.0.1:${(server.address() as AddressInfo).port}`,
    signsIn(next) { person = next },
    async serveSignIn(context) {
      // Playwright doesn't catch where a redirect leads, so MissionFlow's
      // own redirect to the provider is passed on as a fresh request, with
      // the cookie it sets.
      await context.route('**/api/auth/sso/*/start**', async (route) => {
        const response = await route.fetch({ maxRedirects: 0 })
        const { location, ...headers } = response.headers()
        if (!location) return route.fulfill({ response })
        return route.fulfill({ response, status: 200, headers: { ...headers, 'content-type': 'text/html' },
          body: `<!doctype html><script>location.replace(${JSON.stringify(location)})</script>` })
      })
      await context.route(`${ISSUER}/authorize**`, async (route) => {
        const asked = new URL(route.request().url()).searchParams
        const code = randomUUID()
        codes.set(code, { nonce: asked.get('nonce') ?? '', challenge: asked.get('code_challenge') ?? '', person })
        const back = new URL(asked.get('redirect_uri') ?? '')
        back.search = new URLSearchParams({ code, state: asked.get('state') ?? '' }).toString()
        return route.fulfill({
          contentType: 'text/html',
          body: `<!doctype html><html lang="en"><title>Identity provider</title><h1>Sign in to Example IdP</h1>
            <p>${person.email}</p><a href=${JSON.stringify(back.toString())}>Continue</a></html>`,
        })
      })
    },
    stop: () => new Promise((done) => { server.close(() => done()); server.closeAllConnections() }),
  }
}
