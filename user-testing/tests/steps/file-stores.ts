// Records' files kept in a store outside the database, through fake
// storage plugins and a pretend storage service (lib/storage-stand-in.ts).
import { readFileSync } from 'node:fs'
import type { Page } from '@playwright/test'
import { createBdd } from 'playwright-bdd'
import { storageTest, expect } from '../../lib/fixtures.ts'
import { ADMIN } from '../../lib/server.ts'
import { type Kind, KINDS, pluginName } from '../../lib/storage-plugins.ts'
import { type Failure, KEYS } from '../../lib/storage-stand-in.ts'
import { card, open, settled } from '../../lib/ui/basics.ts'
import { keepFilesIn, saveStorageKeys, turnOnStorage } from '../../lib/ui/file-store.ts'
import { turnOnTwoStep } from '../../lib/ui/square.ts'

const { Given, When, Then } = createBdd(storageTest)

const kindOf = (said: string): Kind => {
  if (!KINDS.includes(said as Kind)) throw new Error(`There is no ${said} file store: it is one of ${KINDS.join(', ')}`)
  return said as Kind
}

const files = (page: Page) => card(page, /^\s*Files/)
const file = (page: Page, name: string) => files(page).locator('tbody tr', { hasText: name })

/** The keys an admin types for each kind. The JWT key is pasted into a
 *  one-line box, as people paste it. */
function keysFor(kind: Kind, privateKey: string): Record<string, string> {
  return kind === 'jwt' ? { ...KEYS.jwt, privateKey } : { ...KEYS[kind] }
}

Given('a new copy of MissionFlow with pretend file stores', async ({ own: _ }) => {})

When('I connect the {word} file store', async ({ page, storage }, said: string) => {
  const kind = kindOf(said)
  await turnOnTwoStep(page, ADMIN.email, ADMIN.password)
  expect(await saveStorageKeys(page, ADMIN.email, ADMIN.password, kind, keysFor(kind, storage.privateKey))).toContain('Connected to')
  await turnOnStorage(page, kind)
})

When('I try to connect the {word} file store with the wrong keys', async ({ page, notes, storage }, said: string) => {
  const kind = kindOf(said)
  await turnOnTwoStep(page, ADMIN.email, ADMIN.password)
  const wrong = Object.fromEntries(Object.entries(keysFor(kind, storage.privateKey)).map(([k, v]) =>
    [k, k === 'privateKey' ? 'not a private key' : k.match(/token|password|secret/i) ? `${v}-wrong` : v]))
  notes.keep('said', await saveStorageKeys(page, ADMIN.email, ADMIN.password, kind, wrong))
})

Then('Setup said {string}', ({ notes }, words: string) => {
  expect(notes.text('{said}')).toContain(words)
})

When('I keep files in the {word} file store', ({ page }, said: string) => keepFilesIn(page, pluginName(kindOf(said))))
When('I keep files in the {word} file store, encrypted', ({ page }, said: string) => keepFilesIn(page, pluginName(kindOf(said)), true))
When('I keep files in the database', ({ page }) => keepFilesIn(page, 'Database'))

When('the pretend file store starts to {word}', ({ storage }, failure: string) => storage.fail(failure as Failure))
When('the pretend file store works again', ({ storage }) => storage.fail(null))

When('I attach {string}, saying {string}', async ({ page, notes }, name: string, text: string) => {
  await files(page).getByLabel('Choose a file to attach').setInputFiles({ name: notes.text(name), mimeType: 'text/plain', buffer: Buffer.from(notes.text(text)) })
})

Then('{string} is listed in the files', async ({ page, notes }, name: string) => {
  await expect(file(page, notes.text(name))).toBeVisible()
  await settled(page)
})

/** The file's own link, fetched with this person's sign-in. */
async function download(page: Page, name: string) {
  const href = await file(page, name).getByRole('link').first().getAttribute('href')
  return page.request.get(new URL(href!, page.url()).href)
}

Then('{string} downloads, saying {string}', async ({ page, notes }, name: string, text: string) => {
  const response = await download(page, notes.text(name))
  expect(response.status()).toBe(200)
  expect(await response.text()).toBe(notes.text(text))
})

Then('{string} doesn\'t download, because {string}', async ({ page, notes }, name: string, why: string) => {
  const response = await download(page, notes.text(name))
  expect(response.ok()).toBe(false)
  expect(await response.text()).toContain(why)
})

Then('the {word} file store holds {int} file(s)', ({ storage }, said: string, count: number) => {
  const kind = kindOf(said)
  expect([...storage.files.keys()].filter((key) => key.startsWith(`${kind}/`))).toHaveLength(count)
})

Then('the {word} file store holds only files it can\'t read, not {string}', ({ storage, notes }, said: string, text: string) => {
  const kind = kindOf(said)
  const held = [...storage.files].filter(([key]) => key.startsWith(`${kind}/`)).map(([, data]) => data.toString('latin1'))
  expect(held.length).toBeGreaterThan(0)
  for (const data of held) expect(data).not.toContain(notes.text(text))
})

Then('the {word} file store took every request with the right keys', ({ storage }, said: string) => {
  const kind = kindOf(said)
  expect(storage.accepted.filter((r) => r.startsWith(`${kind} `)).map((r) => r.split(' ')[1]))
    .toEqual(expect.arrayContaining(['GET', 'PUT']))
})

Then('no key is in the server\'s log or the plugin\'s log for the {word} file store', async ({ page, own, storage }, said: string) => {
  const log = readFileSync(`${own.dbFile}.log`, 'utf8')
  await open(page, '/admin/plugins')
  const row = page.locator('tbody tr').filter({ hasText: pluginName(kindOf(said)) }).first()
  await row.getByRole('button', { name: 'Log', exact: true }).click()
  await settled(page)
  const shown = await page.locator('main').innerText()
  for (const secret of storage.secrets) {
    expect(log, 'the server log').not.toContain(secret)
    expect(shown, 'the plugin log').not.toContain(secret)
  }
})

When('I try to attach {string}, saying {string}', async ({ page, notes }, name: string, text: string) => {
  await files(page).getByLabel('Choose a file to attach').setInputFiles({ name: notes.text(name), mimeType: 'text/plain', buffer: Buffer.from(notes.text(text)) })
  await expect(page.locator('.alert-danger, .error').first()).toBeVisible({ timeout: 20_000 })
})

When('I try to remove the file {string}', async ({ page, notes }, said: string) => {
  page.once('dialog', (dialog) => dialog.accept())
  await file(page, notes.text(said)).getByRole('button', { name: 'Remove' }).click()
  await expect(page.locator('.alert-danger, .error').first()).toBeVisible({ timeout: 20_000 })
})

When('I try to turn off the {word} file store\'s plugin', async ({ page, notes }, said: string) => {
  await open(page, '/admin/plugins')
  const row = page.locator('tbody tr').filter({ hasText: pluginName(kindOf(said)) }).first()
  await row.getByRole('button', { name: 'Turn off' }).click()
  const said_ = page.locator('.alert-danger').first()
  await expect(said_).toBeVisible()
  notes.keep('said', (await said_.innerText()).trim())
})

Then('the Setup overview warns the file store isn\'t working', async ({ page }) => {
  await open(page, '/admin')
  await expect(page.locator('.file-store .alert-danger')).toContainText('has not been working since')
})

Then('the {word} file store can\'t be picked yet', async ({ page }, said: string) => {
  await open(page, '/admin')
  await expect(page.locator('#file-store option', { hasText: pluginName(kindOf(said)) })).toBeDisabled()
})
