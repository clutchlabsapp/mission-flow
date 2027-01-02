// The fixtures every step uses: a running Mission Flow for each worker,
// started from its model's setup snapshot (or empty, for the setup itself),
// a random stream seeded from the run seed and the scenario's name, and the
// scenario's own notes. A scenario that changes the whole app gets a server
// of its own: its first sentence says so (tests/steps/servers.ts).
import { type Page, expect } from '@playwright/test'
import { test as base } from 'playwright-bdd'
import { join } from 'node:path'
import { JS_COVERAGE, watchBrowser, watchContext, writeAll } from './coverage.ts'
import { startDemoSite } from './demo-site.ts'
import { NAMES, SECOND, readIn } from './language.ts'
import { MODELS, type Model } from './models.ts'
import { Notes } from './notes.ts'
import { type PartnerSite, startPartnerSite } from './partner-site.ts'
import { PluginReleases, TEST_PLUGIN } from './plugin-releases.ts'
import { RUN_SEED, Rand, hash } from './random.ts'
import { type Desktop, RUNS, SNAPSHOTS, type Running, startDesktop, startMissionFlow } from './server.ts'
import { type IdPStandIn, startIdP } from './idp-stand-in.ts'
import { type SquareStandIn, startSquare } from './square-stand-in.ts'
import { type StorageStandIn, startStorage } from './storage-stand-in.ts'
import { writeStoragePlugins } from './storage-plugins.ts'
import { Inbox } from './inbox.ts'
import { visitor } from './ui/visitor.ts'

export interface ModelMeta {
  /** The model's folder under models/, such as "arts-center". */
  model: string
  /** The setup project starts from an empty database; the rest from its snapshot. */
  fresh?: boolean
  /** Whether the app is read in the run's second language (lib/language.ts). */
  second?: boolean
}

const languageOf = (meta: ModelMeta) => meta.second ? { code: SECOND, label: NAMES[SECOND] ?? SECOND } : undefined

export const snapshotOf = (model: string) => join(SNAPSHOTS, `${model}-setup.sqlite`)

interface Fixtures {
  rand: Rand
  notes: Notes
  model: Model
  /** Does `work` on a visitor's own device, with no sign-in. */
  asVisitor: (work: (tab: Page) => Promise<void>) => Promise<void>
  /** A second computer, for someone who works while `page` is in use. */
  otherDesk: Page
  /** Another organization's website. */
  partner: PartnerSite
  freshSignIns: void
  browserErrors: void
  jsCoverage: void
}

/** Servers that a test has already run on. */
const used = new WeakSet<Running>()

