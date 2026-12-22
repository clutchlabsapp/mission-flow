// Mentoring process 8: an admin changes the referral form. The program
// wants to know how soon a young person needs a mentor, so the admin adds a
// question. The next referral answers it and program staff read the
// answer. The question then comes off again, and the form asks what it did
// before.
//
// The question is optional and comes off at the end, so tests that share
// this database can still send the form.
//
// Varies each run: the young person, and how soon.
import { expect, test } from '../../../lib/fixtures.ts'
import { ADMIN } from '../../../lib/server.ts'
import { fromMenu, landed, open, settled, signIn, signOut } from '../../../lib/ui/basics.ts'
import { someone } from '../../../lib/people.ts'
import { openEntry } from '../../../lib/ui/pdf.ts'
import { entry, openEntries } from '../../../lib/ui/entries.ts'
import { sendForm } from '../../../lib/ui/records.ts'
import { visitor } from '../../../lib/ui/visitor.ts'
import { PASSWORD, youthMentoring } from '../spec.ts'
import { MANAGER } from '../work.ts'

const FORM = youthMentoring.forms!.find((f) => f.slug === 'refer')!
const QUESTION = 'How soon do they need a mentor?'
const CHOICES = ['This week', 'This month', 'No hurry']

test('an admin changes the referral form', async ({ page, browser, baseURL, rand }) => {
  const youth = someone(rand)
  const guardian = someone(rand, youth.last)
  const soon = rand.pick(CHOICES)
  test.info().annotations.push({ type: 'varies', description: `${youth.full}, ${soon.toLowerCase()}` })

  const questions = page.locator('.question')
  const editForm = async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await fromMenu(page, 'Forms')
    await page.getByRole('main').getByRole('link', { name: FORM.name, exact: true }).click()
    await expect(page.getByRole('heading', { level: 1, name: FORM.name })).toBeVisible()
    await expect(questions.first()).toBeVisible()
    await settled(page)
  }
  const save = async () => {
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await landed(page, () => expect(page.locator('.alert-success', { hasText: 'Saved.' })).toBeVisible())
  }

  await test.step('the admin adds a question to the referral form', async () => {
    await editForm()
    await expect(questions).toHaveCount(FORM.questions.length)
    await page.getByRole('button', { name: 'Add a question' }).first().click()
    const added = questions.last()
    await added.locator('input[id$="-label"]').first().fill(QUESTION)
    await added.locator('select[id$="-type"]').first().selectOption({ label: 'Pick one' })
    const choices = added.locator('input[id$="-choices"]').first()
    await choices.fill(CHOICES.join(', '))
    await choices.blur()
    await settled(page)
    await save()
    await signOut(page)
  })

  await test.step('a counselor refers a young person and answers it', async () => {
    const device = await visitor(browser, baseURL, rand)
    await sendForm(await device.newPage(), FORM.slug, {
      "Young person's first name": youth.first, "Young person's last name": youth.last, Grade: rand.int(3, 11),
      "Guardian's first name": guardian.first, "Guardian's last name": guardian.last, "Guardian's phone": '(312) 555-0142',
      'Why are you referring them?': 'Would enjoy time with an adult who shares their interests.',
      [QUESTION]: soon,
    })
    await device.close()
  })

  await test.step('the program manager reads the answer', async () => {
    await signIn(page, MANAGER, PASSWORD)
    await openEntries(page, FORM.name)
    await openEntry(entry(page, youth.first, youth.last).first())
    const answer = page.locator('dl.answers dt', { hasText: QUESTION }).locator('xpath=following-sibling::dd[1]')
    await expect(answer).toHaveText(soon)
    await settled(page)
    await signOut(page)
  })

  await test.step('the admin takes the question off again', async () => {
    await editForm()
    await expect(questions).toHaveCount(FORM.questions.length + 1)
    await questions.last().getByRole('button', { name: 'Remove', exact: true }).last().click()
    await expect(questions).toHaveCount(FORM.questions.length)
    await save()
    await signOut(page)
    await open(page, `/f/${FORM.slug}`)
    await expect(page.getByText('Why are you referring them?')).toBeVisible()
    await expect(page.getByText(QUESTION)).toHaveCount(0)
  })
})
