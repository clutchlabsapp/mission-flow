// Square: takes payments on MissionFlow forms through Square's online
// checkout.
//
// MissionFlow adds the access token to every request, so this code never
// sees it. A payment is a Square payment link: the payer pays on Square's
// page, which pays the link's order.
import { connections, http } from "mission-flow"

interface SquareError { code?: string; detail?: string; field?: string }
interface Money { amount?: number; currency?: string }

/** Square's API for the mode the connection is set to. */
function base(): string {
  return connections.get("square").settings.mode === "live" ? "https://connect.squareup.com" : "https://connect.squareupsandbox.com"
}

/** Calls Square and returns its answer, or throws what Square said. */
function call(method: string, path: string, body?: unknown): any {
  const answer = http.fetch(base() + path, {
    connection: "square", method,
    headers: { "Content-Type": "application/json", "Square-Version": "2024-10-17" },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  const json = answer.body ? answer.json() : {}
  if (!answer.ok) {
    const e: SquareError = json.errors?.[0] ?? {}
    throw new Error(`Square said ${answer.status}: ${e.code ?? ""} ${e.detail ?? ""}`.trim())
  }
  return json
}

/** "12.34" as Square's smallest unit, 1234. Every currency here has cents. */
function cents(amount: string): number {
  const [whole, part = ""] = amount.split(".")
  return Number(whole) * 100 + Number((part + "00").slice(0, 2))
}

/** Square's 1234 as "12.34". */
function text(m: Money | undefined): string | undefined {
  if (m?.amount === undefined) return undefined
  const s = String(m.amount).padStart(3, "0")
  return `${s.slice(0, -2)}.${s.slice(-2)}`
}

/** The location payments go to: the one set, or the account's main one. */
function location(): string {
  const set = connections.get("square").settings.locationId
  if (set) return set
  const id = call("GET", "/v2/merchants/me").merchant?.main_location_id
  if (!id) throw new Error("Square has no main location for this account; set a Location ID")
  return id
}

export const verify = {
  // Says which Square account the token belongs to.
  square() {
    const merchant = call("GET", "/v2/merchants/me").merchant ?? {}
    if (!merchant.id) throw new Error("Square didn't say which account the token belongs to")
    // A location set by hand must be this account's.
    const set = connections.get("square").settings.locationId
    if (set && call("GET", `/v2/locations/${encodeURIComponent(set)}`).location?.merchant_id !== merchant.id) {
      throw new Error(`location ${set} isn't one of this Square account's`)
    }
    return { id: merchant.id, name: merchant.business_name ?? merchant.id }
  },
}

export const payments = {
  start(p: { actionId: string; amount: string; currency: string; description: string; returnUrl: string; cancelUrl: string }) {
    const answer = call("POST", "/v2/online-checkout/payment-links", {
      // The same key makes Square make one link, however often asked.
      idempotency_key: p.actionId,
      quick_pay: {
        name: p.description.slice(0, 255),
        price_money: { amount: cents(p.amount), currency: p.currency },
        location_id: location(),
      },
      // Square has no cancel address: a payer who leaves just closes the page.
      checkout_options: { redirect_url: p.returnUrl },
      payment_note: `MissionFlow payment ${p.actionId}`,
    })
    const link = answer.payment_link ?? {}
    if (!link.order_id || !link.url) throw new Error("Square gave no checkout page for the payment")
    return { externalId: link.order_id, redirectUrl: link.url }
  },

  check(p: { externalId: string }) {
    const order = call("GET", `/v2/orders/${encodeURIComponent(p.externalId)}`).order ?? {}
    const tender = (order.tenders ?? [])[0]
    if (order.state === "CANCELED") return { status: "cancelled", externalId: order.id }
    if (!tender?.payment_id) return { status: "pending", externalId: order.id }
    const payment = call("GET", `/v2/payments/${encodeURIComponent(tender.payment_id)}`).payment ?? {}
    const paid = payment.amount_money as Money
    const refunded = (payment.refunded_money as Money)?.amount ?? 0
    const status = payment.status === "COMPLETED" ? (refunded > 0 && refunded >= (paid?.amount ?? 0) ? "refunded" : "completed")
      : ({ APPROVED: "pending", PENDING: "pending", CANCELED: "failed", FAILED: "failed" } as Record<string, string>)[payment.status] ?? "pending"
    // The account the money went to is the one that owns the location.
    const accountId = status === "completed"
      ? call("GET", `/v2/locations/${encodeURIComponent(payment.location_id)}`).location?.merchant_id
      : undefined
    return { status, externalId: order.id, amount: text(paid), currency: paid?.currency, accountId }
  },

  refund(p: { externalId: string }) {
    const order = call("GET", `/v2/orders/${encodeURIComponent(p.externalId)}`).order ?? {}
    const paymentId = (order.tenders ?? [])[0]?.payment_id
    if (!paymentId) throw new Error("Square has no payment for this order")
    const payment = call("GET", `/v2/payments/${encodeURIComponent(paymentId)}`).payment ?? {}
    const refund = call("POST", "/v2/refunds", {
      idempotency_key: `refund-${paymentId}`.slice(0, 45),
      payment_id: paymentId,
      amount_money: payment.amount_money,
      reason: "Refunded from MissionFlow",
    }).refund ?? {}
    // A refund starts pending and completes a moment later; the next check
    // sees it.
    return { status: refund.status === "COMPLETED" ? "refunded" : "pending" }
  },
}

export const webhooks = {
  // Square calls this when a payment, refund or order changes. The call
  // only names the order: MissionFlow then asks Square about it itself, so
  // a forged call can't mark anything paid.
  square(hook: { headers: Record<string, string>; body: string }) {
    const data = JSON.parse(hook.body).data ?? {}
    const object = data.object ?? {}
    const order = object.payment?.order_id ?? object.refund?.order_id
      ?? object.order_updated?.order_id ?? object.order_created?.order_id
    return { externalIds: order ? [order] : [] }
  },
}
