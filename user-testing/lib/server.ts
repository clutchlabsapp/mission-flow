// Starts the built Mission Flow program on a database of its own, so every
// test meets the app exactly as people get it. Nothing here reaches into
// the server's code or its database: tests only use the running app.
import { type ChildProcess, execFileSync, spawn } from 'node:child_process'
import { closeSync, copyFileSync, existsSync, mkdirSync, openSync, rmSync } from 'node:fs'
import { createServer } from 'node:net'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { phoneFile } from './phone.ts'

export const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '../..')
export const HERE = join(ROOT, 'user-testing')
/** The built program and web app; `npm run build:app` makes both. */
export const APP = process.env.MF_BIN ?? join(ROOT, 'bin/mission-flow')
export const WEB_ROOT = process.env.MF_WEB_ROOT ?? join(ROOT, 'web/dist')
/** Databases of runs in progress, and the copies tests start from. */
export const RUNS = join(HERE, '.runs')
export const SNAPSHOTS = join(HERE, '.snapshots')

/** The administrator every new database starts with. */
export const ADMIN = { name: 'Admin', email: 'admin@example.org', password: 'User-testing-only-1!' }

export function checkBuilt() {
  for (const [path, hint] of [
    [APP, 'cd server && go build -o ../bin/mission-flow .'],
    [join(WEB_ROOT, 'index.html'), 'cd web && npm run build'],
  ]) {
    if (!existsSync(path)) throw new Error(`Missing ${path}. Run \`${hint}\` first, or \`npm run build:app\`.`)
  }
}

/** The program names the commit it came from, when the Makefile built it.
 *  Only the file's existence gets checked above, so a binary from an earlier
 *  commit keeps running unnoticed, and a test then fails on a screen that
 *  has nothing to do with the change: a payment checkbox was missing because
 *  the built-in plugins arrived after the binary was made. Warns rather than
 *  fails, because running an older app is sometimes what a person means, and
 *  only when the server's or the screens' code differs between the two commits: a commit
 *  that touched only the tests leaves the binary current. */
export function checkFresh() {
  let stamp = ''
  try {
    stamp = execFileSync(APP, ['--version'], { encoding: 'utf8' })
  } catch {}
  const built = /\((\w{7,})\)/.exec(stamp)?.[1]
  if (!built) return
  const git = (args: string[]) => {
    try {
      execFileSync('git', args, { cwd: ROOT, stdio: 'ignore' })
      return true
    } catch {
      return false
    }
  }
  if (!git(['cat-file', '-e', `${built}^{commit}`])) return
  // The screens are built from web/ into the binary too, so a change there
  // leaves it just as stale as a change to the server.
  if (git(['diff', '--quiet', built, 'HEAD', '--', 'server', 'web', ':(exclude)server/internal/webapp/site'])) return
  console.warn(`\n${APP} was built from ${built}, and the app's code (server or screens) has changed since: the app under test is not this code. Rebuild it, or point MF_BIN at a binary you know is current.\n`)
}

async function freePort(): Promise<number> {
  return new Promise((done, fail) => {
    const probe = createServer()
    probe.unref()
    probe.on('error', fail)
    probe.listen(0, '127.0.0.1', () => {
      const { port } = probe.address() as { port: number }
      probe.close(() => done(port))
    })
  })
}

export interface Running {
  baseURL: string
  dbFile: string
  /** Stops the app, copies its database to `to`, and starts it again. */
  snapshot(to: string): Promise<void>
  stop(): Promise<void>
}

/** Starts Mission Flow on `dbFile`, made empty first unless `from` names a
 *  snapshot to start from. */
export async function startMissionFlow({ dbFile, from }: { dbFile: string; from?: string }): Promise<Running> {
  checkBuilt()
  mkdirSync(dirname(dbFile), { recursive: true })
  for (const suffix of ['', '-wal', '-shm', '.phone.json']) rmSync(dbFile + suffix, { force: true })
  if (from) {
    if (!existsSync(from)) throw new Error(`No snapshot at ${from}: run the model's setup first.`)
    copyFileSync(from, dbFile)
    // The two-step sign-in keys people set up on this database.
    if (existsSync(`${from}.phone.json`)) copyFileSync(`${from}.phone.json`, `${dbFile}.phone.json`)
  }
  const port = await freePort()
  const env = {
    ...process.env,
    DATABASE_URL: `sqlite://${dbFile}`,
    WEB_ROOT,
    PORT: String(port),
    ADMIN_EMAIL: ADMIN.email,
    ADMIN_PASSWORD: ADMIN.password,
    EVENT_LAG_SECONDS: '0',
    // Email is logged and marked sent, never delivered.
    EMAIL_DELIVERY: 'log',
    ENCRYPTION_KEY: 'user-testing-key-never-used-for-real-data',
    // Visitors send X-Forwarded-For with an address of their own (see
    // lib/ui/visitor.ts), so each counts against form limits like a phone.
    TRUSTED_PROXY: 'true',
  }
  const cwd = dirname(dbFile)
  if (!from) execFileSync(APP, ['migrate'], { env, cwd, stdio: 'ignore' })
  const baseURL = `http://127.0.0.1:${port}`
  phoneFile(baseURL, `${dbFile}.phone.json`)

  let server: ChildProcess
  const start = async () => {
    // The server's log goes next to its database: <db>.log.
    const log = openSync(`${dbFile}.log`, 'a')
    server = spawn(APP, ['serve', '--hostname', '127.0.0.1'], { env, cwd, stdio: ['ignore', log, log] })
    closeSync(log)
    for (let i = 0; ; i++) {
      try {
        if ((await fetch(`${baseURL}/health`)).ok) return
      } catch { /* not up yet */ }
      if (i > 150) throw new Error(`Mission Flow did not start on ${baseURL}`)
      await new Promise((r) => setTimeout(r, 200))
    }
  }
  const halt = () => new Promise<void>((done) => {
    if (!server || server.exitCode !== null) return done()
    server.once('exit', () => done())
    server.kill('SIGTERM')
  })
  await start()
  return {
    baseURL,
    dbFile,
    async snapshot(to) {
      await halt()
      mkdirSync(dirname(to), { recursive: true })
      copyFileSync(dbFile, to)
      rmSync(`${to}.phone.json`, { force: true })
      if (existsSync(`${dbFile}.phone.json`)) copyFileSync(`${dbFile}.phone.json`, `${to}.phone.json`)
      await start()
    },
    stop: halt,
  }
}