export const test = base.extend<Fixtures, { org: Running }>({
  org: [async ({}, use, worker) => {
    const meta = worker.project.metadata as ModelMeta
    const dbFile = join(RUNS, `${worker.project.name.replace(/\W+/g, '-')}-${worker.workerIndex}`, 'mission-flow.sqlite')
    const running = await startMissionFlow({ dbFile, from: meta.fresh ? undefined : snapshotOf(meta.model), language: languageOf(meta) })
    await use(running)
    await running.stop()
  }, { scope: 'worker' }],

  baseURL: async ({ org }, use) => use(org.baseURL),

  // With JS_COVERAGE set, counts which of the web app's code every page
  // runs (lib/coverage.ts).
  jsCoverage: [async ({ browser, context }, use) => {
    if (!JS_COVERAGE) return use()
    watchBrowser(browser)
    watchContext(context)
    await use()
    await writeAll(context)
  }, { auto: true }],

  // The app allows 10 sign-ins to one account in 10 minutes. Scenarios share
  // the staff's accounts, so between them they would use that up. The count
  // is kept in memory: a restart starts it again.
  freshSignIns: [async ({ org }, use) => {
    if (used.has(org)) await org.restart()
    used.add(org)
    await use()
  }, { auto: true }],

  // Fails a test when a page throws or logs an error. Failed requests are
  // left out: the screens show those, and some (a 401 before sign-in) are
  // expected.
  // A plugin's public page is sealed off from the app: the browser saying it
  // blocked something there is the seal working, not a fault.
  browserErrors: [async ({ page }, use, info) => {
    if ((info.project.metadata as ModelMeta).second) await readIn(page, SECOND)
    const errors: string[] = []
    page.on('pageerror', (e) => errors.push(e.message))
    page.on('console', (m) => {
      if (m.type() !== 'error' || m.text().startsWith('Failed to load resource')) return
      if (isBlocked(m.text()) && publicPages.get(page)?.has(new URL(m.location().url || page.url()).pathname)) return
      errors.push(m.text())
    })
    await use()
    expect(errors, 'errors in the browser').toEqual([])
  }, { auto: true }],

  rand: async ({}, use, info) => {
    // Each project and each --repeat-each run gets its own stream, so a
    // phone run or a repeat acts out a different case, the same each time.
    const seed = hash(RUN_SEED, info.project.name, info.repeatEachIndex, ...info.titlePath)
    await info.attach('seed', { body: `SEED=${RUN_SEED} (this test: ${seed})` })
    await use(new Rand(seed))
  },

  notes: async ({ rand }, use) => use(new Notes(rand)),

  model: async ({}, use, info) => use(MODELS[(info.project.metadata as ModelMeta).model]),

  asVisitor: async ({ browser, baseURL, rand }, use) => use(async (work) => {
    const device = await visitor(browser, baseURL, rand)
    await work(await device.newPage())
    await device.close()
  }),

  otherDesk: async ({ browser, baseURL }, use, info) => {
    const { viewport, userAgent, isMobile, hasTouch, deviceScaleFactor } = info.project.use
    const device = await browser.newContext({ baseURL, viewport, userAgent, isMobile, hasTouch, deviceScaleFactor })
    const page = await device.newPage()
    if ((info.project.metadata as ModelMeta).second) await readIn(page, SECOND)
    await use(page)
    await device.close()
  },

  partner: async ({}, use) => {
    const site = await startPartnerSite()
    await use(site)
    await site.stop()
  },
})

type Options = { plugin?: string | string[]; standIn?: string; throughProxy?: boolean; releases?: string; mail?: string; storageSeconds?: number }

/** A server for one scenario, from the model's snapshot. `name` tells its
 *  database from the others'. */
async function ownServer(name: string, info: { project: { name: string; metadata: unknown }; workerIndex: number }, use: (running: Running) => Promise<void>, options: Options = {}) {
  const meta = info.project.metadata as ModelMeta
  const running = await startMissionFlow({
    dbFile: join(RUNS, `${name}-${info.project.name.replace(/\W+/g, '-')}-${info.workerIndex}`, 'mission-flow.sqlite'),
    from: snapshotOf(meta.model), language: languageOf(meta), ...options,
  })
  try {
    await use(running)
  } finally {
    await running.stop()
  }
}

/** The same test on a server of its own, for work that changes the whole
 *  app, such as its time zone, which the model's other tests don't expect. */
export const aloneTest = test.extend<{ own: Running }>({
  own: async ({}, use, info) => ownServer('alone', info, use),
  baseURL: async ({ own }, use) => use(own.baseURL),
})

/** On a server of its own that can reach the plugin catalog. */
export const onlineTest = test.extend<{ own: Running }>({
  own: async ({}, use, info) => ownServer('online', info, use, { throughProxy: true }),
  baseURL: async ({ own }, use) => use(own.baseURL),
})

/** On a server of its own with the test plugin in plugins/, turned off. */
export const pluginTest = test.extend<{ own: Running }>({
  own: async ({}, use, info) => ownServer('plugin', info, use, { plugin: TEST_PLUGIN }),
  baseURL: async ({ own }, use) => use(own.baseURL),
})

