import { defineConfig, devices } from '@playwright/test'
import { defineBddProject } from 'playwright-bdd'
import type { ModelMeta } from './lib/fixtures.ts'
import { SIZE } from './lib/generate.ts'
import { REUSE, staleBecause } from './lib/reuse.ts'

/** The models, built in this order. Each has a setup feature, which an
 *  admin runs through the screens on an empty database and saves as a
 *  snapshot, then its process features and its generator, which start from it. */
const MODELS = ['arts-center', 'food-bank', 'youth-mentoring']

const desktop = { ...devices['Desktop Chrome'], viewport: { width: 1280, height: 900 } }
/** A coverage run (npm run coverage) counts every function each page runs,
 *  which makes everything slower, so it gets three times as long. */
const SLOW = process.env.JS_COVERAGE ? 3 : 1
const MINUTE = 60_000 * SLOW

/** A project that runs the features in tests/<model> whose tags match. */
const features = (name: string, model: string, tags: string) =>
  defineBddProject({ name, features: `tests/${model}/*.feature`, steps: ['tests/steps/*.ts', 'lib/fixtures.ts'], tags })

const PROCESSES = 'not @setup and not @generator'

/** Whether this run includes the model, as far as --project says. */
const asked = process.argv.flatMap((arg, i, all) => arg === '--project' ? [all[i + 1]] : arg.startsWith('--project=') ? [arg.slice(10)] : [])
const runs = (model: string) => !asked.length || asked.some((project) => project.split(':')[0] === model || project.includes('*'))

/** The projects that need a model's setup first. With REUSE_SETUP=1 and a
 *  current snapshot there is nothing to wait for (see lib/reuse.ts). */
const needsSetup = (model: string): string[] => {
  if (!REUSE) return [`${model}:setup`]
  const why = staleBecause(model)
  if (why) {
    if (!process.env.TEST_WORKER_INDEX && runs(model)) console.log(`${model}: running its setup, because ${why}`)
    return [`${model}:setup`]
  }
  return []
}
const SETUP_FIRST = Object.fromEntries(MODELS.map((model) => [model, needsSetup(model)]))

export default defineConfig({
  globalSetup: './lib/global-setup.ts',
  outputDir: './test-results',
  // A process acts out a whole piece of work, so give it room.
  timeout: 10 * MINUTE,
  expect: { timeout: 10_000 * SLOW },
  fullyParallel: false,
  workers: process.env.CI ? 2 : 4,
  reporter: [['list'], ['html', { outputFolder: 'playwright-report', open: 'never' }]],
  use: {
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
    actionTimeout: 15_000 * SLOW,
  },
  projects: [...MODELS.flatMap((model) => [
    {
      ...features(`${model}:setup`, model, '@setup'),
      metadata: { model, fresh: true } satisfies ModelMeta,
      timeout: 15 * MINUTE,
      use: desktop,
    },
    {
      ...features(model, model, PROCESSES),
      dependencies: SETUP_FIRST[model],
      metadata: { model } satisfies ModelMeta,
      use: desktop,
    },
    {
      ...features(`${model}:phone`, model, PROCESSES),
      dependencies: SETUP_FIRST[model],
      metadata: { model } satisfies ModelMeta,
      use: { ...devices['Pixel 7'] },
    },
    // The same processes with the app in another of its languages. The ones
    // left out set up languages themselves, or a new install, which is in English.
    {
      ...features(`${model}:language`, model, `${PROCESSES} and not @english-only`),
      dependencies: SETUP_FIRST[model],
      metadata: { model, second: true } satisfies ModelMeta,
      use: desktop,
    },
    {
      ...features(`${model}:generate`, model, '@generator'),
      dependencies: SETUP_FIRST[model],
      metadata: { model } satisfies ModelMeta,
      timeout: SIZE === 'full' ? 6 * 60 * MINUTE : 25 * MINUTE,
      use: desktop,
    },
  ]),
  // The browser demo (demo/), which has no model and needs no setup.
  {
    ...features('demo', 'demo', PROCESSES),
    metadata: { model: 'demo' } satisfies ModelMeta,
    use: desktop,
  }],
})
