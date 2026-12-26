// Sentences about this plugin: its trackers, the pages it makes, and the
// people who open them on another website.
import { readFileSync } from 'node:fs'
import { createServer } from 'node:http'
import type { AddressInfo } from 'node:net'
import { type Locator, type Page, expect } from '@playwright/test'
import { type DataTable, createBdd } from 'playwright-bdd'
import { test as base } from '../harness/fixtures.ts'
import { PLUGIN } from '../harness/plugin.ts'

/** A website that isn't MissionFlow, with the pages put on it. */
interface Website { url: string; pages: Map<string, string>; latest: string }

/** Whoever has the page open, and everything MissionFlow sends them. */
interface Visitor { page?: Page; sent: string }

/** The address of the tracker last made, on its own record page. */
interface Tracker { address: string }

export const test = base.extend<{ website: Website; visitor: Visitor; tracker: Tracker }>({
  website: async ({}, use) => {
    const site: Website = { url: '', pages: new Map(), latest: '' }
    const server = createServer((request, response) => {
      const page = site.pages.get(request.url!.slice(1))
      response.writeHead(page ? 200 : 404, { 'Content-Type': 'text/html' }).end(page)
    })
    await new Promise<void>((ready) => server.listen(0, '127.0.0.1', ready))
    site.url = `http://127.0.0.1:${(server.address() as AddressInfo).port}`
    await use(site)
    server.closeAllConnections()
    server.close()
  },
  visitor: async ({}, use) => {
    const visitor: Visitor = { sent: '' }
    await use(visitor)
    await visitor.page?.context().close()
  },
  tracker: async ({}, use) => use({ address: '' }),
})

const { Given, When, Then } = createBdd(test)

const isRecord = /\/o\/\w+\/[0-9a-f-]{36}$/i
const save = (page: Page) => page.locator('.page-header').getByRole('button', { name: 'Save' }).click()
const field = (page: Page, label: string) =>
  page.locator('form.record-form .field', { has: page.locator('label', { hasText: new RegExp(`^\\s*${label}(\\s*[*?])*\\s*$`) }) })

async function open(page: Page, address: string) {
  await page.goto(address)
  await page.waitForLoadState('networkidle')
}

Given('the plugin\'s endpoint {string} is turned on', async ({ page }, title: string) => {
  await open(page, '/admin/plugins')
  await page.locator('tbody tr', { hasText: PLUGIN.name }).first().getByRole('button', { name: 'Endpoints' }).click()
  const endpoint = page.locator('.endpoint', { hasText: title })
  await endpoint.getByRole('button', { name: 'Turn on' }).click()
  await expect(endpoint.getByRole('button', { name: 'Turn off' })).toBeVisible()
})

// ---------- MissionFlow's own records ----------

When('I create the initiative {string}', async ({ page }, name: string) => {
  await open(page, '/o/initiative/new')
  await field(page, 'Name').locator('input').fill(name)
  await save(page)
  await expect(page).toHaveURL(isRecord)
})

When('I create a task for every one of these:', async ({ page }, table: DataTable) => {
  for (const values of table.hashes()) {
    await open(page, '/o/task/new')
    for (const [label, value] of Object.entries(values)) {
      if (!value) continue
      const box = field(page, label)
      if (label === 'Initiative') {
        await box.locator('input').first().pressSequentially(value)
        await box.locator('.lookup-results > div', { hasText: value }).first().click()
      } else if (label === 'Status' || label === 'Priority') await box.locator('select').selectOption({ label: value })
      else await box.locator('input, textarea').first().fill(value)
    }
    await save(page)
    await expect(page).toHaveURL(isRecord)
  }
})

async function openInitiative(page: Page, name: string) {
  await open(page, '/o/initiative')
  await page.getByRole('main').getByRole('link', { name, exact: true }).click()
  await expect(page.getByRole('heading', { name })).toBeVisible()
}

When('I try to delete the initiative {string}', async ({ page }, name: string) => {
  await openInitiative(page, name)
  page.once('dialog', (dialog) => dialog.accept())
  const answer = page.waitForResponse((r) => r.request().method() === 'DELETE')
  await page.locator('.page-header').getByRole('button', { name: 'Delete' }).click()
  await answer
})

Then('the initiative {string} is still there', ({ page }, name: string) => openInitiative(page, name))

// ---------- trackers ----------

/** Changes the tracker last made. */
async function edit(page: Page, tracker: Tracker, change: () => Promise<void>) {
  if (new RegExp(`/o/${PLUGIN.id}__tracker/[0-9a-f-]{36}$`, 'i').test(page.url())) tracker.address = page.url()
  await open(page, `${tracker.address}/edit`)
  await change()
  await save(page)
  await expect(page).toHaveURL(tracker.address)
}