/** On a server of its own where every plugin address leads to a folder of
 *  releases on this machine. */
export const releasesTest = test.extend<{ releases: PluginReleases; own: Running }>({
  releases: async ({}, use, info) => use(new PluginReleases(join(RUNS, `releases-${info.project.name.replace(/\W+/g, '-')}-${info.workerIndex}`))),
  own: async ({ releases }, use, info) => ownServer('update', info, use, { releases: releases.folder }),
  baseURL: async ({ own }, use) => use(own.baseURL),
})

/** On a server of its own whose Square is a stand-in on this machine. */
export const squareTest = test.extend<{ square: SquareStandIn; own: Running }>({
  square: async ({}, use) => {
    const square = await startSquare()
    await use(square)
    await square.stop()
  },
  own: async ({ square }, use, info) => ownServer('square', info, use, { standIn: square.url }),
  baseURL: async ({ own }, use) => use(own.baseURL),
})

/** On a server of its own whose single sign-on provider is a stand-in on
 *  this machine. */
export const ssoTest = test.extend<{ idp: IdPStandIn; own: Running }>({
  idp: async ({}, use) => {
    const idp = await startIdP()
    await use(idp)
    await idp.stop()
  },
  own: async ({ idp }, use, info) => ownServer('sso', info, use, { standIn: idp.url }),
  baseURL: async ({ own }, use) => use(own.baseURL),
})

/** On a server of its own with a fake storage plugin for each kind of
 *  connection, all reaching a pretend storage service on this machine. A
 *  storage call may run 3 seconds, so a slow store is found quickly. */
export const storageTest = test.extend<{ storage: StorageStandIn; own: Running }>({
  storage: async ({}, use) => {
    const storage = await startStorage()
    await use(storage)
    await storage.stop()
  },
  own: async ({ storage }, use, info) => {
    const plugins = writeStoragePlugins(join(RUNS, `storage-plugins-${info.workerIndex}`))
    await ownServer('storage', info, use, { plugin: plugins, standIn: storage.url, storageSeconds: 3 })
  },
  baseURL: async ({ own }, use) => use(own.baseURL),
})

/** On a server of its own that keeps each email it sends, whole, in an
 *  inbox the test reads, in place of sending it. */
export const mailTest = test.extend<{ inbox: Inbox; own: Running }>({
  inbox: async ({}, use, info) => use(new Inbox(join(RUNS, `mail-${info.project.name.replace(/\W+/g, '-')}-${info.workerIndex}`, 'inbox'))),
  own: async ({ inbox }, use, info) => ownServer('mail', info, use, { mail: inbox.folder }),
  baseURL: async ({ own }, use) => use(own.baseURL),
})

/** On the desktop app, on an empty folder, in place of any server. */
export const desktopTest = test.extend<{ desktop: Desktop }>({
  desktop: async ({}, use, info) => {
    const app = await startDesktop(join(RUNS, `desktop-${info.project.name.replace(/\W+/g, '-')}-${info.workerIndex}`))
    await use(app)
    await app.stop()
  },
  baseURL: async ({ desktop }, use) => use(new URL('/', desktop.enter).href),
})

/** On the browser demo, in place of any server. */
export const demoTest = test.extend<object, { org: Running }>({
  org: [async ({}, use) => {
    const site = await startDemoSite()
    await use(site)
    await site.stop()
  }, { scope: 'worker' }],
})

export { expect }

/** The public pages a test opened, by page: what the browser blocks on them
 *  is expected. */
const publicPages = new WeakMap<Page, Set<string>>()

export function openingPublicPage(page: Page, address: string) {
  const seen = publicPages.get(page) ?? new Set<string>()
  seen.add(new URL(address, 'http://x').pathname)
  publicPages.set(page, seen)
}

const isBlocked = (text: string) => /^Blocked script execution in|violates the following Content Security Policy|^Fetch API cannot load .*Content Security Policy/.test(text)
