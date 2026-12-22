// A MissionFlow form on another organization's website (lib/partner-site.ts).
import type { Browser, Page } from '@playwright/test'
import type { DataTable } from 'playwright-bdd'
import { languageRow, openLanguages } from '../../lib/admin/languages.ts'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { NAMES, SECOND } from '../../lib/language.ts'
import { PARTNER_BUTTON, type PartnerSite } from '../../lib/partner-site.ts'
import { checkA11y } from '../../lib/ui/accessibility.ts'
import { fitsTheScreen, saveWith } from '../../lib/ui/basics.ts'
import { entry } from '../../lib/ui/entries.ts'
import { fill } from '../../lib/ui/records.ts'

/** Visits a page on the partner's site, on a device of the visitor's own.
 *  Not lib/ui/visitor.ts: the address header it sends is one a real browser
 *  never adds, so the browser would refuse it across sites. */
async function visit(browser: Browser, page: Page, partner: PartnerSite, path: string, work: (tab: Page) => Promise<void>, locale?: string) {
  const device = await browser.newContext({ baseURL: partner.url, viewport: page.viewportSize(), locale })
  const tab = await device.newPage()
  const errors: string[] = []
  tab.on('pageerror', (e) => errors.push(e.message))
  await tab.goto(path)
  await expect(form(tab)).toBeVisible()
  await fitsTheScreen(tab)
  await work(tab)
  await checkA11y(tab, false)
  expect(new URL(tab.url()).origin, 'they never leave the site').toBe(partner.url)
  expect(errors).toEqual([])
  await device.close()
}

const form = (tab: Page) => tab.locator('.mf-embed form')
const send = (tab: Page) => form(tab).locator('button[type=submit]')
const buttonColour = (tab: Page) => send(tab).evaluate((b) => getComputedStyle(b).backgroundColor)

/** Copies the code from the form's own Setup page, which is open. */
When("I add its code to the partner's page {string}, in {string}", async ({ page, partner }, path: string, look: string) => {
  await page.locator('.embed-looks label', { hasText: look }).locator('input').check()
  const code = await page.getByLabel('Code to put the form on another site').inputValue()
  expect(code).toContain(new URL(page.url()).origin)
  expect(code.includes('data-style="page"'), 'the code says whose look it takes').toBe(look.startsWith('The site'))
  partner.paste(path, code)
})

When(/^I open the languages and let people choose (?:"([^"]+)"|the run's second language)$/, async ({ page }, name?: string) => {
  await openLanguages(page)
  await languageRow(page, name ?? NAMES[SECOND]).getByLabel('People may choose it', { exact: true }).check()
  await saveWith(page, 'Save')
})

Then("the form on the partner's page {string} keeps its own colours", async ({ browser, page, partner }, path: string) => {
  await visit(browser, page, partner, path, async (tab) => expect(await buttonColour(tab)).not.toBe(PARTNER_BUTTON))
})

Then("the form on the partner's page {string} takes the partner's colours", async ({ browser, page, partner }, path: string) => {
  await visit(browser, page, partner, path, async (tab) => expect(await buttonColour(tab)).toBe(PARTNER_BUTTON))
})

Then("the form on the partner's page {string} points out missing answers, and sends nothing", async ({ browser, page, partner }, path: string) => {
  await visit(browser, page, partner, path, async (tab) => {
    await send(tab).click()
    await expect(form(tab).locator('[aria-invalid=true], .is-invalid, .field-error, .alert-danger').first()).toBeVisible()
    await expect(tab.locator('.mf-embed .thanks')).toHaveCount(0)
  })
})

When("I fill in the form on the partner's page {string}:", async ({ browser, page, partner, notes }, path: string, table: DataTable) => {
  await visit(browser, page, partner, path, async (tab) => {
    await fill(tab, form(tab), notes.values(table))
    await send(tab).click()
    await expect(tab.locator('.mf-embed .thanks')).toBeVisible()
  })
})

/** The partner's page keeps its own language, and only the words the
 *  visitor reads are fetched. */
Then("a visitor who reads Spanish is told what they missed in Spanish on the partner's page {string}", async ({ browser, page, partner }, path: string) => {
  const device = await browser.newContext({ baseURL: partner.url, viewport: page.viewportSize(), locale: 'es-MX' })
  const tab = await device.newPage()
  const words: string[] = []
  tab.on('request', (r) => { if (r.url().includes('/embed/words/')) words.push(new URL(r.url()).pathname.split('/').pop()!) })
  await tab.goto(path)
  await send(tab).click()
  await expect(tab.locator('.mf-embed')).toContainText('Revisa las respuestas')
  await expect(tab.locator('.mf-embed')).toHaveAttribute('lang', 'es')
  await expect(tab.locator('html')).toHaveAttribute('lang', 'en')
  expect(words.sort()).toEqual(['es.json', 'server.json'])
  await checkA11y(tab, false)
  await device.close()
})

Then(/^there (?:is|are) (\d+) entr(?:y|ies)$/, async ({ page }, count: string) => {
  await expect(page.locator('tbody tr')).toHaveCount(Number(count))
})

Then(/^there (?:is|are) (\d+) entr(?:y|ies) with "([^"]+)" and "([^"]+)"$/, async ({ page, notes }, count: string, one: string, other: string) => {
  await expect(entry(page, notes.text(one), notes.text(other))).toHaveCount(Number(count))
})
