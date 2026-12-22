// Mentoring process 11: first sign-in on a fresh install. Someone starting
// a new chapter installs the desktop app on one computer. It has no
// accounts yet, so it welcomes them: they make theirs, save a copy of the
// key, and pick a folder for backups. Later they look at This computer in
// Setup, take a backup by hand, and find the welcome is over. Closing the app
// signs them out, so opening it again asks them to sign in.
//
// The welcome and This computer exist only in the desktop app, so this runs
// the desktop app itself, on an empty folder, in place of the shared server.
// Only its window is a stand-in: the save and folder dialogs answer at once.
//
// Varies each run: the person.
import { existsSync, readFileSync, readdirSync } from 'node:fs'
import { join } from 'node:path'
import { expect, test } from '../../../lib/fixtures.ts'
import { someone } from '../../../lib/people.ts'
import { RUNS, startDesktop } from '../../../lib/server.ts'
import { fromMenu, landed, settled, signOut } from '../../../lib/ui/basics.ts'

const PASSWORD = 'New-chapter-first-1!'

test('first sign-in on a fresh install', async ({ page, rand }, info) => {
  const person = someone(rand)
  const email = `founder${rand.int(1, 9999)}@example.org`
  test.info().annotations.push({ type: 'varies', description: person.full })
  const app = await startDesktop(join(RUNS, `desktop-${info.project.name.replace(/\W+/g, '-')}-${info.workerIndex}`))
  const again = page.locator('#welcome-again')
  const home = () => new URL('/', app.enter).href

  try {
    await test.step('the app opens on its welcome, and catches a mistyped password', async () => {
      await page.goto(app.enter)
      await page.waitForURL((url) => url.pathname === '/welcome')
      await settled(page)
      await page.locator('#welcome-name').fill(person.full)
      await page.locator('#welcome-email').fill(email)
      await page.locator('#welcome-password').fill(PASSWORD)
      await again.fill(`${PASSWORD}x`)
      await page.getByRole('button', { name: 'Create my account' }).click()
      await expect(page.getByRole('alert')).toHaveText("The passwords don't match")
      await settled(page)
    })

    await test.step('they make their account, save the key and choose a backup folder', async () => {
      await again.fill(PASSWORD)
      await page.getByRole('button', { name: 'Create my account' }).click()
      await landed(page, () => expect(page.getByRole('heading', { name: 'Keep your data safe' })).toBeVisible())
      await page.getByRole('button', { name: 'Save key…' }).click()
      await expect(page.getByText(`Saved to ${app.saved}`)).toBeVisible()
      const [key] = readdirSync(app.saved)
      expect(readFileSync(join(app.saved, key), 'utf8').trim()).not.toBe('')
      await page.getByRole('button', { name: 'Choose a folder…' }).click()
      await expect(page.getByText(`Backing up to ${app.backups}`)).toBeVisible()
      expect(readdirSync(app.backups), 'the first backup').toHaveLength(1)
      await settled(page)
      await page.getByRole('button', { name: 'Open MissionFlow' }).click()
      await expect(page.getByRole('heading', { level: 1, name: `Welcome, ${person.full}` })).toBeVisible()
      await settled(page)
    })

    await test.step('in Setup, This computer shows the backup folder, and takes another backup', async () => {
      await fromMenu(page, 'This computer')
      await expect(page.getByRole('heading', { level: 1, name: 'This computer' })).toBeVisible()
      await expect(page.getByText(`Backing up every day to ${app.backups}`)).toBeVisible()
      const listed = page.locator('tbody tr')
      await expect(listed).toHaveCount(1)
      await page.getByRole('button', { name: 'Back up now' }).click()
      await landed(page, () => expect(page.getByText('Backed up.')).toBeVisible())
      for (const name of await listed.locator('td:first-child').allInnerTexts()) {
        expect(existsSync(join(app.backups, name.trim())), `${name} is in the folder`).toBe(true)
      }
      await settled(page)
    })

    const signBackIn = async () => {
      await page.waitForURL((url) => url.pathname === '/login')
      await page.locator('input[type=email]').fill(email)
      await page.locator('input[type=password]').fill(PASSWORD)
      await page.locator('form button').click()
      await expect(page.getByRole('heading', { level: 1, name: `Welcome, ${person.full}` })).toBeVisible()
    }

    await test.step('the welcome is over: they sign out and back in like anyone', async () => {
      await signOut(page)
      await page.goto(home())
      await signBackIn()
    })

    await test.step('they close the app without signing out, and opening it asks them to sign in', async () => {
      await app.reopen()
      await page.goto(app.enter)
      await signBackIn()
    })
  } finally {
    await app.stop()
  }
})
