import { defineConfig, devices } from '@playwright/test'
import { defineBddConfig } from 'playwright-bdd'

export default defineConfig({
  testDir: defineBddConfig({ features: 'features/*.feature', steps: ['steps/*.ts', 'harness/fixtures.ts'] }),
  globalSetup: './harness/build-image.ts',
  fullyParallel: true,
  timeout: 90_000,
  expect: { timeout: 10_000 },
  forbidOnly: !!process.env.CI,
  reporter: [['list'], ['html', { open: 'never' }]],
  use: {
    ...devices['Desktop Chrome'],
    viewport: { width: 1280, height: 900 },
    actionTimeout: 15_000,
    navigationTimeout: 15_000,
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
})
