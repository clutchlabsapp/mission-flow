---
layout: "doc"
title: "Integrations"
source: "docs/integrations/README.md"
---

[Documentation](../) › Integrations

# Integrations

MissionFlow doesn't send a webhook (a message to another system's web
address) for each automation. It keeps an **event log**, a feed of every record
change where new events are only ever added at the end. Integrations read it
with a cursor, a marker that says how far they've read.

That means one connection for each integration, not one for each automation.
Windmill, n8n, Power Automate, Zapier, and a hand-written script all read the
same feed the same way, and adding an automation on their side needs no setup
here.

| | |
| --- | --- |
| [The event feed](events.html) | Checking for changes by cursor, filters, and what each event holds |
| [API tokens](api-tokens.html) | Issuing and revoking the credentials integrations sign in with |
| [Plugin endpoints](../admin/plugins.html#turning-on-a-plugins-endpoints) | Web addresses a plugin adds for other systems to call |

## Why a log and not webhooks

Each webhook has to be registered, sent again when it fails, and watched. A
system that's down loses events unless the sender keeps a queue anyway. A log
turns this around, because the queue *is* the way in. If an integration is
offline for an hour, it picks up from the cursor it last stored and catches up.
Nothing needs to be sent again, and nothing needs to know how many automations
are on the other end.

The cost is a short delay. An integration sees a change the next time it checks
rather than at once. For CRM automation, a few seconds don't matter.

## What the log isn't

MissionFlow **deletes old events** from the log (after 7 days, unless you
change it). It's a delivery queue, not a history.

Permanent history is separate, kept in its own tables so how long it's kept,
how it's indexed, and who can see it can differ. See
[Field history](../admin/field-history.html) and the
[Audit log](../admin/audit-log.html).

---

Next: [The event feed](events.html)
