// Food bank process 10: an admin checks the background jobs. They run the
// clean-up by hand and see that it ran, move it to a quiet hour, pause it
// for the day of a big delivery, then put it back on its own schedule.
//
// Only the clean-up is touched: the other jobs send email and count
// roll-ups that other tests wait for.
//
// Varies each run: the day and time the clean-up moves to.
import { expect, test } from '../../../lib/fixtures.ts'
import { ADMIN } from '../../../lib/server.ts'
import { fromMenu, landed, open, settled, signIn, signOut } from '../../../lib/ui/basics.ts'

const JOB = 'Clean up'
const DAYS = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday']

test('an admin checks the nightly jobs', async ({ page, rand }) => {
  const day = rand.int(0, 6)
  const at = `0${rand.int(1, 5)}:${rand.pick(['05', '20', '45'])}`
  const weekly = rand.chance(0.5)
  const newSchedule = weekly ? `${DAYS[day]}s at ${at}` : `Daily at ${at}`
  test.info().annotations.push({ type: 'varies', description: newSchedule })

  const row = page.locator('tbody tr').filter({ hasText: JOB }).first()
  const column = (n: number) => row.locator('td').nth(n)
  const says = (text: string) => landed(page, () => expect(page.locator('.alert', { hasText: text })).toBeVisible())

  await test.step('the admin looks over the jobs', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await fromMenu(page, 'Scheduled jobs')
    for (const job of ['Send email', 'Recount roll-ups', 'Nightly roll-up recount', JOB]) {
      await expect(page.locator('tbody tr', { hasText: job }).first()).toBeVisible()
    }
    await expect(column(1)).toHaveText(/Every hour/)
    await expect(page.locator('#time-zone')).not.toHaveValue('')
    await expect(page.locator('tbody .badge', { hasText: 'failed' }), 'no job has failed').toHaveCount(0)
  })

  await test.step('they run the clean-up now, and it finishes', async () => {
    await row.getByRole('button', { name: 'Run now' }).click()
    await says(`${JOB} will run in a moment.`)
    await expect(async () => {
      await open(page, '/admin/jobs')
      await expect(column(2)).toContainText('Took', { timeout: 1_000 })
    }).toPass({ timeout: 30_000 })
  })

  await test.step(`they move it to ${newSchedule}`, async () => {
    await row.getByRole('button', { name: 'Schedule' }).click()
    await page.getByLabel('How often').selectOption(weekly ? 'weekly' : 'daily')
    if (weekly) await page.getByLabel('Day', { exact: true }).selectOption(String(day))
    await page.getByLabel('Time', { exact: true }).fill(at)
    await settled(page)
    await page.locator('.schedule-editor').getByRole('button', { name: 'Save', exact: true }).click()
    await says(`${JOB}'s schedule is saved.`)
    await open(page, '/admin/jobs')
    await expect(column(1)).toContainText(newSchedule)
    await expect(column(1)).toContainText('Changed from every hour')
  })

  await test.step('they pause it, then set it going again', async () => {
    await row.getByRole('button', { name: 'Pause' }).click()
    await says(`${JOB} is paused.`)
    await open(page, '/admin/jobs')
    await expect(column(3)).toHaveText('paused')
    await row.getByRole('button', { name: 'Resume' }).click()
    await says('is running on its schedule again')
    await expect(column(3)).not.toHaveText('paused')
  })

  await test.step('they put it back on its own schedule', async () => {
    await row.getByRole('button', { name: 'Schedule' }).click()
    await page.getByRole('button', { name: 'Use its own schedule' }).click()
    await says('is back on its own schedule')
    await open(page, '/admin/jobs')
    await expect(column(1)).toHaveText(/^\s*Every hour\s*$/)
    await signOut(page)
  })
})
