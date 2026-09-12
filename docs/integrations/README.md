# Integrations

Mission Flow does not push to a webhook per automation. It keeps an **event
log** — an append-only feed of every record change — and integrations read it
with a cursor.

That means one connection per integration, not one per automation. Windmill,
n8n, Power Automate, Zapier and a hand-written script all consume the same feed
the same way, and adding an automation on their side needs no configuration
here.

| | |
| --- | --- |
| [The event feed](events.md) | Polling by cursor, filters, payload shape |
| [API tokens](api-tokens.md) | Issuing and revoking integration credentials |

## Why a log and not webhooks

A webhook has to be registered, retried, and monitored per destination, and a
destination that is down loses events unless the sender keeps a queue anyway. A
log inverts it: the queue *is* the interface. If a consumer is offline for an
hour it resumes from the cursor it last stored and catches up. Nothing needs to
be retried, and nothing needs to know how many automations are on the other end.

The cost is latency — a consumer sees a change on its next poll rather than
immediately. For CRM automation, seconds do not matter.

## What the log is not

The event log is **pruned** (seven days by default). It is a delivery queue.

Permanent history is a separate thing, kept in separate tables so retention,
indexing and access can differ. See the administrator guide for field history
and the audit log.
