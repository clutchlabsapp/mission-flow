// Every screen the app has, read in English and then in the run's second
// language. Each must open without an error, pass the accessibility checks,
// fit a phone, and, in the second language, leave none of the app's own
// words in English. The list comes from the app itself, so a new screen
// fails until it is added here.
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import type { Page } from '@playwright/test'
import { english } from '../../../web/src/i18n/en.ts'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { SECOND, wordsOf } from '../../lib/language.ts'
import type { Notes } from '../../lib/notes.ts'
import { ROOT } from '../../lib/server.ts'
import { escapeRegex, open } from '../../lib/ui/basics.ts'

/** Screens this server has no way to show, and the test that opens each. */
const ELSEWHERE: Record<string, string> = {
  '/welcome': 'youth-mentoring/first-sign-in.feature',
  '/admin/computer': 'youth-mentoring/first-sign-in.feature',
  '/p/:plugin/:screen': 'youth-mentoring/plugin-screen.feature',
}

/** Every screen's address in the app's router, leaving out old addresses
 *  that only lead to another. */
const ROUTES = [...readFileSync(join(ROOT, 'web/src/router.ts'), 'utf8').matchAll(/\{ path: '([^']+)', name:/g)].map((m) => m[1])

/** The first thing listed on a screen whose address starts with `under`. */
async function firstUnder(page: Page, list: string, under: string): Promise<string> {
  await open(page, list)
  const hrefs = await page.locator(`main a[href^="${under}"]`).evaluateAll((all) => all.map((a) => a.getAttribute('href')!))
  const found = hrefs.map((h) => h.slice(under.length).split(/[/?#]/)[0]).find((id) => id && id !== 'new')
  expect(found, `${list} lists something under ${under}`).toBeTruthy()
  return found!
}

/** Everything a screen shows or says to a screen reader, in pieces. Help
 *  pages are the organization's to write, so their text is left out. */
const pieces = (page: Page) => page.evaluate(() => {
  const out = new Set<string>()
  const skip = '.help-content, .help-main, .help-nav, a[href^="/help"], code, script, style'
  const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT)
  while (walk.nextNode()) if (!walk.currentNode.parentElement!.closest(skip)) out.add(walk.currentNode.textContent!.trim().replace(/\s+/g, ' '))
  for (const name of ['aria-label', 'placeholder', 'title', 'alt', 'data-label']) {
    for (const one of document.querySelectorAll(`[${name}]`)) if (!one.closest(skip)) out.add(one.getAttribute(name)!.trim())
  }
  return [...out]
})

const NAMED = new Set(['name', 'label', 'title'])

/** An address for each screen, using the first of each thing there is and
 *  `person` for a record. The record screens are opened a second time for a
 *  relationship, whose pages hold the read-only Other Side. */
async function everyAddress(page: Page, person: string, relationship: string): Promise<Record<string, string>> {
  const addresses: Record<string, string> = {}
  const ids: Record<string, string> = {
    '/o/:object/:id': person, '/o/:object/:id/edit': person,
    '/entries/:id': await firstUnder(page, '/entries', '/entries/'),
    '/admin/sidebars/:id': await firstUnder(page, '/admin/sidebars', '/admin/sidebars/'),
    '/admin/home-pages/:id': await firstUnder(page, '/admin/home-pages', '/admin/home-pages/'),
    '/admin/forms/:id': await firstUnder(page, '/admin/forms', '/admin/forms/'),
  }
  ids['/views/:id'] = ids['/views/:id/edit'] = await firstUnder(page, '/views', '/views/')
  ids['/dashboards/:id'] = ids['/dashboards/:id/edit'] = await firstUnder(page, '/dashboards', '/dashboards/')
  const slug = await firstUnder(page, '/admin/forms', '/f/')
  for (const route of ROUTES) {
    if (route in ELSEWHERE) continue
    addresses[route] = route.replace(':object', 'person').replace(':code', SECOND).replace('/:slug(.*)?', '').replace(':slug', slug)
      .replace(':id', () => { expect(ids, `an address for ${route}`).toHaveProperty([route]); return ids[route] })
    expect(addresses[route], `an address for ${route}`).not.toContain(':')
    if (route.startsWith('/o/:object')) {
      addresses[`${route} (relationship)`] = route.replace(':object', 'relationship').replace(':id', relationship)
    }
  }
  return addresses
}

/** What the organization named itself, which stays as it wrote it. */
async function ownWords(page: Page): Promise<Set<string>> {
  const own = new Set<string>()
  // People read these as a name, so only names count, not every word.
  const names = (value: unknown): void => {
    if (!value || typeof value !== 'object') return
    for (const [key, one] of Object.entries(value)) {
      if (typeof one === 'string' && NAMED.has(key)) own.add(one)
      else names(one)
    }
  }
  const answer = await page.request.get(`/api/admin/translations/${SECOND}`)
  expect(answer.ok()).toBe(true)
  const gather = (value: unknown): void => {
    if (typeof value === 'string') own.add(value)
    else if (value && typeof value === 'object') Object.values(value).forEach(gather)
  }
  gather(await answer.json())
  // So do its people, profiles, pages and languages, by name.
  for (const list of ['admin/users', 'admin/profiles', 'admin/home-pages', 'admin/sidebars', 'admin/languages', 'help']) {
    const got = await page.request.get(`/api/${list}`)
    expect(got.ok(), list).toBe(true)
    names(await got.json())
  }
  const entries = await page.request.get('/api/admin/forms')
  for (const form of await entries.json()) for (const status of form.definition?.statuses ?? []) own.add(status)
  return own
}

async function visitAll(page: Page, addresses: Record<string, string>, check: (route: string) => Promise<void>) {
  for (const [route, address] of Object.entries(addresses)) {
    if (route === '/login') continue // Signing in opened it.
    await open(page, address)
    await expect(page.locator('h1').first(), `${address} has a heading`).toBeVisible()
    // Translations goes on to the first language there is to translate.
    const at = new URL(page.url()).pathname
    expect(address === '/admin/translations' ? at.replace(/\/[a-z]{2}$/, '') : at, `${route} opens`).toBe(address)
    await check(route)
  }
}

/** The relationship the screens open: {relative} as {someone}'s sibling. */
const relationshipOf = (notes: Notes) =>
  notes.idOf('Relationship', `${notes.person('relative').full} as ${notes.person('someone').full}'s Sibling`)!

/** The browser tab names the page: a record by its name, a Setup page by
 *  its own, a public form by its title, and any other by the app's name
 *  alone, so tabs can be told apart. */
async function tabNamesThePage(page: Page, route: string, app: string) {
  const heading = (await page.locator('h1').first().innerText()).trim()
  if (/^\/o\/:object\/:id( \(relationship\))?$/.test(route)) await expect(page, `${route}'s tab`).toHaveTitle(`${heading} · ${app}`)
  // A public form is the organization's own page, named by its title alone.
  else if (route.startsWith('/f/')) await expect(page, `${route}'s tab`).toHaveTitle(heading)
  else if (route.startsWith('/admin')) await expect(page, `${route}'s tab`).toHaveTitle(new RegExp(`^.+ · ${escapeRegex(app)}$`))
  else await expect(page, `${route}'s tab`).toHaveTitle(new RegExp(`^(.+ · )?${escapeRegex(app)}$`))
}

Then('every screen opens in English with no errors, its tab naming it', async ({ page, notes }) => {
  const person = notes.idOf('Person', notes.person('someone').full)!
  // The models keep the app's own name.
  const app = 'MissionFlow'
  await visitAll(page, await everyAddress(page, person, relationshipOf(notes)), async (route) => {
    await expect(page.locator('html')).toHaveAttribute('lang', 'en')
    await tabNamesThePage(page, route, app)
  })
})

When('I choose the second language on my account', async ({ page }) => {
  await open(page, '/account')
  await page.locator('#account-language').selectOption(SECOND)
  await page.getByRole('button', { name: 'Save details' }).click()
  await expect(page.locator('html')).toHaveAttribute('lang', SECOND)
})

Then("every screen opens in the second language with none of the app's words in English", async ({ page, notes }) => {
  const person = notes.idOf('Person', notes.person('someone').full)!
  const addresses = await everyAddress(page, person, relationshipOf(notes))
  const own = await ownWords(page)
  const words = await wordsOf(SECOND)
  // English phrases that read differently in this language.
  const translated = new Set(Object.values(words))
  const leftovers = new Set(Object.entries(english)
    .filter(([key, text]) => words[key] && words[key] !== text && /[a-z]{2}/.test(text) && !text.includes('{'))
    .map(([, text]) => text.trim()).filter((text) => !translated.has(text) && !own.has(text)))
  await visitAll(page, addresses, async (route) => {
    await expect(page.locator('html')).toHaveAttribute('lang', SECOND)
    // The Translations screens show the English beside each word.
    if (route.startsWith('/admin/translations')) return
    // Setup's overview lists the database's tables, `records` among them.
    const table = (text: string) => route === '/admin' && text === 'records'
    expect.soft((await pieces(page)).filter((text) => leftovers.has(text) && !table(text)), `${route} has none of the app’s words in English`).toEqual([])
  })
})
