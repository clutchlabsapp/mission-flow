# Square: a payment plugin built in to MissionFlow

Takes payments on MissionFlow forms through Square's online checkout. The
person pays on Square's own page, and MissionFlow keeps only Square's order
id, the amount and how it went. See
[Taking payments](../../../../../docs/admin/payments.md).

| Part | Where | What it does |
| --- | --- | --- |
| Connection | `mission-flow-plugin.json` | Asks for a Square access token, sandbox or live, and an optional location |
| Logic | `logic/index.ts` | Makes Square payment links, checks their orders, refunds them, and reads Square's webhooks |

## Setting it up

1. On [developer.squareup.com](https://developer.squareup.com), open your
   app's **Credentials** page, pick **Sandbox** or **Production** at the top,
   and copy the access token.
2. Square comes with MissionFlow, installed but turned off. Under **Setup ›
   Plugins**, find Square.
3. Open the plugin's **Connections**, pick the mode, paste the token, and
   save. MissionFlow checks it with Square and shows the Square account it
   belongs to. Leave **Location ID** blank to take payments at the account's
   main location.
4. Optional, so payments update straight away: under **Webhooks** in your
   Square app, add a subscription with the **Webhook address** shown in
   MissionFlow, for *payment.updated*, *refund.updated* and *order.updated*.
   Without one, MissionFlow's **Check payments** job asks Square every few
   minutes instead.
5. Click **Turn on**. From then, forms can take payments through Square.

## How it works

- **Checking keys** reads the account the token belongs to, and checks that
  a location set by hand is that account's.
- **Starting.** Each payment is a Square payment link for the amount
  MissionFlow sets, made with MissionFlow's payment id as its idempotency
  key, so asking twice makes one link. Square has no cancel address: a payer
  who leaves just closes the page, and the payment expires.
- **Checking** reads the link's order and its payment, and reports the
  amount and the account that owns the location it was paid to.
- **Refunds** give the whole payment back. Square finishes a refund a moment
  later, and the next check marks the payment refunded.
- **Webhooks** only name the order: MissionFlow then asks Square about it
  itself, so a forged call can't mark anything paid. That's why this plugin
  doesn't check Square's webhook signature.

In the sandbox, the payment link's page is a testing panel: click **Test
Payment** to pay.
