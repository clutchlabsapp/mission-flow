// Arts center process 13: the admin shares out Setup without making anyone
// an administrator. A new helper's profile is given each admin permission
// type in turn, and each time the helper's menu lists that type's pages and
// no others, every one of them opens, and the address of any other page
// sends them home. With Users and access they see that they can't change an
// administrator; with Oversight they can read about plugins but not touch
// them; and no type shows them a record.
//
// What each type opens is written out here from the documentation
// (docs/admin/users-and-profiles.md), not read from the app.
//
// It runs on a server of its own: it adds a profile and a person.
//
// Varies each run: the order the types are given in.
import { expect, testAlone } from '../../../lib/fixtures.ts'
import { createProfile, createUser } from '../../../lib/admin/people.ts'
import { ADMIN } from '../../../lib/server.ts'
import { card, landed, open, settled, signIn, signOut } from '../../../lib/ui/basics.ts'
import { PASSWORD } from '../spec.ts'

const test = testAlone('share-setup')

const TYPES: Record<string, string[]> = {
  'Profiles': ['/admin/users', '/admin/profiles'],
  'Plugins and payments': ['/admin/plugins'],
  'Users and access': ['/admin/users', '/admin/groups', '/admin/tokens'],
  'Data model': ['/admin/objects', '/admin/import', '/admin/recycle-bin'],
  'Email': ['/admin/email'],
  'Forms': ['/admin/forms'],
  'Operations': ['/admin', '/admin/jobs'],
  'Look and navigation': ['/admin/home-pages', '/admin/sidebars', '/admin/branding', '/admin/languages', '/admin/translations'],
  'Oversight': ['/admin/email', '/admin/plugins', '/admin/audit'],
}
const PAGES = [...new Set(Object.values(TYPES).flat())]
const HELPER = { role: 'Helper', name: 'Noor Haddad', email: 'noor@arts.example.org', profile: 'Setup helper' }

