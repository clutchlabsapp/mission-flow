// Small steps every person takes: signing in and out, finding a labelled
// box on a screen, and waiting for a save to land.
import { type Dialog, type Locator, type Page, expect } from '@playwright/test'
import { checkA11y } from './accessibility.ts'
import { code, saveKey } from '../phone.ts'
import { complete, labels } from '../language.ts'

/** The `.field` block whose own label starts with `label`, or with
 *  `exact` is just `label` (with its * and ? marks), so "Mentor" is not
 *  "Mentor application". Setup screens put a label and its box side by
 *  side in one of these, as record pages do. */
export function fieldBlock(scope: Page | Locator, label: string, exact = false): Locator {
  const page = 'page' in scope ? scope.page() : scope
  const all = (text: string) => `^\\s*${text}(\\s*[*?])*\\s*$`
  const pattern = [exact ? all(escapeRegex(label)) : `^\\s*${escapeRegex(label)}(\\s|\\*|$)`, ...labels(label).map(all)].join('|')
  return scope.locator('.field').filter({ has: page.locator('xpath=./label').filter({ hasText: complete(new RegExp(pattern)) }) })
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

/** Signs in. A profile that requires two-step sign-in asks for a code
 *  from the person's phone, or, the first time, to set the phone up: they
 *  type the setup key into it, then the code it shows, and save their
 *  recovery codes. */
export async function signIn(page: Page, email: string, password: string) {
  await page.goto('/login')
  // The page is checked once it has drawn, not while it is still loading.
  await expect(page.locator('input[type=email]')).toBeVisible()
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
  await checkA11y(page)
  await page.locator('input[type=email]').fill(email)
  await page.locator('input[type=password]').fill(password)
  await page.locator('form button').click()
  const origin = new URL(page.url()).origin
  const setUp = page.getByRole('heading', { name: 'Set up two-step sign-in' })
  const askCode = page.getByLabel('Code from your authenticator app')
  await expect(setUp.or(askCode).or(page.locator('main.content'))).toBeVisible()
  if (await setUp.isVisible()) {
    saveKey(origin, email, (await page.getByLabel('Your setup key').innerText()).trim())
    await page.getByLabel(/Type the 6-digit code/).fill(await code(origin, email))
    await page.getByRole('button', { name: 'Turn on' }).click()
    await page.getByLabel('I have saved my recovery codes').check()
    await page.getByRole('button', { name: 'Done' }).click()
  } else if (await askCode.isVisible()) {
    await askCode.fill(await code(origin, email))
    await page.getByRole('button', { name: 'Sign in' }).click()
  }
  await page.waitForURL((url) => url.pathname === '/')
}

export async function signOut(page: Page) {
  // Done for the day: a form left with unsaved changes asks whether to
  // leave without saving, and they do.
  const leave = (dialog: Dialog) => dialog.accept()
  page.on('dialog', leave)
  try {
    await page.getByRole('button', { name: 'Sign out' }).click()
    await page.waitForURL((url) => url.pathname === '/login')
  } finally {
    page.off('dialog', leave)
  }
}

/** Opens a screen, waits for it to fill in, and checks it against WCAG. A
 *  person waits for a screen to finish loading before typing; text typed
 *  sooner can be wiped. */
export async function open(page: Page, url: string) {
  await page.goto(url)
  await page.waitForLoadState('networkidle')
  await fitsTheScreen(page)
  await checkA11y(page)
}

/** Follows a link in the menu, which a phone keeps behind a button. */
export async function fromMenu(page: Page, link: string) {
  if ((page.viewportSize()?.width ?? 1280) <= 600) await page.getByRole('button', { name: 'Menu', exact: true }).click()
  const to = page.locator('nav.sidebar').getByRole('link', { name: link, exact: true })
  const address = await to.getAttribute('href')
  await to.click()
  await page.waitForURL((url) => url.pathname === address)
  await settled(page)
}

/** Waits for a screen reached by a click to fill in, then checks it as
 *  `open` does. */
export async function settled(page: Page) {
  await page.waitForLoadState('networkidle')
  await expect(page.getByRole('heading', { level: 1 }).first()).toBeVisible()
  await fitsTheScreen(page)
  await checkA11y(page)
}

/** On a phone, a screen must not scroll sideways. */
export async function fitsTheScreen(page: Page) {
  const width = page.viewportSize()?.width ?? 1280
  if (width > 600) return
  const wide = await page.evaluate(() => document.documentElement.scrollWidth)
  if (wide <= width + 1) return
  // The outermost pieces that reach past the edge and aren't inside a box
  // that scrolls or clips them, to say what to fix.
  const past = await page.evaluate((edge) => {
    // A box placed absolutely is clipped only by what holds it: its nearest
    // positioned ancestor and those above.
    const contained = (el: Element) => {
      const from = getComputedStyle(el).position === 'absolute' ? (el as HTMLElement).offsetParent : el.parentElement
      for (let up = from; up && up !== document.body; up = up.parentElement) {
        if (getComputedStyle(up).overflowX !== 'visible') return true
      }
      return false
    }
    return [...document.querySelectorAll('body *')]
      .filter((el) => el.getBoundingClientRect().right > edge + 1 && !contained(el))
      .filter((el, _, all) => !all.includes(el.parentElement!))
      .slice(0, 5).map((el) => `${el.tagName.toLowerCase()}.${[...el.classList].join('.')} (${Math.round(el.getBoundingClientRect().right)}px)`)
  }, width)
  expect(wide, `${page.url()} scrolls sideways on a phone, past the edge: ${past.join(', ')}`).toBeLessThanOrEqual(width + 1)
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

/** The moment offset days after from (before it when negative). */
export function daysFrom(offset: number, from = new Date()): Date {
  return new Date(from.getTime() + offset * 86_400_000)
}

/** Today, or a day from it, as the yyyy-mm-dd a date box takes. */
export function isoDate(date: Date): string {
  return date.toISOString().slice(0, 10)
}
