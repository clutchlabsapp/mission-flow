// Mentoring process 16: a plugin the program relies on has a new release.
// The admin installed Grant Tracking from its address, and staff added a
// field of their own to its grants. The new release wants that field's
// name, turns a number into text, and drops a field. The plugin list warns
// about the clash. The admin renames their field or deletes it, updates
// the plugin with one button, and finds their grant as they left it. Along
// the way the fields that came with the plugin stay locked, and the admin
// renames and deletes fields of their own in the object builder.
//
// The releases are folders on this machine (server/cmd/usertesting), made
// from the sample in examples/plugins, so the test can publish the new one
// itself. It runs on a server of its own.
//
// Varies each run: the grant, and whether the admin renames or deletes.
import { cpSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import type { Page } from '@playwright/test'
import { addField, saveObject } from '../../../lib/admin/objects.ts'
import { expect, test as base, languageOf, snapshotOf, type ModelMeta } from '../../../lib/fixtures.ts'
import { ADMIN, ROOT, RUNS, type Running, startMissionFlow } from '../../../lib/server.ts'
import { card, landed, open, settled, signIn, signOut } from '../../../lib/ui/basics.ts'
import { newRecord, shown } from '../../../lib/ui/records.ts'

const SAMPLE = join(ROOT, 'examples/plugins/grants')

/** Publishes a release: the sample, with extra fields on its grants. */
function publish(folder: string, tag: string, fields: object[]) {
  const to = join(folder, tag)
  cpSync(SAMPLE, to, { recursive: true })
  for (const [file, change] of [
    ['mission-flow-plugin.json', (m: any) => { m.version = tag.slice(1) }],
    ['objects/grant.json', (o: any) => { o.fields.push(...fields) }],
  ] as const) {
    const content = JSON.parse(readFileSync(join(to, file), 'utf8'))
    change(content)
    writeFileSync(join(to, file), JSON.stringify(content))
  }
}

const test = base.extend<{}, { org: Running; releases: string }>({
  releases: [async ({}, use, worker) => {
    const folder = join(RUNS, `releases-${worker.project.name.replace(/\W+/g, '-')}-${worker.workerIndex}`)
    rmSync(folder, { recursive: true, force: true })
    mkdirSync(folder, { recursive: true })
    await use(folder)
  }, { scope: 'worker' }],
  org: [async ({ releases }, use, worker) => {
    const running = await startMissionFlow({
      dbFile: join(RUNS, `update-${worker.project.name.replace(/\W+/g, '-')}-${worker.workerIndex}`, 'mission-flow.sqlite'),
      from: snapshotOf('youth-mentoring'), language: languageOf(worker.project.metadata as ModelMeta), releases,
    })
    await use(running)
    await running.stop()
  }, { scope: 'worker' }],
})

const GRANTS = '/admin/objects/grants__grant'

/** A field's row in the object builder, by its API name. */
const fieldRow = (page: Page, apiName: string) =>
  page.locator('tbody tr', { has: page.getByRole('cell', { name: apiName, exact: true }) })

test('an admin updates a plugin whose new release clashes with their field', async ({ page, rand, releases }) => {
  const number = rand.int(1000, 99999)
  const stage = rand.pick(['First draft', 'Waiting on budget', 'Board to review'])
  const how = rand.pick(['rename', 'delete'])
  test.info().annotations.push({ type: 'varies', description: `application ${number}, ${stage}; they ${how} their field` })
  const row = page.locator('tbody tr', { hasText: 'Grant Tracking' }).first()
  const warning = page.locator('.update-problem')
  let grant = ''

  await test.step('the admin installs the plugin from its address', async () => {
    publish(releases, 'v1.0.0', [{ apiName: 'application', label: 'Application', type: 'number' }, { apiName: 'fax', label: 'Fax', type: 'text' }])
    await signIn(page, ADMIN.email, ADMIN.password)
    await open(page, '/admin/plugins')
    await page.locator('#plugin-repository-address').fill('example.org/grants')
    await page.getByRole('button', { name: 'Find releases' }).click()
    await page.getByRole('button', { name: 'Check what it adds' }).click()
    await expect(page.locator('.preview h2')).toContainText('Grant Tracking')
    await page.getByRole('button', { name: 'Install', exact: true }).click()
    await landed(page, () => expect(row.locator('td').nth(1)).toContainText('v1.0.0'))
  })

  await test.step('its fields are locked; they add three of their own', async () => {
    await open(page, GRANTS)
    await expect(page.locator('.alert-secondary')).toContainText('This object came with the plugin Grant Tracking')
    await expect(page.locator('#object-label')).toBeDisabled()
    await expect(fieldRow(page, 'amount')).toContainText('Part of Grant Tracking')
    await expect(fieldRow(page, 'amount').getByRole('button')).toHaveCount(0)
    await addField(page, { apiName: 'stage', label: 'Stage', type: 'text' })
    await addField(page, { apiName: 'contact', label: 'Contact', type: 'text' })
    await addField(page, { apiName: 'scratch', label: 'Scratch', type: 'text' })
    await saveObject(page)
    await settled(page)
  })

  await test.step('staff write a grant', async () => {
    grant = await newRecord(page, 'grants__grant', {
      Name: 'After-school grant', Amount: 5000, Application: number, Fax: '555-0100', Stage: stage, Contact: 'Robin', Scratch: 'to be deleted',
    })
  })

  await test.step('the admin renames one of their fields and deletes another', async () => {
    await open(page, GRANTS)
    await fieldRow(page, 'contact').getByRole('button', { name: 'Rename' }).click()
    await page.getByLabel('New API name').fill('funderContact')
    await settled(page)
    await page.getByRole('button', { name: 'Rename field' }).click()
    await landed(page, () => expect(page.locator('.alert-primary')).toContainText('Renamed contact to funderContact'))
    await expect(fieldRow(page, 'funderContact')).toBeVisible()
    let asked = ''
    page.once('dialog', (dialog) => { asked = dialog.message(); void dialog.accept() })
    await fieldRow(page, 'scratch').getByRole('button', { name: 'Remove' }).click()
    expect(asked, 'the warning').toContain('Scratch')
    await saveObject(page)
    await open(page, `/o/grants__grant/${grant}`)
    expect(await shown(page, 'Contact')).toBe('Robin')
    await expect(page.getByText('to be deleted')).toHaveCount(0)
  })

  await test.step('the new release clashes with their field, and the plugin list says so', async () => {
    publish(releases, 'v2.0.0', [{ apiName: 'application', label: 'Application', type: 'text' }, { apiName: 'stage', label: 'Review stage', type: 'text' }])
    await open(page, '/admin/plugins')
    await page.getByRole('button', { name: 'Check for updates' }).click()
    await landed(page, () => expect(row.locator('td').nth(1)).toContainText('v2.0.0 is available'))
    await expect(warning).toContainText('The update adds a field named stage to Grants, and your field Stage already has that name.')
    await expect(row.getByRole('button', { name: 'Update', exact: true })).toHaveCount(0)
    await settled(page)
  })

  await test.step(how === 'rename' ? 'they give their field another name' : 'they delete their field, and confirm it', async () => {
    if (how === 'rename') {
      await warning.getByRole('button', { name: 'Rename your field' }).click()
      await expect(warning.getByLabel('New API name'), 'nothing is suggested').toHaveValue('')
      await warning.getByLabel('New API name').fill('ourStage')
      await settled(page)
      await warning.getByRole('button', { name: 'Rename field' }).click()
    } else {
      await warning.getByRole('button', { name: 'Delete your field' }).click()
      await expect(warning).toContainText('Delete Stage and its values from every record in Grants? This can’t be undone, and it could lock the database until it finishes.')
      await settled(page)
      await warning.getByRole('button', { name: 'Delete for good' }).click()
    }
    await landed(page, () => expect(page.locator('.alert-success')).toBeVisible())
    await expect(warning).toHaveCount(0)
  })

  await test.step('they see what changes, and update', async () => {
    await row.getByRole('button', { name: 'Update', exact: true }).click()
    const changes = page.locator('.plain-list')
    await expect(changes).toContainText('Adds the field Review stage to Grants')
    await expect(changes).toContainText('Changes Application on Grants from Number to Text, converting its values')
    await expect(changes).toContainText('Deletes the field Fax from Grants, and its values in every record, for good')
    await settled(page)
    await page.getByRole('button', { name: 'Update to v2.0.0' }).click()
    await landed(page, () => expect(page.locator('.alert-success')).toContainText('Updated Grant Tracking to v2.0.0'))
    await expect(row.locator('td').nth(1)).toContainText('v2.0.0')
    await expect(row.locator('.badge').last()).toHaveText('On')
    await expect(card(page, 'Browse plugins')).toBeVisible()
  })

  await test.step('the grant is as they left it, with what changed', async () => {
    await open(page, `/o/grants__grant/${grant}`)
    expect(await shown(page, 'Application')).toBe(String(number))
    expect(await shown(page, 'Contact')).toBe('Robin')
    if (how === 'rename') expect(await shown(page, 'Stage')).toBe(stage)
    else await expect(page.getByText(stage)).toHaveCount(0)
    await expect(page.getByText('555-0100')).toHaveCount(0)
    await open(page, GRANTS)
    await expect(fieldRow(page, 'stage')).toContainText('Part of Grant Tracking')
    await expect(fieldRow(page, 'funderContact').getByRole('button', { name: 'Edit' })).toBeVisible()
    await signOut(page)
  })
})
