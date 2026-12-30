// PayPal: takes payments on MissionFlow forms through PayPal Checkout.
//
// MissionFlow adds the app's client ID and secret to every request, so
// this code never sees them. A payment is a PayPal order: the payer
// approves it on PayPal's page, then check() captures it, which is when
// the money moves.
import { connections, http } from "mission-flow"

interface PayPalError { name?: string; message?: string; details?: { issue?: string; description?: string }[] }

/** PayPal's API for the mode the connection is set to. */
function base(): string {
  return connections.get("paypal").settings.mode === "live" ? "https://api-m.paypal.com" : "https://api-m.sandbox.paypal.com"
}

/** Calls PayPal and returns its answer, or throws what PayPal said. */
function call(method: string, path: string, body?: unknown, requestId?: string): any {
  const headers: Record<string, string> = { "Content-Type": "application/json", Prefer: "return=representation" }
  // The same request id makes PayPal do the work once, however often asked.
  if (requestId) headers["PayPal-Request-Id"] = requestId
  const answer = http.fetch(base() + path, {
    connection: "paypal", method, headers, body: body === undefined ? undefined : JSON.stringify(body),
  })
  const json = answer.body ? answer.json() : {}
  if (!answer.ok) {
    const e = json as PayPalError
    const detail = e.details?.[0]
    throw new Error(`PayPal said ${answer.status}: ${detail?.issue ?? e.name ?? ""} ${detail?.description ?? e.message ?? ""}`.trim())
  }
  return json
}

/** The order's first capture, once it has one. */
/** Where one PayPal order is. */
const orderPath = (id: string) => `/v2/checkout/orders/${encodeURIComponent(id)}`

function captureOf(order: any): any {
  return order?.purchase_units?.[0]?.payments?.captures?.[0]
}

export const verify = {
  // Says which PayPal account the keys belong to. PayPal has no call that
  // just answers that, so this makes a test order and reads who it pays.
  // Nobody approves it, so PayPal drops it after a few hours.
  paypal() {
    const order = call("POST", "/v2/checkout/orders", {
      intent: "CAPTURE",
      purchase_units: [{ description: "MissionFlow key check", amount: { currency_code: "USD", value: "1.00" } }],
    })
    const payee = order.purchase_units?.[0]?.payee ?? {}
    if (!payee.merchant_id) throw new Error("PayPal didn't say which account the keys belong to")
    return { id: payee.merchant_id, name: payee.email_address ?? payee.merchant_id }
  },
}

export const payments = {
  start(p: { actionId: string; amount: string; currency: string; description: string; returnUrl: string; cancelUrl: string }) {
    const order = call("POST", "/v2/checkout/orders", {
      intent: "CAPTURE",
      purchase_units: [{
        custom_id: p.actionId,
        // PayPal refuses a second order with the same invoice id, so one
        // payment can't be taken twice.
        invoice_id: p.actionId,
        description: p.description,
        amount: { currency_code: p.currency, value: p.amount },
      }],
      payment_source: { paypal: { experience_context: {
        return_url: p.returnUrl, cancel_url: p.cancelUrl, user_action: "PAY_NOW", shipping_preference: "NO_SHIPPING",
      } } },
    }, p.actionId)
    const link = (order.links ?? []).find((l: { rel: string }) => l.rel === "payer-action" || l.rel === "approve")
    if (!link) throw new Error("PayPal gave no page for the payer to approve the payment")
    return { externalId: order.id, redirectUrl: link.href }
  },

  check(p: { externalId: string }) {
    let order = call("GET", orderPath(p.externalId))
    if (order.status === "APPROVED") {
      // The payer approved it: take the money.
      order = call("POST", `${orderPath(p.externalId)}/capture`, {}, `capture-${p.externalId}`)
    }
    const unit = order.purchase_units?.[0] ?? {}
    const capture = captureOf(order)
    const status = order.status === "VOIDED" ? "cancelled"
      : order.status !== "COMPLETED" || !capture ? "pending"
      : ({ COMPLETED: "completed", PARTIALLY_REFUNDED: "completed", PENDING: "pending", REFUNDED: "refunded",
          DECLINED: "failed", FAILED: "failed" } as Record<string, string>)[capture.status] ?? "pending"
    const amount = capture?.amount ?? unit.amount ?? {}
    return { status, externalId: order.id, amount: amount.value, currency: amount.currency_code, accountId: unit.payee?.merchant_id }
  },

  refund(p: { externalId: string }) {
    const capture = captureOf(call("GET", orderPath(p.externalId)))
    if (!capture) throw new Error("PayPal has no captured payment for this order")
    const refund = call("POST", `/v2/payments/captures/${encodeURIComponent(capture.id)}/refund`, {}, `refund-${capture.id}`)
    return { status: refund.status === "COMPLETED" ? "refunded" : "pending" }
  },
}

export const webhooks = {
  // PayPal calls this when an order is approved, a capture completes, or a
  // refund is made. MissionFlow then asks PayPal about the order itself.
  paypal(hook: { headers: Record<string, string>; body: string }) {
    const event = JSON.parse(hook.body)
    const webhookId = connections.get("paypal").settings.webhookId
    if (webhookId) {
      const checked = call("POST", "/v1/notifications/verify-webhook-signature", {
        auth_algo: hook.headers["paypal-auth-algo"],
        cert_url: hook.headers["paypal-cert-url"],
        transmission_id: hook.headers["paypal-transmission-id"],
        transmission_sig: hook.headers["paypal-transmission-sig"],
        transmission_time: hook.headers["paypal-transmission-time"],
        webhook_id: webhookId,
        webhook_event: event,
      })
      if (checked.verification_status !== "SUCCESS") throw new Error("the webhook's signature isn't PayPal's")
    }
    const resource = event.resource ?? {}
    const order = resource.supplementary_data?.related_ids?.order_id
      ?? (String(event.event_type ?? "").startsWith("CHECKOUT.ORDER.") ? resource.id : undefined)
    return { externalIds: order ? [order] : [] }
  },
}
