// Small steps every person takes: signing in and out, finding a labelled
// box on a screen, and waiting for a save to land.
import { type Locator, type Page, expect } from '@playwright/test'

/** The `.field` block whose own label starts with `label`, or with
 *  `exact` is just `label` (with its * and ? marks), so "Mentor" is not
 *  "Mentor application". Setup screens put a label and its box side by
 *  side in one of these, as record pages do. */
export function fieldBlock(scope: Page | Locator, label: string, exact = false): Locator {
  const page = 'page' in scope ? scope.page() : scope
  const pattern = exact ? `^\\s*${escapeRegex(label)}(\\s*[*?])*\\s*$` : `^\\s*${escapeRegex(label)}(\\s|\\*|$)`
  return scope.locator('.field').filter({ has: page.locator('xpath=./label').filter({ hasText: new RegExp(pattern) }) })
}

/** The text box, list or paragraph box in a labelled `.field`. */
export function box(scope: Page | Locator, label: string): Locator {
  return fieldBlock(scope, label).locator('input:not([type=checkbox]), select, textarea').first()
}

/** The tick box in a labelled `.field`. */
export function tick(scope: Page | Locator, label: string): Locator {
  return fieldBlock(scope, label).locator('input[type=checkbox]').first()
}

/** A card on a setup screen, by its section title. */
export function card(page: Page, title: string | RegExp): Locator {
  return page.locator('.card').filter({ has: page.locator('.section-title', { hasText: title }) })
}

export async function signIn(page: Page, email: string, password: string) {
  await page.goto('/login')
  await page.locator('input[type=email]').fill(email)
  await page.locator('input[type=password]').fill(password)
  await page.locator('form button').click()
  await page.waitForURL((url) => url.pathname === '/')
}

export async function signOut(page: Page) {
  await page.getByRole('button', { name: 'Sign out' }).click()
  await page.waitForURL((url) => url.pathname === '/login')
}

/** Opens a screen and waits for it to finish loading. A person waits for
 *  a screen to fill in before typing; text typed sooner can be wiped. */
export async function open(page: Page, url: string) {
  await page.goto(url)
  await page.waitForLoadState('networkidle')
  await fitsTheScreen(page)
}

/** On a phone, a screen must not scroll sideways. */
export async function fitsTheScreen(page: Page) {
  const width = page.viewportSize()?.width ?? 1280
  if (width > 600) return
  const wide = await page.evaluate(() => document.documentElement.scrollWidth)
  expect(wide, `${page.url()} scrolls sideways on a phone`).toBeLessThanOrEqual(width + 1)
}

/** Waits for a save to land (`done`), failing with the screen's own error
 *  message if one shows first. */
export async function landed(page: Page, done: () => Promise<unknown>) {
  const failed = page.locator('.alert-danger').first().waitFor({ timeout: 0 })
    .then(async () => { throw new Error(`The screen said: ${await page.locator('.alert-danger').first().innerText()}`) })
  failed.catch(() => {})
  await Promise.race([done(), failed])
}

/** Clicks a button that saves, and waits for the alert that says it did. */
export async function saveWith(page: Page, button: string | RegExp, done: string | RegExp = /Saved/) {
  await page.getByRole('button', { name: button }).first().click()
  await landed(page, () => expect(page.locator('.alert, [role=status]').filter({ hasText: done }).first()).toBeVisible())
}

/** A value's name made from its label, as the app does for API names. */
/** Text as a pattern that matches only itself, brackets and all. */
export const escapeRegex = (text: string) => text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')

export function apiNameFrom(label: string): string {
  const words = label.normalize('NFKD').replace(/[^A-Za-z0-9 ]+/g, ' ').trim().split(/\s+/)
  return words.map((w, i) => (i === 0 ? w.toLowerCase() : w[0].toUpperCase() + w.slice(1).toLowerCase())).join('')
}

/** Today, or a day from it, as the yyyy-mm-dd a date box takes. */
export function isoDate(date: Date): string {
  return date.toISOString().slice(0, 10)
}
