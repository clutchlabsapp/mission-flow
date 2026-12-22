// Mentoring process 12: an admin adds a new coordinator with a password
// that is too long. The app stores passwords in a way that takes 72
// characters at most, and an accented letter counts as two, so both a long
// password and a shorter accented one are refused with the reason, and the
// form keeps what was typed. One of exactly 72 works, and the coordinator
// signs in with it. A reset to one that is too long is refused too, and
// leaves the old password working.
//
// Varies each run: the coordinator, and how far over the limit.
import { expect, test } from '../../../lib/fixtures.ts'
import { ADMIN } from '../../../lib/server.ts'
import { box, landed, open, settled, signIn, signOut } from '../../../lib/ui/basics.ts'

const REASON = 'Password must be 72 characters or fewer'

test('a password that is too long is refused, with the reason', async ({ page, rand }) => {
  const n = rand.int(1000, 9999)
  const person = { name: `Robin Vale ${n}`, email: `robin${n}@mentor.example.org` }
  const over = rand.int(1, 40)
  const start = `Long-pass-${n}-`
  const tooLong = start.padEnd(72 + over, 'x')
  // 37 or more of these are 74 bytes or more, in far fewer than 72 letters.
  const accented = 'é'.repeat(rand.int(37, 60))
  const longest = start.padEnd(72, 'y')
  test.info().annotations.push({ type: 'varies', description: `${over} over the limit; ${accented.length} accented letters` })

  const row = page.locator('tbody tr', { hasText: person.email })
  const create = page.getByRole('button', { name: 'Create user' })

  await test.step(`the admin types a password of ${72 + over} characters, and is told why not`, async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await open(page, '/admin/users')
    await page.getByRole('button', { name: 'New User' }).click()
    await box(page, 'Email').fill(person.email)
    await box(page, 'Name').fill(person.name)
    await box(page, 'Profile').selectOption({ label: 'Recruitment' })
    await box(page, 'Password').fill(tooLong)
    await create.click()
    await expect(page.locator('.alert-danger')).toContainText(REASON)
    await expect(box(page, 'Email'), 'the form keeps what was typed').toHaveValue(person.email)
    await expect(row, 'nobody was added').toHaveCount(0)
    await settled(page)
  })

  await test.step(`${accented.length} accented letters are too long as well`, async () => {
    await box(page, 'Password').fill(accented)
    const refused = page.waitForResponse((r) => r.request().method() === 'POST' && r.url().endsWith('/admin/users'))
    await create.click()
    expect((await refused).status()).toBe(400)
    await expect(page.locator('.alert-danger')).toContainText(REASON)
    await expect(row).toHaveCount(0)
  })

  await test.step('exactly 72 characters is fine', async () => {
    await box(page, 'Password').fill(longest)
    await create.click()
    await expect(row).toBeVisible()
    await expect(page.locator('.alert-danger')).toHaveCount(0)
  })

  await test.step('resetting it to one that is too long is refused', async () => {
    page.once('dialog', (dialog) => dialog.accept(tooLong))
    await row.getByRole('button', { name: 'Reset password' }).click()
    await expect(page.locator('.alert-danger')).toContainText(REASON)
    await signOut(page)
  })

  await test.step('the coordinator signs in with all 72', async () => {
    await signIn(page, person.email, longest)
    await signOut(page)
  })

  await test.step('the admin turns the account off again', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await open(page, '/admin/users')
    const active = page.getByLabel(`${person.name} is active`)
    await active.click()
    await landed(page, () => expect(active).not.toBeChecked())
    await signOut(page)
  })
})
