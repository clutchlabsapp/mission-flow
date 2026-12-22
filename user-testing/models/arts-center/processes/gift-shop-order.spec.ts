// Arts center process 9: a gift shop order is paid for online. An
// administrator adds a new item to the shop and a public order page that
// takes payment through Square. Two people at the front desk each log a
// delivery of the item, and its page adds them up. A customer orders half
// of the stock on the order page and pays on Square's checkout page; the
// front desk sees the payment on the entry, logs the order with Square's id
// for the payment, and the item's stock goes down by what was sold. Then the
// administrator refunds the payment.
//
// The payment goes through Square's sandbox, which takes pretend payments.
// It needs a sandbox access token in SQUARE_SANDBOX_TOKEN (and, optionally,
// a location in SQUARE_SANDBOX_LOCATION). Without one, the test stops once
// the stock is in, and says so.
//
// Varies each run: the item and its price, how many each delivery brings,
// and who the customer is.
import { expect, test } from '../../../lib/fixtures.ts'
import { someone } from '../../../lib/people.ts'
import { ADMIN } from '../../../lib/server.ts'
import { isoDate, landed, open, signIn, signOut } from '../../../lib/ui/basics.ts'
import { entry, openEntries } from '../../../lib/ui/entries.ts'
import { fill, newRecord, shown } from '../../../lib/ui/records.ts'
import { connectSquare, payOnSquare, squareKeys, turnOnTwoStep } from '../../../lib/ui/square.ts'
import { visitor } from '../../../lib/ui/visitor.ts'
import { createForm } from '../../../lib/admin/forms.ts'
import { worksEntries } from '../../../lib/spec.ts'
import { FRONT_DESK_GROUP, PASSWORD } from '../spec.ts'

const FRONT_DESK = [{ name: 'Rosa', email: 'rosa@arts.example.org' }, { name: 'Sam', email: 'sam@arts.example.org' }]

/** Money as the app shows a payment's amount. */
const money = (n: number) => n.toFixed(2)

