// Arts center process 15: every screen the app has, read in English and
// then in the run's second language. The admin offers that language, picks
// it for themself, and goes everywhere. Each screen must open without an
// error, pass the accessibility checks, fit a phone, and, in the second
// language, leave none of the app's own words in English. The list of
// screens comes from the app itself, so a new screen fails this test until
// it is added here.
//
// It runs on a server of its own, as it changes what the admin reads.
//
// Varies each run: the second language.
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import type { Page } from '@playwright/test'
import { english } from '../../../../web/src/i18n/en.ts'
import { languageRow, openLanguages } from '../../../lib/admin/languages.ts'
import { expect, testAlone } from '../../../lib/fixtures.ts'
import { NAMES, SECOND, wordsOf } from '../../../lib/language.ts'
import { someone } from '../../../lib/people.ts'
import { ADMIN, ROOT } from '../../../lib/server.ts'
import { open, saveWith, signIn } from '../../../lib/ui/basics.ts'
import { newRecord } from '../../../lib/ui/records.ts'

const test = testAlone('every-screen')

/** Screens this server has no way to show, and the test that opens each. */
const ELSEWHERE: Record<string, string> = {
  '/welcome': 'youth-mentoring/processes/first-sign-in.spec.ts',
  '/admin/computer': 'youth-mentoring/processes/first-sign-in.spec.ts',
  '/p/:plugin/:screen': 'youth-mentoring/processes/plugin-screen.spec.ts',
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

test('every screen opens in English and in a second language', async ({ page, rand }) => {
  test.setTimeout(20 * 60_000)
  test.info().annotations.push({ type: 'varies', description: NAMES[SECOND] })
  const words = await wordsOf(SECOND)
  const addresses: Record<string, string> = {}
  const own = new Set<string>()

  await test.step('the admin offers the language and finds one of everything', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await openLanguages(page)
    await languageRow(page, NAMES[SECOND]).getByLabel('People may choose it', { exact: true }).check()
    await saveWith(page, 'Save')
    const who = someone(rand)
    const person = await newRecord(page, 'person', { 'First Name': who.first, 'Last Name': who.last, Email: `${who.last.replace(/\W/g, '').toLowerCase()}@example.org` })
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
    }
    // What the organization named itself stays as it wrote it.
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
  })

  // The person reads these as a name, so only names count, not every word.
  function names(value: unknown): void {
    if (!value || typeof value !== 'object') return
    for (const [key, one] of Object.entries(value)) {
      if (typeof one === 'string' && NAMED.has(key)) own.add(one)
      else names(one)
    }
  }

  const visit = async (check: (route: string) => Promise<void>) => {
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

  await test.step('every screen, in English', () => visit(async () => {
    await expect(page.locator('html')).toHaveAttribute('lang', 'en')
  }))

  await test.step('every screen, in the second language', async () => {
    await open(page, '/account')
    await page.locator('#account-language').selectOption(SECOND)
    await page.getByRole('button', { name: 'Save details' }).click()
    await expect(page.locator('html')).toHaveAttribute('lang', SECOND)

    // English phrases that read differently in this language.
    const translated = new Set(Object.values(words))
    const leftovers = new Set(Object.entries(english)
      .filter(([key, text]) => words[key] && words[key] !== text && /[a-z]{2}/.test(text) && !text.includes('{'))
      .map(([, text]) => text.trim()).filter((text) => !translated.has(text) && !own.has(text)))
    await visit(async (route) => {
      await expect(page.locator('html')).toHaveAttribute('lang', SECOND)
      // The Translations screens show the English beside each word.
      if (route.startsWith('/admin/translations')) return
      // Setup's overview lists the database's tables, `records` among them.
      const table = (text: string) => route === '/admin' && text === 'records'
      expect.soft((await pieces(page)).filter((text) => leftovers.has(text) && !table(text)), `${route} has none of the app’s words in English`).toEqual([])
    })
  })
})
