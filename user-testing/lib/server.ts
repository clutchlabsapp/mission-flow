// Starts the built Mission Flow program on a database of its own, so every
// test meets the app exactly as people get it. Nothing here reaches into
// the server's code or its database: tests only use the running app.
import { type ChildProcess, execFileSync, spawn } from 'node:child_process'
import { closeSync, copyFileSync, existsSync, mkdirSync, openSync, rmSync } from 'node:fs'
import { createServer } from 'node:net'
import { dirname, join, resolve } from 'node:path'
import { DatabaseSync } from 'node:sqlite'
import { fileURLToPath } from 'node:url'
import { phoneFile } from './phone.ts'

export const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '../..')
export const HERE = join(ROOT, 'user-testing')
/** The built program and web app; `npm run build:app` makes both. */
export const APP = process.env.MF_BIN ?? join(ROOT, 'bin/mission-flow')
/** A program only these tests use (server/cmd/usertesting): it runs the
 *  desktop app without its window, and puts the test plugin in place. */
export const TESTING = process.env.MF_TESTING_BIN ?? join(ROOT, 'bin/user-testing')
export const WEB_ROOT = process.env.MF_WEB_ROOT ?? join(ROOT, 'web/dist')
/** Databases of runs in progress, and the copies tests start from. */
export const RUNS = join(HERE, '.runs')
export const SNAPSHOTS = join(HERE, '.snapshots')

/** The administrator every new database starts with. */
export const ADMIN = { name: 'Admin', email: 'admin@example.org', password: 'User-testing-only-1!' }

export function checkBuilt() {
  for (const [path, hint] of [
    [APP, 'cd server && go build -o ../bin/mission-flow .'],
    [TESTING, 'cd server && go build -o ../bin/user-testing ./cmd/usertesting'],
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
  /** Stops the app and starts it again on the same database. */
  restart(): Promise<void>
  stop(): Promise<void>
}

/** Starts Mission Flow on `dbFile`, made empty first unless `from` names a
 *  snapshot to start from. `plugin` is the folder of a plugin to install
 *  first, turned off as the built-in ones are: people install from public
 *  git addresses, which a test shouldn't depend on. `standIn` is the address
 *  of a pretend service that plugins' web requests go to instead of the web.
 *  `throughProxy` reads the plugin catalog through the machine's proxy when
 *  it has one, which the app itself never does; without it the catalog is
 *  turned off, so no other test needs the internet. `releases` is a folder
 *  with a plugin's releases, which every plugin address then leads to. `language` is what the
 *  install reads in unless someone chooses otherwise. The stand-ins run the tests' own
 *  server (server/cmd/usertesting/serve.go) in place of the app. */
export async function startMissionFlow({ dbFile, from, plugin, standIn, throughProxy, releases, language, mail, storageSeconds }: {
  dbFile: string; from?: string; plugin?: string | string[]; standIn?: string; throughProxy?: boolean; releases?: string; language?: { code: string; label: string }
  /** How long a storage plugin's call may run, when not the usual minute. */
  storageSeconds?: number
  /** A folder each email is written to, whole, instead of the log. */
  mail?: string
}): Promise<Running> {
  checkBuilt()
  mkdirSync(dirname(dbFile), { recursive: true })
  for (const suffix of ['', '-wal', '-shm', '.phone.json']) rmSync(dbFile + suffix, { force: true })
  if (from) {
    if (!existsSync(from)) throw new Error(`No snapshot at ${from}: run the model's setup first.`)
    copyFileSync(from, dbFile)
    // The two-step sign-in keys people set up on this database.
    if (existsSync(`${from}.phone.json`)) copyFileSync(`${from}.phone.json`, `${dbFile}.phone.json`)
  }
  if (language) {
    const db = new DatabaseSync(dbFile)
    const value = { default: language.code, offered: [{ code: 'en', label: 'English', enabled: true }, { ...language, enabled: true }] }
    db.prepare("INSERT OR REPLACE INTO settings (name, value) VALUES ('languages', ?)").run(JSON.stringify(value))
    db.close()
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
    // Email is logged and marked sent, never delivered; or, with a mail
    // catcher, kept whole in its folder, so password resets are offered.
    EMAIL_DELIVERY: mail ? '' : 'log',
    ENCRYPTION_KEY: 'user-testing-key-never-used-for-real-data',
    // Visitors send X-Forwarded-For with an address of their own (see
    // lib/ui/visitor.ts), so each counts against form limits like a phone.
    TRUSTED_PROXY: 'true',
    ...(throughProxy ? {} : { PLUGIN_CATALOG_URL: 'off' }),
    ...(releases ? { PLUGIN_RELEASES: releases } : {}),
    ...(standIn ? { WEB_STAND_IN: standIn } : {}),
    ...(mail ? { MAIL_CATCHER: mail } : {}),
    ...(storageSeconds ? { STORAGE_TIME_SECONDS: String(storageSeconds) } : {}),
  }
  const ownServer = !!standIn || !!releases || !!mail || (!!throughProxy && !!(process.env.HTTPS_PROXY || process.env.https_proxy))
  const cwd = dirname(dbFile)
  if (!from) execFileSync(APP, ['migrate'], { env, cwd, stdio: 'ignore' })
  for (const folder of [plugin ?? []].flat()) execFileSync(TESTING, ['install-plugin', folder], { env, cwd, stdio: ['ignore', 'ignore', 'pipe'] })
  const baseURL = `http://127.0.0.1:${port}`
  phoneFile(baseURL, `${dbFile}.phone.json`)

  let server: ChildProcess
  const start = async () => {
    // The server's log goes next to its database: <db>.log.
    const log = openSync(`${dbFile}.log`, 'a')
    const [program, args] = ownServer ? [TESTING, ['serve', String(port)]] : [APP, ['serve', '--hostname', '127.0.0.1']]
    server = spawn(program, args, { env, cwd, stdio: ['ignore', log, log] })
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
    async restart() {
      await halt()
      await start()
    },
    stop: halt,
  }
}

export interface Desktop {
  /** The address the app's window opens first. */
  enter: string
  /** Where the window saves files. */
  saved: string
  /** The folder the person picks for backups. */
  backups: string
  stop(): Promise<void>
  /** Closes the app and opens it again on the same data. `enter` changes. */
  reopen(): Promise<void>
}

/** Starts the desktop app on a new, empty data folder: the real desktop
 *  server, with a stand-in for its window whose dialogs answer at once. */
export async function startDesktop(folder: string): Promise<Desktop> {
  checkBuilt()
  rmSync(folder, { recursive: true, force: true })
  mkdirSync(folder, { recursive: true })
  let app: ChildProcess
  const open = () => {
    const log = openSync(join(folder, 'desktop.log'), 'a')
    app = spawn(TESTING, ['desktop', folder], { stdio: ['ignore', 'pipe', log] })
    closeSync(log)
    return new Promise<string>((done, fail) => {
      let said = ''
      app.stdout!.on('data', (chunk) => {
        said += chunk
        if (said.includes('\n')) done(said.split('\n')[0])
      })
      app.once('error', fail)
      app.once('exit', (code) => fail(new Error(`The desktop app stopped (${code}): see ${folder}/desktop.log`)))
    })
  }
  const desktop: Desktop = {
    enter: await open(),
    saved: join(folder, 'saved'),
    backups: join(folder, 'backups'),
    stop: () => new Promise<void>((done) => {
      if (app.exitCode !== null) return done()
      app.once('exit', () => done())
      app.kill('SIGTERM')
    }),
    async reopen() {
      await desktop.stop()
      desktop.enter = await open()
    },
  }
  return desktop
}
