// Which of the web app's code the tests run, when JS_COVERAGE names a folder.
// Chromium counts every function each page runs; each page's counts for the
// app's own scripts are written to the folder as it closes, and
// scripts/coverage.mjs maps them back to web/src through the build's source
// maps (build the web app with `npm run build:coverage` for those).
import type { Browser, BrowserContext, Page } from '@playwright/test'
import { randomUUID } from 'node:crypto'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

export const JS_COVERAGE = process.env.JS_COVERAGE ?? ''

const watched = new WeakSet<object>()
const written = new WeakSet<Page>()

/** The app's own scripts, not a partner site's or a stand-in's pages. */
const ours = (url: string) => /\/(assets|embed)\/[^?#]+\.js(\?|#|$)/.test(url)

async function watchPage(page: Page) {
  if (watched.has(page)) return
  watched.add(page)
  try {
    await page.coverage.startJSCoverage({ resetOnNavigation: false })
  } catch {
    return // closed already, or not Chromium
  }
  const close = page.close.bind(page)
  page.close = async (options) => { await write(page); return close(options) }
}

async function write(page: Page) {
  if (written.has(page) || page.isClosed()) return
  written.add(page)
  try {
    const entries = (await page.coverage.stopJSCoverage()).filter((entry) => ours(entry.url))
    if (!entries.length) return
    mkdirSync(JS_COVERAGE, { recursive: true })
    writeFileSync(join(JS_COVERAGE, `${randomUUID()}.json`), JSON.stringify(entries))
  } catch {
    // The page went away first: its counts are lost, not wrong.
  }
}

export function watchContext(context: BrowserContext) {
  if (!JS_COVERAGE || watched.has(context)) return
  watched.add(context)
  for (const page of context.pages()) void watchPage(page)
  context.on('page', (page) => void watchPage(page))
  const newPage = context.newPage.bind(context)
  context.newPage = async () => { const page = await newPage(); await watchPage(page); return page }
  const close = context.close.bind(context)
  context.close = async (options) => { await writeAll(context); return close(options) }
}

export async function writeAll(context: BrowserContext) {
  await Promise.all(context.pages().map(write))
}

/** Every context the browser makes from here on is watched too. */
export function watchBrowser(browser: Browser) {
  if (!JS_COVERAGE || watched.has(browser)) return
  watched.add(browser)
  const newContext = browser.newContext.bind(browser)
  browser.newContext = async (options) => { const context = await newContext(options); watchContext(context); return context }
}
