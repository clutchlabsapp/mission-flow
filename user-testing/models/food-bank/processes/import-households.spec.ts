// Food bank process 8: last year's households come in from a spreadsheet.
// The admin imports the contacts, then the households. Each household gives
// its contact by id, from the address of the person's record (the app takes
// a group by name, but not a person), and the church that referred it by
// name. A pick-list answer goes in as its stored value. One line misspells the church: a check says so and saves nothing,
// the admin corrects the file, and the import goes in. The audit log keeps
// a record of it, and intake finds the families in their list.
//
// Varies each run: the families, and which line has the mistake.
import { expect, test } from '../../../lib/fixtures.ts'
import { ADMIN } from '../../../lib/server.ts'
import { apiNameFrom, fromMenu, isoDate, landed, open, settled, signIn, signOut } from '../../../lib/ui/basics.ts'
import { newRecord, shown } from '../../../lib/ui/records.ts'
import { PASSWORD } from '../spec.ts'
import { type Household, INTAKE, aHousehold } from '../work.ts'

const csv = (rows: (string | number)[][]) =>
  Buffer.from(rows.map((r) => r.map((v) => `"${String(v).replaceAll('"', '""')}"`).join(',')).join('\r\n'))

test('last year’s households are imported', async ({ page, rand }) => {
  // Surnames no other test's people have, so searches find only these.
  const tag = rand.int(1000, 9999)
  const families: Household[] = Array.from({ length: rand.int(2, 4) }, (_, i) => {
    const h = aHousehold(rand)
    const last = `${h.last}-${tag}${i}`
    return { ...h, last, full: `${h.first} ${last}`, name: `${h.first} ${last} household`, email: `family${tag}${i}@example.com` }
  })
  const church = `St. Brigid ${tag}`
  const ids: string[] = []
  const wrong = rand.int(0, families.length - 1)
  const eligible = isoDate(new Date(Date.now() - rand.int(200, 500) * 86_400_000))
  test.info().annotations.push({ type: 'varies', description: `${families.length} families; the mistake is on line ${wrong + 2}` })

  /** Picks the object and file, and waits for the columns to be read. */
  const load = async (object: string, name: string, rows: (string | number)[][]) => {
    await page.locator('#import-object').selectOption({ label: object })
    await page.locator('#import-file').setInputFiles({ name, mimeType: 'text/csv', buffer: csv(rows) })
    await expect(page.getByText(`${rows.length - 1} rows to import`)).toBeVisible()
    await expect(page.getByText(`${rows[0].length} of ${rows[0].length} columns mapped`)).toBeVisible()
  }
  const run = async (button: 'Check' | 'Import', says: string) => {
    await page.getByRole('main').getByRole('button', { name: button, exact: true }).click()
    await expect(page.locator('.alert').filter({ hasText: says })).toBeVisible()
    await settled(page)
  }
  const households = (referrer: (i: number) => string) => [
    ['Household name', 'Primary contact', 'Adults', 'Children', 'Seniors', 'Zip code', 'Income band', 'Eligibility date', 'Referred by'],
    ...families.map((h, i) => [h.name, ids[i], h.adults, h.children, h.seniors, h.zip, apiNameFrom(h.income), eligible, referrer(i)]),
  ]

  await test.step('the admin adds the church and imports the contacts', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await newRecord(page, 'group', { Name: church, Type: 'Congregation' })
    await fromMenu(page, 'Import')
    await load('People', 'contacts.csv', [
      ['First Name', 'Last Name', 'Email'], ...families.map((h) => [h.first, h.last, h.email]),
    ])
    await run('Import', `Imported: ${families.length} created.`)
  })

  await test.step('they note each contact’s id for the households file', async () => {
    for (const h of families) {
      await open(page, '/o/person')
      await page.getByRole('main').getByPlaceholder('Search…').fill(h.last)
      await expect(page.getByText('1 record', { exact: true })).toBeVisible()
      await page.getByRole('main').locator('tbody').getByRole('link').first().click()
      await page.waitForURL(/\/o\/person\/[0-9A-Fa-f-]{36}$/)
      ids.push(page.url().split('/').pop()!)
    }
  })

  await test.step('a check of the households finds the misspelt church, and saves nothing', async () => {
    await open(page, '/admin/import')
    await load('Households', 'households-2025.csv', households((i) => (i === wrong ? `St. Bridget ${tag}` : church)))
    await run('Check', `${families.length - 1} created, 1 failed`)
    const problem = page.locator('table', { hasText: 'What stopped it' }).locator('tbody tr')
    await expect(problem).toHaveCount(1)
    await expect(problem.locator('td').first()).toHaveText(String(wrong + 2))
    await expect(problem).toContainText(`St. Bridget ${tag}`)
  })

  await test.step('the admin corrects the file, checks it again, and imports it', async () => {
    await open(page, '/admin/import')
    await load('Households', 'households-2025.csv', households(() => church))
    await run('Check', `nothing was saved: ${families.length} created.`)
    await run('Import', `Imported: ${families.length} created.`)
  })

  await test.step('the audit log has the import, by whom and from which file', async () => {
    await fromMenu(page, 'Audit Log')
    await landed(page, () => expect(page.locator('tbody tr').first()).toBeVisible())
    const line = page.locator('tbody tr', { hasText: 'households-2025.csv' })
    await expect(line, 'one line: the checks are not imports').toHaveCount(1)
    await expect(line).toContainText(ADMIN.email)
    await page.locator('#audit-action').selectOption('auth')
    await expect(line).toHaveCount(0)
    await expect(page.locator('tbody tr', { hasText: 'Signed in' }).first()).toBeVisible()
    await settled(page)
    await signOut(page)
  })

  await test.step('intake finds the families in the Households list', async () => {
    await signIn(page, INTAKE, PASSWORD)
    await fromMenu(page, 'Households')
    await expect(page).toHaveURL(/\/o\/household$/)
    await page.getByRole('main').getByPlaceholder('Search…').fill(`-${tag}`)
    await expect(page.getByText(new RegExp(`^${families.length} records?$`))).toBeVisible()
    for (const h of families) await expect(page.locator('tbody tr', { hasText: h.name })).toHaveCount(1)
    await settled(page)
    const h = families[wrong]
    await page.getByRole('main').getByRole('link', { name: h.name }).first().click()
    await expect(page.getByRole('heading', { level: 1, name: h.name })).toBeVisible()
    await settled(page)
    expect(await shown(page, 'Primary contact')).toContain(h.full)
    expect(await shown(page, 'Referred by')).toContain(church)
    expect(Number(await shown(page, 'Size'))).toBe(h.adults + h.children + h.seniors)
    expect(await shown(page, 'Eligibility date')).toContain(eligible)
    await signOut(page)
  })
})
