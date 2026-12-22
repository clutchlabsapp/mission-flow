// Mentoring process 14: an admin browses the plugin catalog and installs
// one. This is the real catalog, the one every MissionFlow offers, and a
// real download from the plugin's repository, so it needs the internet. It
// also fails when the catalog itself is wrong: a plugin people are offered
// but can't install is a broken plugin to them, whoever made the mistake.
//
// The catalog's plugins change, so the test knows none by name. It takes
// any one the page offers, checks what it adds, installs it, sees that both
// lists say so, and takes it away again.
//
// It runs on a server of its own: a plugin can add objects that the other
// tests don't expect.
//
// Varies each run: which plugin.
import { expect, testAlone } from '../../../lib/fixtures.ts'
import { ADMIN } from '../../../lib/server.ts'
import { card, escapeRegex, landed, open, settled, signIn, signOut } from '../../../lib/ui/basics.ts'

const test = testAlone('catalog', { throughProxy: true })

/** Room for a download from the plugin's repository. */
const DOWNLOAD = { timeout: 60_000 }

test('an admin installs a plugin from the catalog', async ({ page, rand }) => {
  const catalog = card(page, 'Browse plugins')
  const install = card(page, 'Install a plugin from its address')
  const installed = card(page, /^\s*Installed\s*$/)
  let name = ''
  let version = ''
  const offer = () => catalog.locator('.entry', { has: page.locator('strong', { hasText: new RegExp(`^${escapeRegex(name)}$`) }) })
  const row = () => installed.locator('tbody tr', { hasText: name }).first()

  await test.step('the admin opens the catalog', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await open(page, '/admin/plugins')
    await catalog.getByRole('button', { name: 'Show plugins' }).click()
    await expect(catalog.getByText(/^\s*Downloaded /)).toBeVisible(DOWNLOAD)
    await expect(catalog.locator('.alert'), 'the catalog downloaded').toHaveCount(0)
    await settled(page)
  })

  await test.step('they narrow it to one category, then see everything again', async () => {
    const all = await catalog.locator('.entry').count()
    const category = catalog.getByLabel('Category')
    // The choice shows only when there is more than one category.
    if (!(await category.count())) return
    const pick = rand.pick((await category.locator('option').allInnerTexts()).slice(1))
    await category.selectOption({ label: pick })
    const shown = await catalog.locator('.entry').count()
    expect(shown).toBeGreaterThan(0)
    expect(shown).toBeLessThan(all)
    await expect(catalog.locator('.entry', { hasText: pick })).toHaveCount(shown)
    await category.selectOption({ label: 'All categories' })
    await expect(catalog.locator('.entry')).toHaveCount(all)
  })

  await test.step('they pick one and check what it adds', async () => {
    const offered = catalog.locator('.entry', { has: page.getByRole('button', { name: /^Check what / }) })
    expect(await offered.count(), 'plugins this MissionFlow can install').toBeGreaterThan(0)
    const one = offered.nth(rand.int(0, (await offered.count()) - 1))
    name = (await one.locator('strong').innerText()).trim()
    version = (await one.locator('.muted').first().innerText()).trim()
    test.info().annotations.push({ type: 'varies', description: `${name} ${version}` })
    await one.getByRole('button', { name: `Check what ${name} adds` }).click()
    await landed(page, () => expect(install.locator('.preview h2')).toBeVisible(DOWNLOAD))
    await expect(install.locator('.preview h2'), 'the plugin the catalog named').toContainText(name)
    await expect(install.locator('.preview')).toContainText('Install plugins only from people you trust')
    await settled(page)
  })

  await test.step('they install it, and both lists say so', async () => {
    await install.getByRole('button', { name: 'Install', exact: true }).click()
    await landed(page, () => expect(page.locator('.alert-success')).toContainText(`Installed ${name}`, DOWNLOAD))
    await expect(row().locator('td').nth(1)).toContainText(version)
    await expect(row().locator('.badge')).toHaveText('On')
    await expect(offer().locator('.badge')).toHaveText('Installed')
    await expect(offer().getByRole('button')).toHaveCount(0)
    await settled(page)
  })

  await test.step('it is still there after a reload; then they take it away', async () => {
    await open(page, '/admin/plugins')
    await expect(row().locator('.badge')).toHaveText('On')
    await row().getByRole('button', { name: 'Remove' }).click()
    await page.getByRole('button', { name: 'Hide it' }).click()
    await landed(page, () => expect(page.locator('.alert-success')).toContainText(`Removed ${name}`))
    await expect(row().locator('.badge')).toHaveText('Removed')
    await catalog.getByRole('button', { name: 'Show plugins' }).click()
    await expect(offer().getByRole('button', { name: `Check what ${name} adds` }), 'on offer again').toBeVisible(DOWNLOAD)
    await signOut(page)
  })
})
