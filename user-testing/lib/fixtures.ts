// The fixtures every test file uses: a running Mission Flow for each
// worker, started from its model's setup snapshot (or empty, for the setup
// itself), and a random stream seeded from the run seed and the test's name.
import { test as base, expect } from '@playwright/test'
import { join } from 'node:path'
import { RUN_SEED, Rand, hash } from './random.ts'
import { RUNS, SNAPSHOTS, type Running, startMissionFlow } from './server.ts'

export interface ModelMeta {
  /** The model's folder under models/, such as "arts-center". */
  model: string
  /** The setup project starts from an empty database; the rest from its snapshot. */
  fresh?: boolean
}

export const snapshotOf = (model: string) => join(SNAPSHOTS, `${model}-setup.sqlite`)

export const test = base.extend<{ rand: Rand }, { org: Running }>({
  org: [async ({}, use, worker) => {
    const meta = worker.project.metadata as ModelMeta
    const dbFile = join(RUNS, `${worker.project.name.replace(/\W+/g, '-')}-${worker.workerIndex}`, 'mission-flow.sqlite')
    const running = await startMissionFlow({ dbFile, from: meta.fresh ? undefined : snapshotOf(meta.model) })
    await use(running)
    await running.stop()
  }, { scope: 'worker' }],

  baseURL: async ({ org }, use) => use(org.baseURL),

  rand: async ({}, use, info) => {
    const seed = hash(RUN_SEED, ...info.titlePath)
    await info.attach('seed', { body: `SEED=${RUN_SEED} (this test: ${seed})` })
    await use(new Rand(seed))
  },
})

export { expect }
