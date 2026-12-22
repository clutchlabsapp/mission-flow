// The fixtures every test file uses: a running Mission Flow for each
// worker, started from its model's setup snapshot (or empty, for the setup
// itself), and a random stream seeded from the run seed and the test's name.
import { test as base, expect } from '@playwright/test'
import { join } from 'node:path'
import { NAMES, SECOND, readIn } from './language.ts'
import { RUN_SEED, Rand, hash } from './random.ts'
import { RUNS, SNAPSHOTS, type Running, startMissionFlow } from './server.ts'

export interface ModelMeta {
  /** The model's folder under models/, such as "arts-center". */
  model: string
  /** The setup project starts from an empty database; the rest from its snapshot. */
  fresh?: boolean
  /** Whether the app is read in the run's second language (lib/language.ts). */
  second?: boolean
}

export const languageOf = (meta: ModelMeta) => meta.second ? { code: SECOND, label: NAMES[SECOND] ?? SECOND } : undefined

export const snapshotOf = (model: string) => join(SNAPSHOTS, `${model}-setup.sqlite`)

export const test = base.extend<{ rand: Rand; browserErrors: void }, { org: Running }>({
  org: [async ({}, use, worker) => {
    const meta = worker.project.metadata as ModelMeta
    const dbFile = join(RUNS, `${worker.project.name.replace(/\W+/g, '-')}-${worker.workerIndex}`, 'mission-flow.sqlite')
    const running = await startMissionFlow({ dbFile, from: meta.fresh ? undefined : snapshotOf(meta.model), language: languageOf(meta) })
    await use(running)
    await running.stop()
  }, { scope: 'worker' }],

  baseURL: async ({ org }, use) => use(org.baseURL),

  // Fails a test when a page throws or logs an error. Failed requests are
  // left out: the screens show those, and some (a 401 before sign-in) are
  // expected.
  browserErrors: [async ({ page }, use, info) => {
    if ((info.project.metadata as ModelMeta).second) await readIn(page, SECOND)
    const errors: string[] = []
    page.on('pageerror', (e) => errors.push(e.message))
    page.on('console', (m) => {
      if (m.type() === 'error' && !m.text().startsWith('Failed to load resource')) errors.push(m.text())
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
})

/** The same test, on a server of its own: for work that changes the whole
 *  app, such as its plugins or its time zone, which the model's other tests
 *  don't expect. `name` tells its database from the others'. */
export const testAlone = (name: string, options: { plugin?: string; throughProxy?: boolean } = {}) =>
  test.extend<{}, { org: Running }>({
    org: [async ({}, use, worker) => {
      const meta = worker.project.metadata as ModelMeta
      const running = await startMissionFlow({
        dbFile: join(RUNS, `${name}-${worker.project.name.replace(/\W+/g, '-')}-${worker.workerIndex}`, 'mission-flow.sqlite'),
        from: snapshotOf(meta.model), language: languageOf(meta), ...options,
      })
      await use(running)
      await running.stop()
    }, { scope: 'worker' }],
  })

export { expect }