test('the admin shares out Setup, one part at a time', async ({ page: admin, browser, baseURL, rand }, info) => {
  test.setTimeout(12 * 60_000)
  const order = rand.some(Object.keys(TYPES), Object.keys(TYPES).length)
  info.annotations.push({ type: 'varies', description: order.join(', ') })

  const types = card(admin, 'Admin permission types')
  const box = (type: string) => types.locator('label.admin-type', { has: admin.locator('span').filter({ hasText: new RegExp(`^\\s*${type}(\\s|$)`) }) }).locator('input')
  // The helper, at a computer of their own while the admin works.
  const { viewport, userAgent, isMobile, hasTouch, deviceScaleFactor } = info.project.use
  const device = await browser.newContext({ baseURL, viewport, userAgent, isMobile, hasTouch, deviceScaleFactor })
  const page = await device.newPage()

  await test.step('the admin adds a helper whose profile gives nothing', async () => {
    await signIn(admin, ADMIN.email, ADMIN.password)
    await createProfile(admin, { name: HELPER.profile, objects: {} })
    await createUser(admin, HELPER, PASSWORD)
    await open(admin, '/admin/profiles')
    await admin.locator('tr', { has: admin.getByRole('cell', { name: HELPER.profile, exact: true }) }).getByRole('button', { name: 'Edit permissions' }).click()
    await expect(types.locator('label.admin-type')).toHaveCount(Object.keys(TYPES).length)
  })

  for (const [i, type] of order.entries()) {
    await test.step(`with ${type}, the helper opens those pages and no others`, async () => {
      if (i) await box(order[i - 1]).uncheck()
      await box(type).check()
      const saving = admin.waitForResponse((r) => r.request().method() === 'PUT' && r.url().includes('/admin/profiles/'))
      await admin.getByRole('button', { name: 'Save profile' }).click()
      expect((await saving).ok()).toBe(true)
      await landed(admin, () => expect(admin.locator('.alert-primary')).toContainText('Profile saved.'))
      // The first time, they set up two-step sign-in, as administrators do.
      if (!i) await signIn(page, HELPER.email, PASSWORD)

      await page.goto('/')
      await page.waitForLoadState('networkidle')
      const menu = page.locator('nav.sidebar a[href^="/admin"]')
      await expect(menu).toHaveCount(TYPES[type].length)
      expect((await menu.evaluateAll((all) => all.map((a) => a.getAttribute('href')))).sort()).toEqual([...TYPES[type]].sort())

      for (const path of TYPES[type]) {
        await open(page, path)
        // Translations goes on to the first language there is to translate.
        const at = new URL(page.url()).pathname
        expect(at === path || (path === '/admin/translations' && at.startsWith(`${path}/`)), `${path} opens, not ${at}`).toBe(true)
        await expect(page.getByRole('heading', { level: 1 }).first()).toBeVisible()
        await expect(page.locator('.alert-danger'), `${path} has no error`).toHaveCount(0)
      }
      for (const path of PAGES.filter((p) => !TYPES[type].includes(p))) {
        await page.goto(path)
        // Setup's own address goes to the first page they do have.
        const lands = path === '/admin' ? TYPES[type] : ['/']
        await expect.poll(() => new URL(page.url()).pathname, { message: `${path} is not theirs` }).not.toBe(path)
        expect(lands).toContain(new URL(page.url()).pathname)
      }

      if (type === 'Users and access') {
        await open(page, '/admin/users')
        const boss = page.locator('tbody tr', { hasText: ADMIN.email })
        await expect(boss).toContainText('Needs the Profiles type to change')
        await expect(boss.getByLabel(/^Profile for/)).toBeDisabled()
        await expect(boss.getByLabel(/^Language for/)).toBeDisabled()
        await expect(boss.locator('input[type=checkbox]')).toBeDisabled()
        await expect(boss.getByRole('button')).toHaveCount(0)
        await expect(page.locator('tbody tr', { hasText: 'rosa@arts.example.org' }).getByRole('button', { name: 'Reset password' })).toBeVisible()
        await page.getByRole('button', { name: 'New User' }).click()
        const offered = await page.locator('#user-profile option').allInnerTexts()
        expect(offered).toContain('Front Desk')
        expect(offered, 'no profile that opens Setup').not.toContain('Admin')
        expect(offered).not.toContain(HELPER.profile)
        await settled(page)
      }
      if (type === 'Oversight') {
        await open(page, '/admin/plugins')
        const square = page.locator('tbody tr', { hasText: 'Square' }).first()
        await expect(square.getByRole('button', { name: 'Log' })).toBeVisible()
        await expect(square.getByRole('button', { name: /^Turn / })).toHaveCount(0)
        await expect(page.locator('#plugin-repository-address')).toHaveCount(0)
      }
    })
  }

  await test.step('none of it shows them a record', async () => {
    await page.goto('/')
    await page.waitForLoadState('networkidle')
    await expect(page.locator('nav.sidebar a[href^="/o/"]')).toHaveCount(0)
    await page.goto('/o/member')
    await expect(page.locator('.alert-danger').first()).toBeVisible()
    await expect(page.locator('tbody tr a[href^="/o/member/"]')).toHaveCount(0)
  })

  await test.step('the admin takes the last one back, and Setup is gone', async () => {
    await box(order.at(-1)!).uncheck()
    const saving = admin.waitForResponse((r) => r.request().method() === 'PUT' && r.url().includes('/admin/profiles/'))
    await admin.getByRole('button', { name: 'Save profile' }).click()
    expect((await saving).ok()).toBe(true)
    await page.goto('/')
    await page.waitForLoadState('networkidle')
    await expect(page.locator('nav.sidebar a[href^="/admin"]')).toHaveCount(0)
    await page.goto(PAGES[0])
    await expect.poll(() => new URL(page.url()).pathname).toBe('/')
    await signOut(page)
    await device.close()
    await signOut(admin)
  })
})
