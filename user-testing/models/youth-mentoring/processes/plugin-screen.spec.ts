// Mentoring process 10: an admin turns on a plugin and staff use its
// screen. The plugin is the grants sample from examples/plugins, already
// installed and off, as PayPal and Square come. The admin first types the
// address of a server inside the building, which Mission Flow must refuse.
// Then they turn the sample on, open its screen to program staff only, let
// them read its records, add funders and grants, and narrow the screen to
// one funder. The program manager sees the same grants; a match support
// specialist is turned away.
//
// It runs on a server of its own: a plugin adds objects that the other
// tests don't expect.
//
// Varies each run: the funder, the grants, and which were awarded.
import { join } from 'node:path'
import { expect, test as base, snapshotOf } from '../../../lib/fixtures.ts'
import { ADMIN, ROOT, RUNS, type Running, startMissionFlow } from '../../../lib/server.ts'
import { setAccess } from '../../../lib/admin/people.ts'
import { isoDate, landed, open, saveWith, settled, signIn, signOut } from '../../../lib/ui/basics.ts'
import { newRecord } from '../../../lib/ui/records.ts'
import { PASSWORD } from '../spec.ts'
import { MANAGER, SPECIALISTS } from '../work.ts'

const test = base.extend<{}, { org: Running }>({
  org: [async ({}, use, worker) => {
    const running = await startMissionFlow({
      dbFile: join(RUNS, `plugin-${worker.project.name.replace(/\W+/g, '-')}-${worker.workerIndex}`, 'mission-flow.sqlite'),
      from: snapshotOf('youth-mentoring'),
      plugin: join(ROOT, 'examples/plugins/grants'),
    })
    await use(running)
    await running.stop()
  }, { scope: 'worker' }],
})

const SCREEN = '/p/grants/overview'
const dollars = (n: number) => `$${n.toLocaleString('en-US')}`

test('an admin turns on a plugin and staff use its screen', async ({ page, rand }) => {
  const funder = `${rand.pick(['Lakeside', 'Harbor', 'Prairie'])} Foundation ${rand.int(100, 999)}`
  const other = `Other Fund ${rand.int(100, 999)}`
  const grants = Array.from({ length: rand.int(2, 4) }, (_, i) => ({
    name: `Mentoring grant ${i + 1}`, amount: rand.int(2, 60) * 500, status: rand.pick(['Applied', 'Awarded', 'Declined']),
  }))
  const awarded = grants.filter((g) => g.status === 'Awarded').reduce((sum, g) => sum + g.amount, 0)
  test.info().annotations.push({ type: 'varies', description: `${funder}: ${grants.map((g) => `${g.status} ${g.amount}`).join(', ')}` })

  const plugin = page.locator('tbody tr', { hasText: 'Grant Tracking' }).first()
  const stat = (label: string) => page.locator('.screen-stats .tile', { hasText: label }).locator('.tile-metric')

  await test.step('Mission Flow refuses a plugin from inside the building', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await open(page, '/admin/plugins')
    await expect(plugin.locator('.badge')).toHaveText('Off')
    await page.locator('#plugin-repository-address').fill('https://127.0.0.1/grants')
    await page.getByRole('button', { name: 'Find releases' }).click()
    await expect(page.locator('.alert-danger')).toContainText('not on the public internet')
    await settled(page)
  })

  await test.step('the admin turns the plugin on and opens its screen to program staff', async () => {
    await open(page, '/admin/plugins')
    await plugin.getByRole('button', { name: 'Turn on' }).click()
    await landed(page, () => expect(plugin.locator('.badge')).toHaveText('On'))
    await plugin.getByRole('button', { name: 'Screens' }).click()
    const screens = page.locator('.opened.screens')
    await screens.getByLabel('Program Staff', { exact: true }).check()
    await settled(page)
    const saving = page.waitForResponse((r) => r.request().method() === 'PUT' || r.request().method() === 'PATCH')
    await screens.getByRole('button', { name: 'Save' }).click()
    expect((await saving).ok()).toBe(true)
  })

  await test.step('they let program staff read the plugin’s records: its screen shows people only what they may see', async () => {
    await open(page, '/admin/profiles')
    await page.locator('tr', { has: page.getByRole('cell', { name: 'Program Staff', exact: true }) }).getByRole('button', { name: 'Edit permissions' }).click()
    await expect(page.locator('#profile-editor h1')).toHaveText('Program Staff')
    await setAccess(page, { name: 'Program Staff', objects: { Funders: 'rV', Grants: 'rV' } })
  })

  await test.step('they add two funders and the grants', async () => {
    await newRecord(page, 'grants__funder', { Name: funder })
    await newRecord(page, 'grants__funder', { Name: other })
    for (const g of grants) {
      await newRecord(page, 'grants__grant', {
        Name: g.name, Funder: { find: funder }, Amount: g.amount, Status: g.status,
        'Report deadline': isoDate(new Date(Date.now() + 60 * 86_400_000)),
      })
    }
    await newRecord(page, 'grants__grant', { Name: 'Unrelated grant', Funder: { find: other }, Amount: 100, Status: 'Awarded' })
  })

  await test.step('the admin sees every grant on the plugin’s screen', async () => {
    await open(page, SCREEN)
    await expect(page.getByRole('heading', { level: 1, name: 'Grants by funder' })).toBeVisible()
    await expect(stat('Grants')).toHaveText(String(grants.length + 1))
    await expect(stat('Awarded')).toHaveText(dollars(awarded + 100))
    await page.getByLabel('Funder', { exact: true }).selectOption({ label: funder })
    await expect(stat('Grants')).toHaveText(String(grants.length))
    await expect(stat('Awarded')).toHaveText(dollars(awarded))
    await expect(page.locator('tbody tr')).toHaveCount(grants.length)
    await settled(page)
    await page.getByRole('button', { name: 'Clear' }).click()
    await expect(stat('Grants')).toHaveText(String(grants.length + 1))
    await signOut(page)
  })

  await test.step('program staff may open the screen; match support may not', async () => {
    await signIn(page, MANAGER, PASSWORD)
    await open(page, SCREEN)
    await expect(page.getByRole('heading', { level: 1, name: 'Grants by funder' })).toBeVisible()
    await expect(stat('Grants')).toHaveText(String(grants.length + 1))
    await signOut(page)
    await signIn(page, SPECIALISTS[0].email, PASSWORD)
    await page.goto(SCREEN)
    await expect(page.locator('.alert-danger')).toBeVisible()
    await expect(page.getByRole('heading', { name: 'Grants by funder' })).toHaveCount(0)
    await signOut(page)
  })

  await test.step('turned off, the plugin takes its screen with it', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await open(page, '/admin/plugins')
    await plugin.getByRole('button', { name: 'Turn off' }).click()
    await expect(plugin.locator('.badge')).toHaveText('Off')
    await page.goto(SCREEN)
    await expect(page.locator('.alert-danger')).toBeVisible()
    await expect(page.getByRole('heading', { name: 'Grants by funder' })).toHaveCount(0)
  })
})
