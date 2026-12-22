// A pretend Square, on this machine: just the parts of its API our Square
// plugin calls, and a checkout page with one button. The plugin, the
// server and the screens are the real ones; only Square's side is made up,
// so this shows that MissionFlow asks for the right things, not that
// Square would answer the same way. The gift shop test does that, against
// Square's own sandbox.
import { randomUUID } from 'node:crypto'
import { type IncomingMessage, createServer } from 'node:http'
import type { AddressInfo } from 'node:net'
import type { BrowserContext } from '@playwright/test'

interface Money { amount: number; currency: string }
interface Order { id: string; price: Money; name: string; back: string; paymentId?: string; refunded: number }

export const TOKEN = 'stand-in-token'
const MERCHANT = 'STAND-IN-MERCHANT'
const LOCATION = 'STAND-IN-LOCATION'
const CHECKOUT = 'https://sandbox.square.link/'

export interface SquareStandIn {
  url: string
  /** Refunds asked for, in cents, in order. */
  refunds: Money[]
  /** Opens Square's checkout page in this browser when it is sent there. */
  serveCheckout(context: BrowserContext): Promise<void>
  stop(): Promise<void>
}

async function read(req: IncomingMessage) {
  let text = ''
  for await (const chunk of req) text += chunk
  return text ? JSON.parse(text) : {}
}

export async function startSquare(): Promise<SquareStandIn> {
  const orders = new Map<string, Order>()
  const refunds: Money[] = []
  const paidBy = (paymentId: string) => [...orders.values()].find((o) => o.paymentId === paymentId)

  async function answer(req: IncomingMessage): Promise<object | undefined> {
    const path = decodeURIComponent(new URL(req.url!, 'http://x').pathname)
    const last = path.split('/').pop()!
    if (path === '/v2/merchants/me') return { merchant: { id: MERCHANT, business_name: 'Stand-in Arts', main_location_id: LOCATION } }
    if (path === `/v2/locations/${LOCATION}`) return { location: { id: LOCATION, merchant_id: MERCHANT } }
    if (req.method === 'POST' && path === '/v2/online-checkout/payment-links') {
      const asked = await read(req)
      const order: Order = {
        id: `ORDER-${randomUUID()}`, price: asked.quick_pay.price_money, name: asked.quick_pay.name,
        back: asked.checkout_options.redirect_url, refunded: 0,
      }
      orders.set(order.id, order)
      return { payment_link: { order_id: order.id, url: CHECKOUT + order.id } }
    }
    if (req.method === 'POST' && path === '/v2/refunds') {
      const asked = await read(req)
      const order = paidBy(asked.payment_id)
      if (!order) return undefined
      order.refunded += asked.amount_money.amount
      refunds.push(asked.amount_money)
      return { refund: { id: randomUUID(), status: 'COMPLETED' } }
    }
    if (path.startsWith('/v2/orders/')) {
      const order = orders.get(last)
      return order && { order: { id: order.id, state: 'OPEN', tenders: order.paymentId ? [{ payment_id: order.paymentId }] : [] } }
    }
    if (path.startsWith('/v2/payments/')) {
      const order = paidBy(last)
      return order && {
        payment: {
          id: last, status: 'COMPLETED', amount_money: order.price, location_id: LOCATION,
          refunded_money: { amount: order.refunded, currency: order.price.currency },
        },
      }
    }
    return undefined
  }

  const server = createServer(async (req, res) => {
    const send = (status: number, body: object) => res.writeHead(status, { 'Content-Type': 'application/json' }).end(JSON.stringify(body))
    const refuse = (status: number, code: string, detail: string) => send(status, { errors: [{ code, detail }] })
    try {
      if (req.headers['x-meant-for'] !== 'connect.squareupsandbox.com') return refuse(404, 'NOT_FOUND', `not Square's sandbox: ${req.headers['x-meant-for']}`)
      if (req.headers.authorization !== `Bearer ${TOKEN}`) return refuse(401, 'UNAUTHORIZED', 'This request could not be authorized.')
      const body = await answer(req)
      return body ? send(200, body) : refuse(404, 'NOT_FOUND', `${req.method} ${req.url}`)
    } catch (e) {
      return refuse(500, 'STAND_IN_FAILED', String(e))
    }
  })
  await new Promise<void>((done) => server.listen(0, '127.0.0.1', done))

  return {
    url: `http://127.0.0.1:${(server.address() as AddressInfo).port}`,
    refunds,
    async serveCheckout(context) {
      await context.route(`${CHECKOUT}**`, async (route) => {
        const address = new URL(route.request().url())
        const order = orders.get(address.pathname.slice(1))
        if (!order) return route.fulfill({ status: 404, body: 'No such order' })
        // The button comes back here with ?paid, and the payer is sent home.
        if (address.searchParams.has('paid')) {
          order.paymentId ??= `PAYMENT-${randomUUID()}`
          return route.fulfill({ contentType: 'text/html', body: `<!doctype html><script>location.replace(${JSON.stringify(order.back)})</script>` })
        }
        return route.fulfill({
          contentType: 'text/html',
          body: `<!doctype html><html lang="en"><title>Checkout</title><h1>${order.name}</h1>
            <p>${(order.price.amount / 100).toFixed(2)} ${order.price.currency}</p><a href="?paid">Pay</a></html>`,
        })
      })
    },
    stop: () => new Promise((done) => { server.close(() => done()); server.closeAllConnections() }),
  }
}