When('I give the tracker this MissionFlow\'s address', ({ page, tracker, baseURL }) =>
  edit(page, tracker, () => field(page, 'MissionFlow address').locator('input').fill(baseURL!)))

When('I select {string} on the tracker', ({ page, tracker }, label: string) =>
  edit(page, tracker, () => field(page, label).locator('input[type=checkbox]').check()))

When('I deselect {string} on the tracker', ({ page, tracker }, label: string) =>
  edit(page, tracker, () => field(page, label).locator('input[type=checkbox]').uncheck()))

When('I choose the layout {string} on the tracker', ({ page, tracker }, layout: string) =>
  edit(page, tracker, async () => { await field(page, 'Layout').locator('select').selectOption({ label: layout }) }))

When('I start a tracker {string} with these statuses:', async ({ page }, title: string, table: DataTable) => {
  await open(page, `/o/${PLUGIN.id}__tracker/new`)
  await field(page, 'Title').locator('input').fill(title)
  await field(page, 'Statuses to show').locator('textarea').fill(table.raw().map(([line]) => line).join('\n'))
  await save(page)
})

Then('the field {string} says {string}', ({ page }, label: string, error: string) =>
  expect(field(page, label).getByText(error)).toBeVisible())

/** Reads it in the form, since the record page repeats it in its history. */
Then('the tracker\'s {string} is {string}', async ({ page }, label: string, value: string) => {
  await expect(page).toHaveURL(isRecord)
  await open(page, `${page.url()}/edit`)
  await expect(field(page, label).locator('input')).toHaveValue(value)
})

/** Makes the page on the plugin's screen, downloads it from the tracker's
 *  files, and puts it on the website, as an administrator would. */
When('I put the tracker\'s page on another website', async ({ page, tracker, website }) => {
  if (isRecord.test(page.url())) tracker.address = page.url()
  const title = await page.locator('.page-header h1, .page-header h2').first().innerText()
  await open(page, `/p/${PLUGIN.id}/pages`)
  await page.getByLabel('Tracker', { exact: true }).selectOption({ label: title })
  await page.getByRole('button', { name: 'Make the page' }).click()
  await expect(page.getByText('The page is ready.')).toBeVisible()
  await page.getByRole('link', { name: `Open ${title}` }).click()
  const [download] = await Promise.all([page.waitForEvent('download'), page.getByRole('link', { name: /\.html$/ }).click()])
  website.latest = download.suggestedFilename()
  website.pages.set(website.latest, readFileSync(await download.path(), 'utf8'))
})

// ---------- visitors ----------

/** Each visitor is someone new: no account, and nothing kept from before. */
async function visit(visitor: Visitor, page: Page, website: Website, name: string) {
  await visitor.page?.context().close()
  visitor.page = await (await page.context().browser()!.newContext()).newPage()
  const answered = visitor.page.waitForResponse((r) => r.url().includes(`/api/plugins/${PLUGIN.id}/`))
  await visitor.page.goto(`${website.url}/${name}`)
  // Asked again, because a browser drops an answer its page doesn't read.
  const again = await visitor.page.request.get((await answered).url())
  visitor.sent = website.pages.get(name)! + await again.text()
  await expect(visitor.page.getByText('Loading…')).toBeHidden()
}

When('a visitor opens the page', ({ page, visitor, website }) => visit(visitor, page, website, website.latest))

When('a visitor opens the page {string}', ({ page, visitor, website }, name: string) => visit(visitor, page, website, name))

Then('the visitor sees {string}', ({ visitor }, text: string) => expect(visitor.page!.getByText(text, { exact: true })).toBeVisible())

/** The whole page: these headings and cards and no others, in this order. */
Then('the visitor\'s page shows:', async ({ visitor }, table: DataTable) => {
  const [headings, ...rows] = table.raw()
  const sections = visitor.page!.locator('main section')
  await expect(sections).toHaveCount(headings.length)
  for (const [i, heading] of headings.entries()) {
    const names = rows.map((cells) => cells[i]).filter(Boolean)
    await expect(sections.nth(i).locator('h2')).toHaveText(`${heading}${names.length}`)
    await expect(sections.nth(i).locator('h3')).toHaveText(names)
  }
})

const card = (page: Page, task: string): Locator => page.locator('main li', { has: page.getByRole('heading', { name: task, exact: true }) })

Then('the visitor\'s card {string} says {string}', ({ visitor }, task: string, text: string) =>
  expect(card(visitor.page!, task)).toContainText(new RegExp(text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&').replace(/: /g, ':\\s*'))))

/** Not on the page, and not in anything behind it either. */
Then('the visitor\'s browser was never sent {string}', ({ visitor }, text: string) => {
  expect(visitor.sent).not.toContain(text)
})
