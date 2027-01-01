---
layout: "doc"
title: "Taking payments"
source: "docs/admin/payments.md"
---

[Documentation](../) › [Administrator guide](./)

# Taking payments

A form can ask each person who fills it in to pay, such as for a ticket, a
fee or a gift. The payment goes through a payment service, such as PayPal or
Square, using a [plugin](plugins.html) that connects to it. PayPal and Square
plugins come with MissionFlow, installed but turned off.

MissionFlow never sees or keeps card or bank details. The person pays on the
payment service's own page. MissionFlow keeps only the service's id for the
payment, the amount, the currency and how it went.

## Setting it up

1. Under **Setup › Plugins**, find PayPal or Square, or install another
   plugin that takes payments. Its install screen says *Takes payments on
   forms*.
2. Open the plugin's **Connections** and save the keys from your payment
   service's dashboard. See [Saving keys](#saving-keys).
3. Click **Turn on**. Until the plugin is on and has keys, a form that takes
   payments through it doesn't accept entries, so nobody sends one they can't
   pay for.
4. Open the form in **Setup › Forms**. Under **Payment**, select **Ask each
   person to pay once their entry is saved**, then choose:

| Setting | What it does |
| --- | --- |
| **Take payments through** | The plugin that takes the payment |
| **Currency** | One of the currencies the plugin takes |
| **What they're paying for** | One line shown on the payment page, such as *Gala ticket* |
| **A fixed amount** | Everyone pays the same, such as 25.00 |
| **The amount in a question** | A Number or Amount of money question, such as a gift, or a [calculated](forms.html#calculated) question shown as money, such as a total. Both can have a least and a most |

![The Payment part of a form: Square, US dollars, Spring Gala tickets, and the amount taken from the form's total](../images/form-payment.png)

The form tells people what they will pay before they send it.

If a calculated total comes to zero, such as `IF(member, 0, 25)` for a member,
there's nothing to pay. The entry is saved, and the confirmation email goes at
once. To charge everyone something, set **At least**. A blank answer can make a
total zero too, so mark the questions the total reads as required.

## What the person sees

1. They fill the form in and send it. Their entry is saved.
2. They go to the payment service's page and pay there.
3. They come back to the form's page, which says **Paid, thank you**, or that
   the payment isn't finished, with a **Finish paying** button.

A form on another site sends people back to the form's own page on
MissionFlow, not to the other site.

The form's [confirmation email](forms.html#confirmation-email) waits until the
payment completes. Someone who never pays gets no confirmation.

## How MissionFlow knows a payment is real

A payment is only marked paid when MissionFlow asks the payment service
itself, using the saved keys. Nothing the person's browser or anyone else
sends can mark it paid.

- **MissionFlow sets the amount.** It works the amount out from the form,
  and the page never sends one.
- **It checks the amount and currency.** If the service reports a different
  amount or currency, the payment is held as **Needs a look**, and everyone
  who can manage plugins is emailed.
- **It checks the account.** Each payment remembers the account the keys
  belonged to when it started. If the keys now point at a different
  account, the payment is held as **Needs a look**.
- **It only sends people to the service.** If a plugin tries to send the
  payer anywhere but the payment service's own addresses, the payment
  fails before anyone pays.
- **Webhooks only say when to ask.** When the service calls MissionFlow's
  webhook address, MissionFlow asks the service about the payment again. It
  doesn't trust what the call says.

The **Check payments** [scheduled job](scheduled-jobs.html) asks about waiting
payments every minute at first, then every 15 minutes once they are an hour
old, in case a webhook never comes. A payment not finished within a day
expires.

## Saving keys

Saving a payment plugin's keys needs:

- [Two-step sign-in](users-and-profiles.html#require-two-step-sign-in) turned on
  for you, and your password and a code from your app each time.
- An [email account](email.html) set up to send, because everyone who holds the
  **Plugins and payments** type, administrators included, is emailed when keys
  are saved or removed.

MissionFlow checks the keys with the service before saving them, and shows
the account they belong to. If new keys belong to a different account, it
asks you to confirm the switch. The keys are encrypted and never shown again,
and the plugin's code never sees them.

If the service can call a webhook, the connection shows its **Webhook
address**. Paste it into the service's dashboard so payments update straight
away. The [desktop app](plugins.html#plugins-on-the-desktop-app) shows no address,
because services can't call it. Payments there update when MissionFlow next asks,
while the app is open.

## On the desktop app

PayPal and Square both work, but only at the computer MissionFlow is on, because
[forms aren't public there](../install/desktop.html). It suits taking a payment in
person: someone signed in opens the form and sends it, and the payer finishes on
PayPal's or Square's page in the same window. For people to pay from their own
phone or computer, run MissionFlow on a [server](../install/containers.html).

## Payments on entries

Open an entry in **Form entries** to see its payment:

| Status | Meaning |
| --- | --- |
| **Waiting for payment** | The person hasn't finished paying yet |
| **Paid** | The service confirmed the payment |
| **Needs a look** | The service reported something other than what was asked for. Check it in the service's dashboard |
| **Failed**, **Cancelled**, **Expired** | Nothing was paid |
| **Refunded** | The payment was given back |

**What happened** lists each step, such as when it was checked and what the
service said.

## Refunds

**Refund** gives a paid payment back in full, through the payment service.
Administrators can refund. So can people on a profile with **Refund
payments** selected under **Setup › Profiles**, for entries they can see. API
tokens can't refund. Each refund is recorded in the [audit log](audit-log.html).

A refund made in the service's own dashboard shows here too, once the
service tells MissionFlow or the scheduled check asks.

---

Next: [Plugins](plugins.html)