test('a gift shop order is paid for online', async ({ page, browser, baseURL, rand }) => {
  test.setTimeout(8 * 60_000)
  // A number of its own, so a second run against the same database makes
  // its own item and order page.
  const n = rand.int(1000, 9999)
  const item = { name: `${rand.pick(['Glazed mug', 'Print of the bay', 'Tote bag', 'Linocut card set'])} ${n}`, price: rand.pick([8, 12.5, 18, 24]) }
  const deliveries = [rand.int(3, 12), rand.int(3, 12)]
  // Half the stock must be whole items.
  if ((deliveries[0] + deliveries[1]) % 2) deliveries[1] += 1
  const stock = deliveries[0] + deliveries[1]
  const half = stock / 2
  const total = half * item.price
  const customer = someone(rand)
  const email = customer.email ?? `shopper${n}@example.com`
  const form = { name: `Gift shop orders ${n}`, slug: `shop-${n}` }
  test.info().annotations.push({ type: 'varies', description: `${item.name} at ${money(item.price)}, deliveries of ${deliveries.join(' and ')}, ${half} ordered` })

  let itemId = ''
  await test.step('an administrator adds the item and the order page', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    itemId = await newRecord(page, 'shopItem', { 'Item name': item.name, Price: item.price })
    // The amount to pay is worked out from the item's price, in a question
    // nobody sees: the server works it out again, so the customer can't
    // change what they pay.
    await createForm(page, {
      name: form.name, slug: form.slug, title: 'Order from the gift shop',
      questions: [
        { label: 'Your name', name: 'customerName', type: 'text', required: true },
        { label: 'Email', name: 'email', type: 'email', required: true },
        { label: 'Item', name: 'item', type: 'reference', lookupOf: 'shopItem', required: true, lookupShows: ['Item name', 'Price'], lookupReads: ['Price'] },
        { label: 'How many', name: 'quantity', type: 'number', required: true },
        { label: 'Total', name: 'total', type: 'formula', formula: 'quantity * item.price', shownAs: 'Amount of money' },
        { label: 'Amount to pay', name: 'amountToPay', type: 'currency', hidden: true, defaultFormula: 'quantity * item.price' },
      ],
      statuses: ['New', 'Logged'],
      entryAccess: [worksEntries(FRONT_DESK_GROUP)],
      payment: { plugin: 'Square', currency: 'USD', description: 'Gift shop order', amountQuestion: 'Amount to pay' },
    })
    await signOut(page)
  })

  for (const [i, who] of FRONT_DESK.entries()) {
    await test.step(`${who.name} logs a delivery of ${deliveries[i]}`, async () => {
      await signIn(page, who.email, PASSWORD)
      await newRecord(page, 'stockDelivery', {
        Delivery: `${item.name}, delivery ${i + 1}`, Item: { find: item.name }, Quantity: deliveries[i], 'Received on': isoDate(new Date()),
      })
      await signOut(page)
    })
  }

  await test.step('the item adds up both deliveries', async () => {
    await signIn(page, FRONT_DESK[0].email, PASSWORD)
    await open(page, `/o/shopItem/${itemId}`)
    expect(await shown(page, 'Stock received')).toBe(String(stock))
    expect(await shown(page, 'In stock')).toBe(String(stock))
    await signOut(page)
  })

  const keys = squareKeys()
  test.skip(!keys, 'Set SQUARE_SANDBOX_TOKEN to a Square sandbox access token to take the payment')

  await test.step('the administrator connects Square', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    // Saving payment keys needs two-step sign-in.
    await turnOnTwoStep(page, ADMIN.email, ADMIN.password)
    await connectSquare(page, ADMIN.email, ADMIN.password, keys!)
    await signOut(page)
  })

  await test.step(`a customer orders ${half} on the order page and pays on Square`, async () => {
    const device = await visitor(browser, baseURL, rand)
    const tab = await device.newPage()
    await open(tab, `/f/${form.slug}`)
    const order = tab.locator('form.card')
    await fill(tab, order, { 'Your name': customer.full, Email: email, Item: { find: item.name }, 'How many': half })
    await expect(order).toContainText(money(total))
    await order.locator('button[type=submit]').click()
    await payOnSquare(tab, email, customer)
    // Back on the order page, which asks Square how the payment went.
    const paid = tab.getByRole('heading', { name: 'Paid, thank you' })
    const again = tab.getByRole('button', { name: 'Check again' })
    await expect(async () => {
      if (await again.isVisible()) await again.click()
      await expect(paid).toBeVisible({ timeout: 5_000 })
    }).toPass({ timeout: 90_000 })
    await expect(tab.locator('.thanks')).toContainText(`${money(total)} USD`)
    await device.close()
  })

  await test.step('the front desk sees the payment and logs the order', async () => {
    await signIn(page, FRONT_DESK[0].email, PASSWORD)
    await openEntries(page, form.name)
    const row = entry(page, customer.full).first()
    await row.getByRole('button', { name: 'View' }).click()
    const payment = page.locator('.payment').first()
    await expect(payment.locator('.badge')).toHaveText('Paid')
    await expect(payment).toContainText(`${money(total)} USD`)
    const paymentId = (await payment.locator('code').innerText()).trim()
    expect(paymentId, "Square's id for the payment").not.toBe('')
    await newRecord(page, 'shopOrder', {
      Order: `${customer.full}, ${item.name}`, Item: { find: item.name }, Quantity: half,
      'Customer email': email, 'Amount paid': total, 'Payment ID': paymentId,
    })
    expect(await shown(page, 'Payment ID')).toBe(paymentId)
  })

  await test.step('the item shows what was sold and what is left', async () => {
    await open(page, `/o/shopItem/${itemId}`)
    expect(await shown(page, 'Sold')).toBe(String(half))
    expect(await shown(page, 'In stock')).toBe(String(stock - half))
    await signOut(page)
  })

  await test.step('the administrator gives the money back, and Square takes the refund', async () => {
    await signIn(page, ADMIN.email, ADMIN.password)
    await openEntries(page, form.name)
    await entry(page, customer.full).first().getByRole('button', { name: 'View' }).click()
    const payment = page.locator('.payment').first()
    page.once('dialog', (dialog) => dialog.accept())
    await payment.getByRole('button', { name: 'Refund', exact: true }).click()
    // Square finishes a refund a moment after it is asked, so either is right.
    await payment.locator('summary').click()
    await landed(page, () => expect(payment.locator('.steps')).toContainText(/Refunded|Refund asked for/, { timeout: 30_000 }))
    await signOut(page)
  })
})
