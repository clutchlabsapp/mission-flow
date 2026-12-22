// Mentoring process 13: staff talk about a volunteer on their record. The
// program manager comments on one person and mentions another by typing @
// and picking them, attaches a photo and a note, and opens the photo. The
// comment shows on the other person's page too. A match support
// specialist, who may read people but not change them, sees both, follows
// the mention and answers, but can't attach or remove a file, or delete
// somebody else's comment. Then the manager deletes theirs.
//
// Varies each run: the two people, and what is said.
import { crc32, deflateSync } from 'node:zlib'
import { expect, test } from '../../../lib/fixtures.ts'
import { someone } from '../../../lib/people.ts'
import { card, open, settled, signIn, signOut } from '../../../lib/ui/basics.ts'
import { newRecord } from '../../../lib/ui/records.ts'
import { PASSWORD } from '../spec.ts'
import { MANAGER, SPECIALISTS } from '../work.ts'
import { worded } from '../../../lib/language.ts'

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

test('staff comment on a person and attach files', async ({ page, rand }) => {
  const n = rand.int(1000, 9999)
  const volunteer = { ...someone(rand), last: `Marlow${n}` }
  const reference = { ...someone(rand), last: `Quill${n}` }
  const said = rand.pick(['Spoke today, very keen', 'Left a message this morning', 'Met at the open house'])
  const reply = `Thanks, I will follow up (${n})`
  const photo = `badge-${n}.png`
  const note = `call-notes-${n}.txt`
  const [first] = SPECIALISTS
  test.info().annotations.push({ type: 'varies', description: `${volunteer.first} ${volunteer.last}, mentioning ${reference.first} ${reference.last}` })

  const comments = card(page, /^\s*Comments/)
  const files = card(page, /^\s*Files/)
  const comment = (text: string) => comments.locator('.comment', { hasText: text })
  const file = (name: string) => files.locator('tbody tr', { hasText: name })
  const write = comments.locator('textarea')
  let volunteerId = ''
  let referenceId = ''

  await test.step('the manager comments on a volunteer, mentioning someone else', async () => {
    await signIn(page, MANAGER, PASSWORD)
    referenceId = await newRecord(page, 'person', { 'First Name': reference.first, 'Last Name': reference.last, Type: 'Other', 'Do Not Contact': true })
    volunteerId = await newRecord(page, 'person', { 'First Name': volunteer.first, 'Last Name': volunteer.last, Type: 'Volunteer', 'Do Not Contact': true })
    await expect(comments).toContainText('No comments yet.')
    await write.pressSequentially(`${said}. Knows @${reference.last}`, { delay: 20 })
    await comments.locator('.lookup-results > div', { hasText: reference.last }).first().click()
    await comments.getByRole('button', { name: 'Post' }).click()
    await expect(comment(said).getByRole('link', { name: new RegExp(`@.*${reference.last}`) })).toBeVisible()
    await expect(comment(said).locator('.comment-meta')).toContainText('Nadia Brooks')
    await expect(write, 'the box is empty again').toHaveValue('')
  })

  await test.step('they attach a photo and a note, and open the photo', async () => {
    await files.getByLabel('Choose a file to attach').setInputFiles([
      { name: photo, mimeType: 'image/png', buffer: picture() },
      { name: note, mimeType: 'text/plain', buffer: Buffer.from(`Called about ${volunteer.last}.\n`) },
    ])
    await expect(file(photo)).toBeVisible()
    await expect(file(note)).toBeVisible()
    await expect(file(photo).locator(`td${worded('data-label', 'By')}`)).toHaveText('Nadia Brooks')
    await settled(page)
    await file(photo).getByRole('link').click()
    const viewer = page.getByRole('dialog', { name: photo })
    const drawn = viewer.locator('.lightbox-body img')
    await expect(drawn).toBeVisible()
    await expect.poll(() => drawn.evaluate((img) => (img as HTMLImageElement).naturalWidth), { message: 'the photo is drawn' }).toBe(40)
    const saving = page.waitForEvent('download')
    await viewer.getByRole('link', { name: 'Download' }).click()
    expect((await saving).suggestedFilename()).toBe(photo)
    await viewer.getByRole('button', { name: 'Close' }).click()
    await expect(viewer).toHaveCount(0)
  })

  await test.step('the comment shows on the page of the person it mentions', async () => {
    await comment(said).getByRole('link', { name: new RegExp(`@.*${reference.last}`) }).click()
    await page.waitForURL((url) => url.pathname === `/o/person/${referenceId}`)
    await expect(comment(said)).toContainText('mentioned this on')
    await settled(page)
    await comment(said).locator('.comment-meta').getByRole('link').click()
    await page.waitForURL((url) => url.pathname === `/o/person/${volunteerId}`)
    await signOut(page)
  })

  await test.step(`${first.name}, who may only read people, sees both and answers`, async () => {
    await signIn(page, first.email, PASSWORD)
    await open(page, `/o/person/${volunteerId}`)
    await expect(comment(said)).toBeVisible()
    await expect(comment(said).getByRole('button', { name: 'Delete' }), 'not theirs to delete').toHaveCount(0)
    await expect(file(photo)).toBeVisible()
    await expect(files.getByRole('button', { name: 'Remove' }), 'no removing files').toHaveCount(0)
    await expect(files.getByLabel('Choose a file to attach'), 'no adding files').toHaveCount(0)
    await write.fill(reply)
    await comments.getByRole('button', { name: 'Post' }).click()
    await expect(comment(reply).getByRole('button', { name: 'Delete' })).toBeVisible()
    await signOut(page)
  })

  await test.step('the manager deletes their comment and the files', async () => {
    await signIn(page, MANAGER, PASSWORD)
    await open(page, `/o/person/${volunteerId}`)
    page.on('dialog', (dialog) => dialog.accept())
    await comment(said).getByRole('button', { name: 'Delete' }).click()
    await expect(comment(said)).toHaveCount(0)
    for (const name of [photo, note]) {
      await file(name).getByRole('button', { name: 'Remove' }).click()
      await expect(file(name)).toHaveCount(0)
    }
    await open(page, `/o/person/${volunteerId}`)
    await expect(comment(reply), 'the answer stays').toBeVisible()
    await expect(comment(said)).toHaveCount(0)
    await expect(files.locator('tbody tr')).toHaveCount(0)
  })
})
