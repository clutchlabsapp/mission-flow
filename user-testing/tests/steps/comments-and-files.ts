// Comments on a record, and the files attached to it.
import type { Page } from '@playwright/test'
import { crc32, deflateSync } from 'node:zlib'
import { Then, When } from '../../lib/bdd.ts'
import { expect } from '../../lib/fixtures.ts'
import { worded } from '../../lib/language.ts'
import { card, settled } from '../../lib/ui/basics.ts'

/** A small plain-coloured PNG. */
function picture(): Buffer {
  const chunk = (type: string, data: Buffer) => {
    const body = Buffer.concat([Buffer.from(type), data])
    const size = Buffer.alloc(4), sum = Buffer.alloc(4)
    size.writeUInt32BE(data.length)
    sum.writeUInt32BE(crc32(body))
    return Buffer.concat([size, body, sum])
  }
  const side = 40
  const header = Buffer.alloc(13)
  header.writeUInt32BE(side, 0)
  header.writeUInt32BE(side, 4)
  header.set([8, 2], 8)
  const row = Buffer.concat([Buffer.from([0]), Buffer.alloc(side * 3, 0x80)])
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]), chunk('IHDR', header),
    chunk('IDAT', deflateSync(Buffer.concat(Array.from({ length: side }, () => row)))), chunk('IEND', Buffer.alloc(0)),
  ])
}

const comments = (page: Page) => card(page, /^\s*Comments/)
const comment = (page: Page, text: string) => comments(page).locator('.comment', { hasText: text })
const files = (page: Page) => card(page, /^\s*Files/)
const file = (page: Page, name: string) => files(page).locator('tbody tr', { hasText: name })
const mention = (page: Page, text: string, last: string) => comment(page, text).getByRole('link', { name: new RegExp(`@.*${last}`) })

async function post(page: Page) {
  await comments(page).getByRole('button', { name: 'Post' }).click()
  await expect(comments(page).locator('textarea'), 'the box is empty again').toHaveValue('')
}

When('I enter the comment {string}', async ({ page, notes }, text: string) => {
  await comments(page).locator('textarea').fill(notes.text(text))
  await post(page)
})

When('I enter the comment {string} and mention {someone}', async ({ page, notes }, text: string, name: string) => {
  const { last } = notes.person(name)
  await comments(page).locator('textarea').pressSequentially(`${notes.text(text)} @${last}`, { delay: 20 })
  await comments(page).locator('.lookup-results > div', { hasText: last }).first().click()
  await post(page)
})

Then('the comment {string} is by {string} and links to {someone}', async ({ page, notes }, text: string, by: string, name: string) => {
  await expect(mention(page, text, notes.person(name).last)).toBeVisible()
  await expect(comment(page, text).locator('.comment-meta')).toContainText(by)
})

When('I click the mention of {someone} in the comment {string}', ({ page, notes }, name: string, text: string) =>
  mention(page, text, notes.person(name).last).click())

/** On the page of the person it mentions, with a link back. */
Then('the comment {string} says it {string} the page of {someone}', async ({ page, notes }, text: string, words: string, name: string) => {
  await expect(comment(page, text)).toContainText(words)
  await settled(page)
  await comment(page, text).locator('.comment-meta').getByRole('link').click()
  await expect(page.getByRole('heading', { level: 1, name: notes.person(name).full })).toBeVisible()
})

Then(/^I (can|can't) delete the comment "([^"]+)"$/, async ({ page, notes }, can: string, text: string) => {
  await expect(comment(page, notes.text(text)).getByRole('button', { name: 'Delete' })).toHaveCount(can === 'can' ? 1 : 0)
})

When('I remove the comment {string}', async ({ page }, text: string) => {
  page.once('dialog', (dialog) => dialog.accept())
  await comment(page, text).getByRole('button', { name: 'Delete' }).click()
  await expect(comment(page, text)).toHaveCount(0)
})

// ---------- files ----------

When('I add a photo, {string}, and a note, {string}, to the files', async ({ page, notes }, photo: string, note: string) => {
  await files(page).getByLabel('Choose a file to attach').setInputFiles([
    { name: notes.text(photo), mimeType: 'image/png', buffer: picture() },
    { name: notes.text(note), mimeType: 'text/plain', buffer: Buffer.from('Called today.\n') },
  ])
})

When('I attach {string}, saying {string}', async ({ page, notes }, name: string, text: string) => {
  await files(page).getByLabel('Choose a file to attach').setInputFiles({ name: notes.text(name), mimeType: 'text/plain', buffer: Buffer.from(notes.text(text)) })
})

Then('{string} is listed in the files', async ({ page, notes }, name: string) => {
  await expect(file(page, notes.text(name))).toBeVisible()
  await settled(page)
})

Then('the files list {string} and {string}, by {string}', async ({ page, notes }, one: string, other: string, by: string) => {
  for (const name of [one, other]) {
    await expect(file(page, notes.text(name)).locator(`td${worded('data-label', 'By')}`)).toHaveText(by)
  }
  await settled(page)
})

Then('the photo {string} opens in the viewer and downloads', async ({ page, notes }, said: string) => {
  const name = notes.text(said)
  await file(page, name).getByRole('link').click()
  const viewer = page.getByRole('dialog', { name })
  const drawn = viewer.locator('.lightbox-body img')
  await expect(drawn).toBeVisible()
  await expect.poll(() => drawn.evaluate((img) => (img as HTMLImageElement).naturalWidth), { message: 'the photo is drawn' }).toBe(40)
  const saving = page.waitForEvent('download')
  await viewer.getByRole('link', { name: 'Download' }).click()
  expect((await saving).suggestedFilename()).toBe(name)
  await viewer.getByRole('button', { name: 'Close' }).click()
  await expect(viewer).toHaveCount(0)
})

Then("the files list {string} but can't be added to or removed", async ({ page, notes }, name: string) => {
  await expect(file(page, notes.text(name))).toBeVisible()
  await expect(files(page).getByRole('button', { name: 'Remove' })).toHaveCount(0)
  await expect(files(page).getByLabel('Choose a file to attach')).toHaveCount(0)
})

When('I remove the file {string}', async ({ page, notes }, said: string) => {
  const name = notes.text(said)
  page.once('dialog', (dialog) => dialog.accept())
  await file(page, name).getByRole('button', { name: 'Remove' }).click()
  await expect(file(page, name)).toHaveCount(0)
})

Then('there are no files', ({ page }) => expect(files(page).locator('tbody tr')).toHaveCount(0))
