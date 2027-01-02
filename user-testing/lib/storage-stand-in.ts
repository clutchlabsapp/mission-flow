// A pretend storage service, on this machine, for the fake storage plugins
// (lib/storage-plugins.ts). It keeps files in memory and checks each kind
// of connection's keys the way a real service would: it verifies SigV4
// signatures, and JWT sign-ins against a key pair made when it starts. A
// test can switch it into a failure to see what people are shown.
import { createHash, createHmac, createVerify, generateKeyPairSync, randomUUID } from 'node:crypto'
import { type IncomingMessage, type ServerResponse, createServer } from 'node:http'
import type { AddressInfo } from 'node:net'
import type { Kind } from './storage-plugins.ts'

/** The keys an admin types for each kind. */
export const KEYS = {
  bearer: { token: 'bearer-stand-in-token' },
  header: { token: 'header-stand-in-key' },
  basic: { user: 'stand-in-user', password: 'stand-in-password' },
  oauth2: { clientId: 'stand-in-client', clientSecret: 'stand-in-client-secret', account: 'ACCOUNT-7' },
  jwt: { email: 'files@stand-in.iam.example.com' },
  sigv4: { accessKey: 'AKIASTANDIN', secretKey: 'stand-in-secret-access-key', region: 'auto' },
}

/** Ways the service can fail.
 *  - refuse: every request is refused as if the keys were wrong (401)
 *  - down: it answers 503 to everything
 *  - slow: it waits past the storage time limit before answering
 *  - missing: it has none of the files asked for
 *  - damaged: it gives back changed bytes
 *  - deleteFails: it answers 500 to a delete
 *  - tokenFails: its sign-in address answers 500
 *  - expire: each token works for one request
 *  - clock: it thinks the time is ten minutes on from the server's
 *  - broken: it answers 418, which makes the fake plugin throw */
export type Failure = 'refuse' | 'down' | 'slow' | 'missing' | 'damaged' | 'deleteFails' | 'tokenFails' | 'expire' | 'clock' | 'broken'

export interface StorageStandIn {
  url: string
  /** The JWT connection's private key, to paste in Setup. */
  privateKey: string
  /** The files it holds, by kind and key. */
  files: Map<string, Buffer>
  /** Each request the service took as the keys' owner, as "<kind> <method>". */
  accepted: string[]
  /** Secrets in any form they might be leaked in, for checking logs. */
  secrets: string[]
  fail(failure: Failure | null): void
  stop(): Promise<void>
}

const SLOW_MS = 8_000

async function body(req: IncomingMessage) {
  const chunks: Buffer[] = []
  for await (const chunk of req) chunks.push(chunk as Buffer)
  return Buffer.concat(chunks)
}

const sha = (data: Buffer | string) => createHash('sha256').update(data).digest('hex')
const hmac = (key: Buffer | string, text: string) => createHmac('sha256', key).update(text).digest()
const b64url = (text: string) => Buffer.from(text, 'base64url').toString()

/** Checks an AWS Signature V4 request: the same canonical request, signed
 *  with the same secret, at a time close to the service's own. */
function sigv4(req: IncomingMessage, data: Buffer, now: number): boolean {
  const auth = req.headers.authorization ?? ''
  const parts = /^AWS4-HMAC-SHA256 Credential=([^/]+)\/(\d{8})\/([^/]+)\/([^/]+)\/aws4_request, ?SignedHeaders=([^,]+), ?Signature=([0-9a-f]{64})$/.exec(auth)
  if (!parts) return false
  const [, access, day, region, service, signed, signature] = parts
  const amzDate = String(req.headers['x-amz-date'] ?? '')
  if (access !== KEYS.sigv4.accessKey || region !== KEYS.sigv4.region || service !== 's3' || !amzDate.startsWith(day)) return false
  const when = Date.parse(amzDate.replace(/^(\d{4})(\d{2})(\d{2})T(\d{2})(\d{2})(\d{2})Z$/, '$1-$2-$3T$4:$5:$6Z'))
  if (!(Math.abs(when - now) < 5 * 60_000)) return false
  const payload = String(req.headers['x-amz-content-sha256'] ?? '')
  if (payload !== sha(data)) return false
  const url = new URL(req.url!, 'http://x')
  const query = [...url.searchParams].map(([k, v]) => `${encodeURIComponent(k)}=${encodeURIComponent(v)}`).sort().join('&')
  const headers = signed.split(';').map((name) => {
    const value = name === 'host' ? String(req.headers['x-meant-for']) : String(req.headers[name] ?? '')
    return `${name}:${value.trim().replace(/\s+/g, ' ')}\n`
  }).join('')
  const canonical = [req.method, url.pathname, query, headers, signed, payload].join('\n')
  const scope = `${day}/${region}/${service}/aws4_request`
  const toSign = ['AWS4-HMAC-SHA256', amzDate, scope, sha(canonical)].join('\n')
  let key = hmac(`AWS4${KEYS.sigv4.secretKey}`, day)
  for (const part of [region, service, 'aws4_request']) key = hmac(key, part)
  return createHmac('sha256', key).update(toSign).digest('hex') === signature
}

