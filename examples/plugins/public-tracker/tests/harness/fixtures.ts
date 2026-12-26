// Gives every scenario a MissionFlow of its own, new and with the plugin
// installed, so scenarios can't affect each other and can run at once.
import { execFileSync } from 'node:child_process'
import { expect } from '@playwright/test'
import { test as base, createBdd } from 'playwright-bdd'
import { TEST_IMAGE } from './plugin.ts'

const docker = (...args: string[]) => execFileSync('docker', args, { encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'] }).trim()

export const test = base.extend<{ browserErrors: void }>({
  baseURL: async ({}, use, info) => {
    // Docker picks a free port on this machine.
    const container = docker('run', '--detach', '--publish', '127.0.0.1::8080', TEST_IMAGE)
    try {
      const url = `http://${docker('port', container, '8080').split('\n')[0]}`
      await expect(async () => expect((await fetch(`${url}/health`)).ok).toBe(true)).toPass({ timeout: 30_000 })
      await use(url)
    } finally {
      if (info.status !== info.expectedStatus) {
        await info.attach('MissionFlow log', { body: execFileSync('sh', ['-c', `docker logs ${container} 2>&1`]) })
      }
      docker('rm', '--force', '--volumes', container)
    }
  },

  // Fails a scenario when a page throws an error, even if it looks right.
  browserErrors: [async ({ page }, use) => {
    const errors: string[] = []
    page.on('pageerror', (e) => errors.push(e.message))
    await use()
    expect(errors, 'errors in the browser').toEqual([])
  }, { auto: true }],
})

export const { Given, When, Then } = createBdd(test)
