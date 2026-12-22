// A member of the public, on their own device: a browser with no sign-in
// and an internet address of its own, so the form's per-address limits
// count each visitor separately, as they would in real life.
import type { Browser, BrowserContext } from '@playwright/test'
import type { Rand } from '../random.ts'

export async function visitor(browser: Browser, baseURL: string | undefined, rand: Rand): Promise<BrowserContext> {
  const address = `203.0.113.${rand.int(1, 254)}`
  return browser.newContext({ baseURL, extraHTTPHeaders: { 'X-Forwarded-For': address } })
}
