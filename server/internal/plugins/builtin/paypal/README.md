# PayPal: a payment plugin built in to MissionFlow

Takes payments on MissionFlow forms through PayPal Checkout. The person pays
on PayPal's own page, and MissionFlow keeps only PayPal's order id, the
amount and how it went. See
[Taking payments](../../../../../docs/admin/payments.md).

| Part | Where | What it does |
| --- | --- | --- |
| Connection | `mission-flow-plugin.json` | Asks for a PayPal app's client ID and secret, sandbox or live, and an optional webhook ID |
| Logic | `logic/index.ts` | Starts PayPal orders, captures them once the payer approves, refunds them, and reads PayPal's webhooks |

## Setting it up

1. On [developer.paypal.com](https://developer.paypal.com), open **Apps &
   Credentials**, pick **Sandbox** or **Live**, and create an app. Copy its
   client ID and secret.
2. PayPal comes with MissionFlow, installed but turned off. Under **Setup ›
   Plugins**, find PayPal.
3. Open the plugin's **Connections**, pick the mode, paste the client ID and
   secret, and save. MissionFlow checks them with PayPal and shows the PayPal
   account they belong to.
4. Optional, so payments update straight away: in the PayPal app, add a
   webhook with the **Webhook address** shown in MissionFlow, for the events
   *Checkout order approved*, *Payment capture completed*, *Payment capture
   denied* and *Payment capture refunded*. Paste the webhook's ID into
   **Webhook ID** and save again. Without a webhook, MissionFlow's **Check
   payments** job asks PayPal every few minutes instead.
5. Click **Turn on**. From then, forms can take payments through PayPal.

## How it works

- **Checking keys.** PayPal has no call that just says whose keys they are,
  so the check makes a 1.00 USD order nobody approves and reads the account it
  pays. PayPal drops it after a few hours.
- **Starting.** Each payment is a PayPal order for the amount MissionFlow sets,
  with MissionFlow's payment id as the invoice id, so PayPal refuses to take
  the same payment twice.
- **Checking.** Once the payer approves the order, the check captures it,
  which is when the money moves, and reports the amount and the account it
  was paid to.
- **Refunds** give the whole capture back.
- **Webhooks** only name the order. With a webhook ID saved, each call is
  first checked as coming from PayPal.

The sandbox takes pretend payments. Log in with one of the sandbox's personal
test accounts, under **Testing Tools › Sandbox Accounts**, to pay.
