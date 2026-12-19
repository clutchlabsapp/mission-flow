// Each person's phone: the authenticator app that holds the two-step
// sign-in keys they set up, and makes the 6-digit codes from them. A key
// belongs to one database, so the phone's keys are kept in a file beside
// it (<db>.phone.json) and travel with its snapshots.
import { createHmac } from 'node:crypto'
import { existsSync, readFileSync, writeFileSync } from 'node:fs'

const files = new Map<string, string>()

/** Says where the app at `baseURL` keeps its people's keys. */
export function phoneFile(baseURL: string, file: string) {
  files.set(new URL(baseURL).origin, file)
}

function keys(origin: string): { file: string; keys: Record<string, string> } {
  const file = files.get(origin)
  if (!file) throw new Error(`No phone for ${origin}: start the app with startMissionFlow`)
  return { file, keys: existsSync(file) ? JSON.parse(readFileSync(file, 'utf8')) : {} }
}

/** Adds the key `email` set up on the app at `origin`. */
export function saveKey(origin: string, email: string, key: string) {
  const held = keys(origin)
  held.keys[email] = key
  writeFileSync(held.file, JSON.stringify(held.keys, null, 2))
}

export function hasKey(origin: string, email: string): boolean {
  return email in keys(origin).keys
}

// The server takes each code once, so a second sign-in in the same
// 30 seconds waits for the next one, as a person would. The last code used
// is kept in the phone's file too, so a test started from a snapshot just
// after setup signed someone in doesn't reuse setup's code.
const usedKey = (email: string) => `used ${email}`

/** The code the app on `email`'s phone shows now. */
export async function code(origin: string, email: string): Promise<string> {
  const held = keys(origin)
  const key = held.keys[email]
  if (!key) throw new Error(`${email} has not set up two-step sign-in on ${origin}`)
  let step = Math.floor(Date.now() / 30_000)
  const last = Number(held.keys[usedKey(email)] ?? -1)
  if (step <= last) {
    await new Promise((r) => setTimeout(r, (last + 1) * 30_000 - Date.now() + 200))
    step = last + 1
  }
  held.keys[usedKey(email)] = String(step)
  writeFileSync(held.file, JSON.stringify(held.keys, null, 2))
  return totp(key, step)
}

/** RFC 6238 with SHA-1, 6 digits and 30-second steps, as the app uses. */
function totp(base32: string, step: number): string {
  const counter = Buffer.alloc(8)
  counter.writeBigUInt64BE(BigInt(step))
  const mac = createHmac('sha1', decodeBase32(base32)).update(counter).digest()
  const at = mac[mac.length - 1] & 0x0f
  const n = (mac.readUInt32BE(at) & 0x7fffffff) % 1_000_000
  return String(n).padStart(6, '0')
}

function decodeBase32(text: string): Buffer {
  const alphabet = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567'
  let bits = 0
  let value = 0
  const out: number[] = []
  for (const ch of text.toUpperCase().replace(/[\s=]/g, '')) {
    const i = alphabet.indexOf(ch)
    if (i < 0) throw new Error(`Not a setup key: ${text}`)
    value = (value << 5) | i
    bits += 5
    if (bits >= 8) {
      out.push((value >>> (bits - 8)) & 0xff)
      bits -= 8
    }
  }
  return Buffer.from(out)
}
