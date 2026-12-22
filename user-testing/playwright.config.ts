import { defineConfig, devices } from '@playwright/test'
import { defineBddProject } from 'playwright-bdd'
import type { ModelMeta } from './lib/fixtures.ts'
import { SIZE } from './lib/generate.ts'

/** The models, built in this order. Each has a setup feature, which an
 *  admin runs through the screens on an empty database and saves as a
 *  snapshot, then its process features and its generator, which start from it. */
const MODELS = ['arts-center', 'food-bank', 'youth-mentoring']

const desktop = { ...devices['Desktop Chrome'], viewport: { width: 1280, height: 900 } }
const MINUTE = 60_000

/** A project that runs the features in tests/<model> whose tags match. */
const features = (name: string, model: string, tags: string) =>
  defineBddProject({ name, features: `tests/${model}/*.feature`, steps: ['tests/steps/*.ts', 'lib/fixtures.ts'], tags })

const PROCESSES = 'not @setup and not @generator'

export default defineConfig({
  globalSetup: './lib/global-setup.ts',
  outputDir: './test-results',
  // A process acts out a whole piece of work, so give it room.
  timeout: 10 * MINUTE,
  expect: { timeout: 10_000 },
  fullyParallel: false,
  workers: process.env.CI ? 2 : 4,
  reporter: [['list'], ['html', { outputFolder: 'playwright-report', open: 'never' }]],
  use: {
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
    actionTimeout: 15_000,
  },
  projects: MODELS.flatMap((model) => [
    {
      ...features(`${model}:setup`, model, '@setup'),
      metadata: { model, fresh: true } satisfies ModelMeta,
      timeout: 15 * MINUTE,
      use: desktop,
    },
    {
      ...features(model, model, PROCESSES),
      dependencies: [`${model}:setup`],
      metadata: { model } satisfies ModelMeta,
      use: desktop,
    },
    {
      ...features(`${model}:phone`, model, PROCESSES),
      dependencies: [`${model}:setup`],
      metadata: { model } satisfies ModelMeta,
      use: { ...devices['Pixel 7'] },
    },
    // The same processes with the app in another of its languages. The ones
    // left out set up languages themselves, or a new install, which is in English.
    {
      ...features(`${model}:language`, model, `${PROCESSES} and not @english-only`),
      dependencies: [`${model}:setup`],
      metadata: { model, second: true } satisfies ModelMeta,
      use: desktop,
    },
    {
      ...features(`${model}:generate`, model, '@generator'),
      dependencies: [`${model}:setup`],
      metadata: { model } satisfies ModelMeta,
      timeout: SIZE === 'full' ? 6 * 60 * MINUTE : 25 * MINUTE,
      use: desktop,
    },
  ]),
})
