// Arts center process 15: a ticket is refunded. Two people pay for a
// workshop on a form that takes payment through Square. One can't come. The
// front desk sees the payments but has no way to refund them until the
// admin gives their profile that permission; then they refund the one in
// full, and the other stays paid.
//
// Square's side is a stand-in on this machine (lib/square-stand-in.ts), so
// this runs anywhere, with no token. Everything of ours is real, the Square
// plugin included. The gift shop test uses Square's own sandbox.
//
// It runs on a server of its own: that server's plugins talk to the
// stand-in, and a profile changes.
//
// Varies each run: the price, and who comes.
import { createForm } from '../../../lib/admin/forms.ts'
import { expect, test as base, snapshotOf } from '../../../lib/fixtures.ts'
import { join } from 'node:path'
import { said } from '../../../lib/language.ts'
import { someone } from '../../../lib/people.ts'
import { ADMIN, RUNS, type Running, startMissionFlow } from '../../../lib/server.ts'
import { worksEntries } from '../../../lib/spec.ts'
import { type SquareStandIn, TOKEN, startSquare } from '../../../lib/square-stand-in.ts'
import { landed, open, settled, signIn, signOut } from '../../../lib/ui/basics.ts'
import { entry, openEntries } from '../../../lib/ui/entries.ts'
import { fill } from '../../../lib/ui/records.ts'
import { connectSquare, turnOnTwoStep } from '../../../lib/ui/square.ts'
import { visitor } from '../../../lib/ui/visitor.ts'
import { FRONT_DESK_GROUP, PASSWORD } from '../spec.ts'

const test = base.extend<{}, { square: SquareStandIn; org: Running }>({
  square: [async ({}, use) => {
    const square = await startSquare()
    await use(square)
    await square.stop()
  }, { scope: 'worker' }],
  org: [async ({ square }, use, worker) => {
    const running = await startMissionFlow({
      dbFile: join(RUNS, `refund-${worker.project.name.replace(/\W+/g, '-')}-${worker.workerIndex}`, 'mission-flow.sqlite'),
      from: snapshotOf('arts-center'), standIn: square.url,
    })
    await use(running)
    await running.stop()
  }, { scope: 'worker' }],
})

const ROSA = 'rosa@arts.example.org'

test('a ticket is refunded', async ({ page, browser, baseURL, rand, square }) => {
  const n = rand.int(1000, 9999)
  const cents = rand.int(5, 80) * 100 + rand.pick([0, 50, 99])
  const price = (cents / 100).toFixed(2)
  const form = { name: `Workshop tickets ${n}`, slug: `workshop-${n}` }
  const [cancels, comes] = ['a', 'b'].map((tag) => `${someone(rand).full} ${n}${tag}`)
  test.info().annotations.push({ type: 'varies', description: `${price} USD; ${cancels} cancels, ${comes} comes` })

  const payment = page.locator('.payment').first()
  const status = payment.locator('.badge')
  const view = async (who: string) => {
    await openEntries(page, form.name)
    await entry(page, who).getByRole('button', { name: 'View' }).click()
    await expect(payment).toContainText(`${price} USD`)
  }

  await test.step('the admin connects Square and makes the ticket form', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await turnOnTwoStep(page, ADMIN.email, ADMIN.password)
    await connectSquare(page, ADMIN.email, ADMIN.password, { token: TOKEN })
    await expect(page.getByText(/Connected to Stand-in Arts/).first()).toBeVisible()
    await createForm(page, {
      name: form.name, slug: form.slug, title: 'Workshop ticket',
      questions: [{ label: 'Your name', name: 'who', type: 'text', required: true }],
      statuses: ['New', 'Done'],
      entryAccess: [worksEntries(FRONT_DESK_GROUP)],
      payment: { plugin: 'Square', currency: 'USD', description: 'Workshop ticket', amount: price },
    })
    await signOut(page)
  })

  for (const who of [cancels, comes]) {
    await test.step(`${who} buys a ticket`, async () => {
      const device = await visitor(browser, baseURL, rand)
      await square.serveCheckout(device)
      const tab = await device.newPage()
      await open(tab, `/f/${form.slug}`)
      const order = tab.locator('form.card')
      await expect(order).toContainText(price)
      await fill(tab, order, { 'Your name': who })
      await order.locator('button[type=submit]').click()
      await expect(tab.getByRole('heading', { name: 'Workshop ticket' })).toBeVisible()
      await tab.getByRole('link', { name: 'Pay' }).click()
      const paid = tab.getByRole('heading', { name: 'Paid, thank you' })
      const again = tab.getByRole('button', { name: 'Check again' })
      await expect(async () => {
        if (await again.isVisible()) await again.click()
        await expect(paid).toBeVisible({ timeout: 3_000 })
      }).toPass({ timeout: 45_000 })
      await settled(tab)
      await device.close()
    })
  }

  await test.step('the front desk sees the payment, but can’t refund it', async () => {
    await signIn(page, ROSA, PASSWORD)
    await view(cancels)
    await expect(status).toHaveText('Paid')
    await expect(page.getByRole('button', { name: 'Refund', exact: true })).toHaveCount(0)
    await signOut(page)
  })

  await test.step('the admin lets the front desk refund payments', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await open(page, '/admin/profiles')
    await page.locator('tr', { has: page.getByRole('cell', { name: 'Front Desk', exact: true }) }).getByRole('button', { name: 'Edit permissions' }).click()
    await expect(page.locator('#profile-editor h1')).toHaveText('Front Desk')
    await page.getByLabel('Refund payments').check()
    await page.getByRole('button', { name: 'Save profile' }).click()
    await landed(page, () => expect(page.locator('.alert-primary')).toContainText('Profile saved.'))
    await signOut(page)
  })

  await test.step('they start a refund and think better of it, then give it back', async () => {
    await signIn(page, ROSA, PASSWORD)
    await view(cancels)
    const refund = page.getByRole('button', { name: 'Refund', exact: true })
    await settled(page)
    page.once('dialog', (dialog) => dialog.dismiss())
    await refund.click()
    await expect(status).toHaveText('Paid')
    expect(square.refunds, 'nothing asked of Square yet').toEqual([])

    page.once('dialog', (dialog) => {
      expect(dialog.message()).toMatch(said(`Refund ${price} USD in full?`))
      return dialog.accept()
    })
    await refund.click()
    await landed(page, () => expect(status).toHaveText('Refunded'))
    await expect(refund, 'only once').toHaveCount(0)
    expect(square.refunds, 'Square was asked for the full price, once').toEqual([{ amount: cents, currency: 'USD' }])
    await settled(page)
  })

  await test.step('it stays refunded, and the other ticket stays paid', async () => {
    await view(cancels)
    await expect(status).toHaveText('Refunded')
    await view(comes)
    await expect(status).toHaveText('Paid')
    await signOut(page)
  })
})
