// Mentoring process 9: a reporting tool gets an API token. The admin issues
// one that acts as the program manager, copies it, and gives it to the
// tool, which reads what that person may read and nothing more. Paused, the
// token stops working; revoked, it is gone.
//
// This is the one test that calls the API: the tool it plays is a program,
// and a token has no other use.
//
// Varies each run: whose tool it is, and when the token runs out.
import { expect, test } from '../../../lib/fixtures.ts'
import { ADMIN } from '../../../lib/server.ts'
import { fromMenu, isoDate, landed, settled, signIn, signOut } from '../../../lib/ui/basics.ts'
import { YOUTH } from '../starter.ts'
import { MANAGER } from '../work.ts'

test('an integration gets an API token', async ({ page, playwright, baseURL, rand }) => {
  const name = `${rand.pick(['Funder report', 'Data warehouse', 'Newsletter list'])} ${rand.int(100, 999)}`
  const expires = isoDate(new Date(Date.now() + rand.int(30, 300) * 86_400_000))
  test.info().annotations.push({ type: 'varies', description: `${name}, until ${expires}` })

  let token = ''
  /** What the tool gets back for an address: only the token, no sign-in. */
  const ask = async (path: string, key = token) => {
    const tool = await playwright.request.newContext({ baseURL, extraHTTPHeaders: { Authorization: `Bearer ${key}` } })
    const answer = await tool.get(path)
    const out = { status: answer.status(), body: await answer.text() }
    await tool.dispose()
    return out
  }
  const row = page.locator('tbody tr', { hasText: name })

  await test.step('the admin issues a token that acts as the program manager', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await fromMenu(page, 'API Tokens')
    await page.getByRole('button', { name: 'New Token' }).click()
    await page.locator('#token-name').fill(name)
    const person = (await page.locator('#token-acts-as option').allInnerTexts()).find((t) => t.includes(MANAGER))!
    await page.locator('#token-acts-as').selectOption({ label: person.trim() })
    await page.locator('#token-expires').fill(expires)
    await settled(page)
    await page.getByRole('button', { name: 'Create token' }).click()
    const shown = page.getByLabel(`The token “${name}”`)
    await landed(page, () => expect(shown).toBeVisible())
    token = await shown.inputValue()
    expect(token).toMatch(/^mf_\S{20,}$/)
    await settled(page)
    await page.getByRole('button', { name: 'Done' }).click()
    await expect(shown, 'the token is shown once').toHaveCount(0)
    await expect(row).toHaveCount(1)
    await expect(page.locator('body')).not.toContainText(token)
  })

  await test.step('the tool reads what the program manager may, and nothing more', async () => {
    const youth = await ask('/api/records/youthProfile')
    expect(youth.status).toBe(200)
    expect(youth.body).toContain(YOUTH[0].last)
    expect((await ask('/api/events?after=0&limit=10')).status).toBe(200)
    expect((await ask('/api/admin/users')).status, 'the manager is not an administrator').toBe(403)
    expect((await ask('/api/records/youthProfile', `${token}x`)).status, 'a wrong token').toBe(401)
  })

  await test.step('paused, the token stops working; ticked again, it works', async () => {
    const active = page.getByLabel(`${name} is active`)
    const change = async (on: boolean) => {
      const saving = page.waitForResponse((r) => r.request().method() === 'PATCH')
      await active.setChecked(on)
      expect((await saving).ok()).toBe(true)
    }
    await change(false)
    expect((await ask('/api/records/youthProfile')).status).toBe(401)
    await change(true)
    expect((await ask('/api/records/youthProfile')).status).toBe(200)
  })

  await test.step('revoked, it is gone', async () => {
    page.once('dialog', (d) => d.accept())
    await row.getByRole('button', { name: 'Revoke' }).click()
    await expect(row).toHaveCount(0)
    expect((await ask('/api/records/youthProfile')).status).toBe(401)
    await signOut(page)
  })
})
