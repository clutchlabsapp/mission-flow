// Arts center process 3: a grant from application to final report. The
// development director tracks a grant through every deadline, so no report
// is ever late.
//
// Varies each run: the amount, a grant that is declined, a restricted
// grant tied to one program, and a payment split in two.
import { expect, test } from '../../../lib/fixtures.ts'
import { isoDate, signIn, signOut } from '../../../lib/ui/basics.ts'
import { editRecord, newRecord, shown } from '../../../lib/ui/records.ts'
import { openView } from '../../../lib/ui/views.ts'
import { PASSWORD } from '../spec.ts'

const DEVELOPMENT = 'tomas@arts.example.org'
const day = (offset: number) => isoDate(new Date(Date.now() + offset * 86_400_000))
const money = (n: number) => `$${n.toLocaleString('en-US', { minimumFractionDigits: 2 })}`

test('a grant from application to final report', async ({ page, rand }) => {
  const f = rand.faker
  const funder = `${f.person.lastName()} ${rand.pick(['Family Foundation', 'Arts Fund', 'Community Trust', 'Foundation'])} ${rand.int(10, 99)}`
  const grant = `${rand.pick(['Youth ceramics', 'Teaching artists', 'Free family days', 'Gallery lights', 'Scholarships'])} ${rand.int(2027, 2030)} – ${funder}`
  const asked = rand.skewed(5, 100) * 1000
  const declined = rand.chance(1 / 3)
  const restricted = !declined && rand.chance(0.4)
  const split = !declined && rand.chance(0.3)
  const awarded = Math.round(asked * rand.pick([1, 1, 0.8, 0.5]))
  const reportIn = rand.int(20, 55)
  test.info().annotations.push({ type: 'varies', description: `asked ${money(asked)}, ${declined ? 'declined' : `awarded ${money(awarded)}${restricted ? ', restricted' : ''}${split ? ', paid in two' : ''}`}` })

  await signIn(page, DEVELOPMENT, PASSWORD)

  let grantId = ''
  await test.step('the director adds the funder and the grant as a prospect', async () => {
    await newRecord(page, 'group', { Name: funder, Type: 'Foundation', Website: `https://${funder.toLowerCase().replace(/[^a-z0-9]+/g, '')}.example.org` })
    grantId = await newRecord(page, 'grant', {
      'Grant name': grant, Funder: { find: funder }, Stage: 'Prospect',
      'Amount asked': asked, 'Application deadline': day(rand.int(10, 40)),
    })
  })

  await test.step('applies, then hears back', async () => {
    await editRecord(page, 'grant', grantId, { Stage: 'Applied' })
    expect(await shown(page, 'Stage')).toBe('Applied')
    if (declined) {
      await editRecord(page, 'grant', grantId, { Stage: 'Declined' })
      return
    }
    let program: Record<string, { find: string }> = {}
    if (restricted) {
      const name = `${grant.split(' – ')[0]} program`
      await newRecord(page, 'initiative', { Name: name, Type: 'Grant Cycle', Status: 'Active', 'Start Date': day(0), 'End Date': day(365) })
      program = { Program: { find: name } }
    }
    await editRecord(page, 'grant', grantId, {
      Stage: 'Awarded', 'Amount awarded': awarded, 'Report due': day(reportIn),
      ...(restricted ? { Restriction: 'Spend on the program only' } : {}), ...program,
    })
    expect(await shown(page, 'Amount awarded')).toContain(money(awarded))
  })

  if (declined) {
    await test.step('the declined grant stays in the pipeline, not in reports due', async () => {
      await openView(page, 'Grant pipeline by stage')
      await expect(page.getByRole('link', { name: grant })).toBeVisible()
      await openView(page, 'Grant reports due in the next 60 days')
      await expect(page.getByRole('link', { name: grant })).toHaveCount(0)
    })
    await signOut(page)
    return
  }

  await test.step(`records the payment${split ? ' in two parts' : ''}`, async () => {
    const parts = split ? [Math.round(awarded / 2), awarded - Math.round(awarded / 2)] : [awarded]
    for (const [i, amount] of parts.entries()) {
      await newRecord(page, 'transaction', {
        Direction: 'Incoming', Amount: amount, Stage: i === 0 ? 'Received' : 'Committed', Date: day(i * 180),
        Method: 'Bank Transfer', Group: { find: funder }, 'Revenue source': 'Grants',
        Restriction: restricted ? 'Program Restricted' : 'Unrestricted',
      })
    }
  })

  await test.step('adds a reminder 30 days before the report is due', async () => {
    await newRecord(page, 'task', {
      Subject: `Write the report for ${grant}`, Status: 'Open', Priority: 'High',
      'Due Date': day(Math.max(0, reportIn - 30)), Group: { find: funder },
    })
  })

  await test.step('sees the grant in reports due and finishes the report', async () => {
    await openView(page, 'Grant reports due in the next 60 days')
    await expect(page.getByRole('link', { name: grant })).toBeVisible()
    await page.goto('/o/task')
    await page.getByRole('link', { name: `Write the report for ${grant}` }).click()
    await page.waitForURL(/\/o\/task\/[0-9A-Fa-f-]{36}$/)
    const taskId = page.url().split('/').pop()!
    await editRecord(page, 'task', taskId, { Status: 'Done' })
    expect(await shown(page, 'Status')).toBe('Done')
  })
  await signOut(page)
})
