---
layout: "doc"
title: "The event feed"
source: "docs/integrations/events.md"
---

[Documentation](../) › [Integrations](./)

# The event feed

Every record change (create, update, or delete) adds one row to the end of an
event log. Integrations read that log by cursor.

```
GET /api/events?after=0&limit=100
Authorization: Bearer mf_...
```

```json
{
  "events": [
    {
      "id": 4127,
      "occurredAt": "2026-03-04T10:15:22Z",
      "object": "transaction",
      "type": "updated",
      "recordId": "0f3c...",
      "actorKind": "user",
      "actorId": "9a11...",
      "data": { "amount": 500, "stage": "received", "person": "7bd2..." },
      "prior": { "stage": "committed" }
    }
  ],
  "cursor": 4127,
  "hasMore": false
}
```

Store `cursor` and pass it back as `after` the next time you ask. That's all
there is to it.

## What each event holds

| Field | Meaning |
| --- | --- |
| `id` | Position in the log. It goes up, but not always by one, so use it as a cursor, not a count. |
| `type` | `created`, `updated`, or `deleted` |
| `data` | The record **after** the change. For a delete, its final state. |
| `prior` | Previous values of **only the fields that changed**. Present on updates only. |
| `actorKind` | Who made the change: `user`, `guest` (someone filling in a form), or `system` (MissionFlow itself). |
| `actorId` | The user who made the change. Left out when nobody was signed in. |
| `viaPlugin` | The ID of the plugin a user made the change through. Left out otherwise. |

`data` includes formula fields, worked out the same way as when you read a
record, so it matches what `GET /api/records/:object/:id` would return.
[Encrypted fields](../admin/fields.html#encrypted-fields) arrive decrypted, the
same as when you read a record. They're stored encrypted in the feed's table.

An update that changes nothing adds no event.

## Form entries

New [form](../admin/forms.html) entries, status changes, and deleted entries are
in the same feed, under the object name `formEntry`, so an integration can act
on a sign-up the moment it arrives. Ask for only these with `object=formEntry`.

```json
{
  "id": 4130,
  "occurredAt": "2026-03-04T10:16:02Z",
  "object": "formEntry",
  "type": "updated",
  "recordId": "5d1e...",
  "actorKind": "user",
  "actorId": "9a11...",
  "data": {
    "formId": "8ec1...",
    "form": "family-sign-up",
    "status": "In review",
    "submittedAt": "2026-03-04T10:15:40Z",
    "answers": { "yourName": "Ann Lee", "children": [{ "childName": "Bo", "age": 7 }] }
  },
  "prior": { "status": "New" }
}
```

| Field | Meaning |
| --- | --- |
| `type` | `created` when the form is sent, `updated` when the status moves, `deleted` when an administrator deletes the entry |
| `recordId` | The entry's ID |
| `actorKind` | `guest` for a new entry, `user` for a status move or delete |
| `data.form` | The form's link name. `data.formId` stays the same if the link changes |
| `data.answers` | Keyed by each question's name, as shown in the form builder |
| `prior` | On a status move, the old status |

Only a token belonging to an administrator gets these events, even though
[user groups a form shares entries with](../admin/forms.html#who-sees-entries) can see them
in the app.

## Filtering the feed

| Parameter | Effect |
| --- | --- |
| `after` | Return events after this ID. Leave it out, or use `0`, to start from the oldest event still kept. |
| `limit` | 1 to 1000, default 100 |
| `object` | Comma-separated API names: `object=transaction,person`, or `formEntry` |
| `type` | Comma-separated: `type=created,updated` |

`GET /api/events/cursor` returns the newest ID you can read, for an integration
that wants to start from *now* rather than read every event still kept.

## What a token sees in the feed

A token sees exactly what its user would see. MissionFlow leaves an event out
of the feed when the token's profile can't read the object. On a `private`
object, it also leaves out records the token's user doesn't own, unless their
profile has View All or Modify All, or an
[access rule](../admin/access-rules.html) shares the record with them. It removes
hidden fields from both `data` and `prior`.

The cursor still moves past events left out, so a filtered-out event never
holds up the feed.

## Two things to know

**Events become readable after a short delay.** The log's IDs come from a
database counter, which hands them out in the order requests arrive. But saves
can finish out of order, so ID 101 can land before ID 100. So MissionFlow holds
back an event until it's a few seconds old, by which time anything with a lower
ID has settled. Without this, an integration could step over an event and never
see it again. The delay is `EVENT_LAG_SECONDS`, default 5.

The delay is a promise about saves, so it has to be longer than the slowest
one. Sometimes a save takes longer than the delay between recording its change
and finishing, usually a delete that takes thousands of other records with it.
An integration that checked the feed while that save ran can step over its
event, and that event is then never delivered. The server times every save and
logs a warning naming the save when one takes longer than the delay. So watch
the log and raise `EVENT_LAG_SECONDS` above the slowest save you see. Raising
it only makes events arrive later.

If you can't afford to miss an event at all, treat the feed as a nudge rather
than the record. Read the records it names again through the API, and check
your copy against the object itself from time to time.

**The log deletes old events.** It keeps them for `EVENT_RETENTION_DAYS`,
default 7. An integration offline longer than that has to copy everything again
from the record API rather than catch up. The log is a delivery queue. For
permanent history, see [Field history](../admin/field-history.html) and the
[Audit log](../admin/audit-log.html).

## Deletes that take other records with them

Deleting a record that others point to adds an event for every record the
delete touched, not just the one deleted: `deleted` for each record deleted
with it, and `updated` for each record whose lookup was cleared. So an
integration keeping a copy of MissionFlow elsewhere never ends up with records
pointing at nothing.

## Checking the feed from an automation platform

Every platform has the same three pieces: a schedule, a stored cursor, and an
HTTP request.

| Platform | Schedule | Where the cursor lives |
| --- | --- | --- |
| Windmill | Scheduled script | `getState` / `setState` |
| n8n | Schedule Trigger | Workflow static data |
| Power Automate | Recurrence | Connector or variable state |
| Cron and a script | `cron` | A file or a database row |

Check every minute or two. There's no limit on how often, but there's nothing
to gain from checking more often than the delay.

---

Next: [API tokens](api-tokens.html)
