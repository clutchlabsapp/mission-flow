// Fake storage plugins, one for each kind of connection, written to a
// folder at the start of a run. Each keeps files at the pretend storage
// service (lib/storage-stand-in.ts) and keeps nothing itself. They differ
// only in how their connection's keys go on a request.
import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

export const HOST = 'files.example.com'

export type Kind = 'bearer' | 'header' | 'basic' | 'oauth2' | 'jwt' | 'sigv4'
export const KINDS: Kind[] = ['bearer', 'header', 'basic', 'oauth2', 'jwt', 'sigv4']

/** What an admin sees each fake plugin as. */
export const pluginName = (kind: Kind) => `Pretend store (${kind})`
export const pluginId = (kind: Kind) => `files${kind}`

type Field = { key: string; label: string; secret?: boolean }

const connections: Record<Kind, { auth: object; fields: Field[] }> = {
  bearer: { auth: { kind: 'bearer', token: 'token' }, fields: [{ key: 'token', label: 'Token', secret: true }] },
  header: { auth: { kind: 'header', header: 'X-Api-Key', token: 'token' }, fields: [{ key: 'token', label: 'API key', secret: true }] },
  basic: {
    auth: { kind: 'basic', username: 'user', password: 'password' },
    fields: [{ key: 'user', label: 'User name' }, { key: 'password', label: 'Password', secret: true }],
  },
  oauth2: {
    // The extra value is sent with the sign-in, as Box wants its account.
    auth: { kind: 'oauth2', username: 'clientId', password: 'clientSecret', tokenUrl: `https://${HOST}/oauth2/token`, extra: { subject_id: 'account' } },
    fields: [{ key: 'clientId', label: 'Client id' }, { key: 'clientSecret', label: 'Client secret', secret: true }, { key: 'account', label: 'Account' }],
  },
  jwt: {
    auth: { kind: 'jwt', key: 'privateKey', issuer: 'email', tokenUrl: `https://${HOST}/jwt/token`, scope: 'files' },
    fields: [{ key: 'email', label: 'Client email' }, { key: 'privateKey', label: 'Private key', secret: true }],
  },
  sigv4: {
    auth: { kind: 'sigv4', username: 'accessKey', password: 'secretKey', region: 'region', service: 's3' },
    fields: [{ key: 'accessKey', label: 'Access key id' }, { key: 'secretKey', label: 'Secret access key', secret: true }, { key: 'region', label: 'Region' }],
  },
}

function logic(kind: Kind) {
  return `import { http } from "mission-flow"

const at = (key) => "https://${HOST}/${kind}/" + key

// The pretend service answers 418 when a test wants the plugin itself to
// fail.
function check(r) {
  if (r.status === 418) throw new Error("the fake plugin broke on purpose")
  if (!r.ok) throw new Error("the store answered " + r.status)
}

export const storage = {
  put({ key, contentType, file }) {
    check(http.fetch(at(key), { connection: "${kind}", method: "PUT", file: file.handle, headers: { "Content-Type": contentType } }))
    return {}
  },
  get({ key }) {
    const r = http.fetch(at(key), { connection: "${kind}", download: true })
    if (r.status === 404) return { missing: true }
    check(r)
    return { file: r.file }
  },
  delete({ key }) {
    const r = http.fetch(at(key), { connection: "${kind}", method: "DELETE" })
    if (r.status === 404) return { missing: true }
    check(r)
    return {}
  },
}

export const verify = {
  ${kind}() {
    check(http.fetch("https://${HOST}/${kind}/", { connection: "${kind}" }))
    return { id: "${kind}", name: "Pretend store" }
  },
}
`
}

/** Writes the fake plugins under folder, one folder each, and gives their
 *  folders. */
export function writeStoragePlugins(folder: string): string[] {
  return KINDS.map((kind) => {
    const dir = join(folder, pluginId(kind))
    mkdirSync(join(dir, 'logic'), { recursive: true })
    const { auth, fields } = connections[kind]
    writeFileSync(join(dir, 'mission-flow-plugin.json'), JSON.stringify({
      format: 1, id: pluginId(kind), name: pluginName(kind), version: '1.0.0',
      description: `A fake storage plugin for the user tests, with a ${kind} connection.`, author: 'MissionFlow',
      setup: {}, logic: { entry: 'logic/index.ts' },
      connections: [{ id: kind, label: `Pretend store (${kind})`, hosts: [HOST], auth, fields }],
      storage: { connection: kind },
    }, null, 2))
    writeFileSync(join(dir, 'logic', 'index.ts'), logic(kind))
    return dir
  })
}
