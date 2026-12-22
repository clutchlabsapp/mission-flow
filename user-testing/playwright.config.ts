import { defineConfig, devices } from '@playwright/test'
import type { ModelMeta } from './lib/fixtures.ts'

/** The models, built in this order. Each has a setup project, which an
 *  admin runs through the screens on an empty database and saves as a
 *  snapshot, then its process tests and its generator, which start from it. */
const MODELS = ['arts-center', 'food-bank', 'youth-mentoring']

const desktop = { ...devices['Desktop Chrome'], viewport: { width: 1280, height: 900 } }

export default defineConfig({
  testDir: './models',
  globalSetup: './lib/global-setup.ts',
  outputDir: './test-results',
  // A process acts out a whole piece of work, so give it room.
  timeout: 5 * 60_000,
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
      name: `${model}:setup`,
      testMatch: `${model}/setup.spec.ts`,
      metadata: { model, fresh: true } satisfies ModelMeta,
      use: desktop,
    },
    {
      name: model,
      testMatch: `${model}/processes/*.spec.ts`,
      dependencies: [`${model}:setup`],
      metadata: { model } satisfies ModelMeta,
      use: desktop,
    },
    {
      name: `${model}:phone`,
      testMatch: `${model}/processes/*.spec.ts`,
      dependencies: [`${model}:setup`],
      metadata: { model } satisfies ModelMeta,
      use: { ...devices['Pixel 7'] },
    },
    // The same processes with the app in another of its languages. The four
    // left out set up languages themselves, or a new install, which is in English.
    {
      name: `${model}:language`,
      testMatch: `${model}/processes/*.spec.ts`,
      testIgnore: ['**/new-language.spec.ts', '**/form-on-another-site.spec.ts', '**/every-screen.spec.ts', '**/first-sign-in.spec.ts'],
      dependencies: [`${model}:setup`],
      metadata: { model, second: true } satisfies ModelMeta,
      use: desktop,
    },
    {
      name: `${model}:generate`,
      testMatch: `${model}/generate.spec.ts`,
      dependencies: [`${model}:setup`],
      metadata: { model } satisfies ModelMeta,
      use: desktop,
    },
  ]),
})