export async function startStorage(): Promise<StorageStandIn> {
  const pair = generateKeyPairSync('rsa', { modulusLength: 2048 })
  const privateKey = pair.privateKey.export({ type: 'pkcs8', format: 'pem' }).toString()
  const files = new Map<string, Buffer>()
  const accepted: string[] = []
  const tokens = new Map<string, Kind>()
  let failure: Failure | null = null
  const now = () => Date.now() + (failure === 'clock' ? 10 * 60_000 : 0)

  function signIn(kind: Kind, req: IncomingMessage, data: Buffer): boolean {
    const form = new URLSearchParams(data.toString())
    if (kind === 'oauth2') {
      const basic = `Basic ${Buffer.from(`${KEYS.oauth2.clientId}:${KEYS.oauth2.clientSecret}`).toString('base64')}`
      return req.headers.authorization === basic && form.get('grant_type') === 'client_credentials' && form.get('subject_id') === KEYS.oauth2.account
    }
    const [head, claims, signature] = (form.get('assertion') ?? '').split('.')
    if (form.get('grant_type') !== 'urn:ietf:params:oauth:grant-type:jwt-bearer' || !signature) return false
    const verifier = createVerify('RSA-SHA256').update(`${head}.${claims}`)
    if (JSON.parse(b64url(head)).alg !== 'RS256' || !verifier.verify(pair.publicKey, Buffer.from(signature, 'base64url'))) return false
    const claim = JSON.parse(b64url(claims))
    const seconds = now() / 1000
    return claim.iss === KEYS.jwt.email && claim.aud === `https://${req.headers['x-meant-for']}/jwt/token` &&
      claim.scope === 'files' && claim.iat <= seconds + 60 && claim.exp > seconds
  }

  function allowed(kind: Kind, req: IncomingMessage, data: Buffer): boolean {
    const auth = req.headers.authorization ?? ''
    switch (kind) {
      case 'bearer': return auth === `Bearer ${KEYS.bearer.token}`
      case 'header': return req.headers['x-api-key'] === KEYS.header.token && !auth
      case 'basic': return auth === `Basic ${Buffer.from(`${KEYS.basic.user}:${KEYS.basic.password}`).toString('base64')}`
      case 'oauth2':
      case 'jwt': {
        const token = auth.replace(/^Bearer /, '')
        if (tokens.get(token) !== kind) return false
        if (failure === 'expire') tokens.delete(token)
        return true
      }
      case 'sigv4': return sigv4(req, data, now())
    }
  }

  async function answer(req: IncomingMessage, res: ServerResponse) {
    const data = await body(req)
    const path = new URL(req.url!, 'http://x').pathname
    const [, kind, ...rest] = path.split('/') as [string, Kind, ...string[]]
    const key = decodeURIComponent(rest.join('/'))
    const send = (status: number, content: Buffer | string = '', type = 'application/json') =>
      res.writeHead(status, { 'Content-Type': type }).end(content)
    if (req.headers['x-meant-for'] !== 'files.example.com') return send(404)
    if (failure === 'slow') await new Promise((r) => setTimeout(r, SLOW_MS))
    if (failure === 'down') return send(503, '{"error":"down for maintenance"}')
    if (req.method === 'POST' && key === 'token' && (kind === 'oauth2' || kind === 'jwt')) {
      if (failure === 'tokenFails') return send(500, '{"error":"server_error"}')
      if (!signIn(kind, req, data)) return send(401, '{"error":"invalid_client"}')
      const token = randomUUID()
      tokens.set(token, kind)
      return send(200, JSON.stringify({ access_token: token, token_type: 'Bearer', expires_in: 3600 }))
    }
    if (failure === 'refuse' || !allowed(kind, req, data)) {
      return send(kind === 'sigv4' ? 403 : 401, kind === 'sigv4' && failure === 'clock' ? '<Code>RequestTimeTooSkewed</Code>' : '{"error":"unauthorized"}')
    }
    if (failure === 'broken') return send(418)
    accepted.push(`${kind} ${req.method}`)
    const name = `${kind}/${key}`
    if (key === '') return send(200, '[]')
    switch (req.method) {
      case 'PUT':
        files.set(name, data)
        return send(200, '{}')
      case 'GET': {
        const kept = files.get(name)
        if (!kept || failure === 'missing') return send(404)
        return send(200, failure === 'damaged' ? Buffer.concat([kept, Buffer.from('changed')]) : kept, 'application/octet-stream')
      }
      case 'DELETE':
        if (failure === 'deleteFails') return send(500, '{"error":"internal"}')
        if (!files.delete(name)) return send(404)
        return send(204)
    }
    return send(405)
  }

  const server = createServer((req, res) => {
    answer(req, res).catch((e) => res.writeHead(500).end(String(e)))
  })
  await new Promise<void>((done) => server.listen(0, '127.0.0.1', done))
  const { port } = server.address() as AddressInfo
  const secrets = [KEYS.bearer.token, KEYS.header.token, KEYS.basic.password, KEYS.oauth2.clientSecret, KEYS.sigv4.secretKey,
    privateKey.split('\n')[1]]
  return {
    url: `http://127.0.0.1:${port}`,
    privateKey,
    files,
    accepted,
    secrets,
    fail(next) { failure = next },
    stop: () => new Promise((done) => {
      server.closeAllConnections()
      server.close(() => done())
    }),
  }
}
