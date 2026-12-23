// Arts center process 12: an admin rebrands the center. They start from the
// Setup overview, give the app the center's new name, colours and logo, and
// reword a block on the front desk's home page. The public sign-in screen
// and the front desk both see the change. Then the board changes its mind,
// and the admin puts everything back.
//
// Putting it back matters to the other tests too: they share the database.
//
// Varies each run: the new name, the colours, and the block's new heading.
import { expect, test } from '../../../lib/fixtures.ts'
import { ADMIN } from '../../../lib/server.ts'
import { fromMenu, landed, open, saveWith, settled, signIn, signOut } from '../../../lib/ui/basics.ts'
import { PASSWORD } from '../spec.ts'

const FRONT_DESK = 'rosa@arts.example.org'
const BLOCK = 'Waitlisted students by course'

/** A small teal square. */
const LOGO = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAgAAAAICAIAAABLbSncAAAAEUlEQVR4nGOQrs/GihiGlgQAaz9BQZX/SYkAAAAASUVORK5CYII=', 'base64')

/** Where the logo comes from: the one uploaded, or Mission Flow's own. */
const UPLOADED = /^\/api\/branding\/logo/
const BUILT_IN = /^\/logo(-dark)?\.svg$/

test('an admin rebrands the center', async ({ page, rand }) => {
  const appName = `${rand.pick(['Riverbend', 'Lantern', 'Old Mill'])} Arts ${rand.int(10, 99)}`
  const preset = rand.pick(['Harbour', 'Plum', 'Clay', 'Slate'])
  const heading = rand.pick(['Waiting for a place', 'Students to call', 'On the waitlist'])
  test.info().annotations.push({ type: 'varies', description: `${appName} in ${preset}; the block reads "${heading}"` })

  const name = page.locator('#branding-app-name')
  const colours = page.locator('.swatch-row input[type=text]')
  let before = { name: '', colours: [] as string[] }

  /** Opens the front desk's home page in Setup, from the list of them. */
  const editFrontDesk = async () => {
    await fromMenu(page, 'Home pages')
    await page.getByRole('main').getByRole('link', { name: 'Front desk', exact: true }).click()
    await expect(page.locator('#home-name')).toHaveValue('Front desk')
    await settled(page)
  }
  const saveHome = async () => {
    const saving = page.waitForResponse((r) => r.request().method() === 'PATCH' && r.url().includes('/admin/home-pages/'))
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    expect((await saving).ok()).toBe(true)
  }

  await test.step('the admin starts from the Setup overview', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await fromMenu(page, 'Overview')
    await expect(page.getByRole('heading', { level: 1, name: 'Setup' })).toBeVisible()
    const users = page.locator('.overview-tile', { hasText: 'Users' }).locator('strong')
    expect(Number(await users.innerText()), 'the admin and four staff').toBeGreaterThanOrEqual(5)
    await expect(page.getByRole('heading', { name: 'Recent setup changes' })).toBeVisible()
  })

  await test.step('they give the app a new name, colours and logo', async () => {
    await fromMenu(page, 'Branding')
    await expect(name).not.toHaveValue('')
    before = { name: await name.inputValue(), colours: await colours.evaluateAll((all) => all.map((i) => (i as HTMLInputElement).value)) }
    await name.fill(appName)
    await page.getByRole('button', { name: preset, exact: true }).click()
    await expect(colours.first()).not.toHaveValue(before.colours[0])
    await saveWith(page, 'Save', 'Everyone sees this')
    await page.getByLabel('Upload a logo').setInputFiles({ name: 'logo.png', mimeType: 'image/png', buffer: LOGO })
    await landed(page, () => expect(page.getByAltText('Current logo')).toHaveAttribute('src', UPLOADED))
    await settled(page)
  })

  await test.step('they reword a block on the front desk’s home page', async () => {
    await editFrontDesk()
    await page.getByLabel(`Title for ${BLOCK}`).fill(heading)
    await saveHome()
    await signOut(page)
  })

  await test.step('the sign-in screen and the front desk see the new look', async () => {
    await page.goto('/login')
    await expect(page.getByRole('heading', { level: 1, name: appName })).toBeVisible()
    await expect(page.locator('.login-logo')).toHaveAttribute('src', UPLOADED)
    await expect(page.locator('link[rel=icon][type="image/png"]'), 'the browser tab’s icon').toHaveAttribute('href', /^\/api\/branding\/icon/)
    await signIn(page, FRONT_DESK, PASSWORD)
    await expect(page.getByRole('heading', { level: 2, name: heading })).toBeVisible()
    await expect(page.getByRole('heading', { level: 2, name: BLOCK })).toHaveCount(0)
    await settled(page)
    await signOut(page)
  })

  await test.step('the board changes its mind and the admin puts it all back', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await editFrontDesk()
    await page.getByLabel(`Title for ${BLOCK}`).fill('')
    await saveHome()
    await open(page, '/admin/branding')
    await page.getByRole('button', { name: 'Remove logo' }).click()
    await expect(page.getByAltText('Current logo')).toHaveAttribute('src', BUILT_IN)
    await name.fill(before.name)
    for (const [i, colour] of before.colours.entries()) {
      await colours.nth(i).fill(colour)
      await colours.nth(i).blur()
    }
    await saveWith(page, 'Save', 'Everyone sees this')
    await signOut(page)
    await page.goto('/login')
    await expect(page.getByRole('heading', { level: 1, name: before.name, exact: true })).toBeVisible()
    await expect(page.locator('.login-logo')).toHaveAttribute('src', BUILT_IN)
  })
})
