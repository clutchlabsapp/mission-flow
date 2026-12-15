# The event feed

Every record change — create, update, delete — appends one row to an event log.
Integrations read that log by cursor.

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
      "object": "Transaction",
      "type": "updated",
      "recordId": "0f3c...",
      "actorId": "9a11...",
      "data": { "amount": 500, "stage": "received", "person": "7bd2..." },
      "prior": { "stage": "committed" }
    }
  ],
  "cursor": 4127,
  "hasMore": false
}
```

Store `cursor` and pass it back as `after` on the next poll. That is the whole
protocol.

## The payload

| Field | Meaning |
| --- | --- |
| `id` | Position in the log. Increases, but not by one — use it as a cursor, not a count. |
| `type` | `created`, `updated` or `deleted` |
| `data` | The record **after** the change. For a delete, its final state. |
| `prior` | Previous values of **only the fields that changed**. Present on updates only. |
| `actorId` | The user who made the change. Null for changes with no signed-in actor. |

`data` includes formula fields, computed the same way a record read computes
them, so the payload matches what `GET /api/records/:object/:id` would return.
[Encrypted fields](../admin/fields.md#encrypted-fields) arrive decrypted, the
same as a record read; they are stored encrypted in the feed's table.

An update that changes nothing emits no event.

## Form entries

New [form](../admin/forms.md) entries, status changes and deleted entries are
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
| `recordId` | The entry's id |
| `actorKind` | `guest` for a new entry, `user` for a status move or delete |
| `data.form` | The form's link name; `data.formId` stays the same if the link changes |
| `data.answers` | Keyed by each question's name, as shown in the form builder |
| `prior` | On a status move, the old status |

Only a token belonging to an administrator receives these events, even
though [chosen profiles](../admin/forms.md#who-sees-entries) can see a
form's entries in the app.

## Filtering

| Parameter | Effect |
| --- | --- |
| `after` | Return events after this id. Omit or `0` to start from the beginning of the retained window. |
| `limit` | 1–1000, default 100 |
| `object` | Comma-separated API names: `object=Transaction,Person`, or `formEntry` |
| `type` | Comma-separated: `type=created,updated` |

`GET /api/events/cursor` returns the newest readable id, for a consumer that
wants to start from *now* rather than replay the retained window.

## Permissions

A token sees exactly what its user would see. Events are dropped from the feed
when the token's profile cannot read the object, when the record is on a
`private` object and the token's user does not own it, and hidden fields are
stripped from both `data` and `prior`.

The cursor still advances past dropped events, so a filtered-out event never
stalls the feed.

## Two things to know

**Events become readable after a short delay.** The log's ids come from a
database sequence, which hands them out in request order — but transactions
commit out of order, so id 101 can land before id 100. An event is therefore
withheld until it is a few seconds old, by which time anything with a lower id
has settled. Without this a consumer could step over an event and never see it
again. The window is `EVENT_LAG_SECONDS`, default 5.

The window is a promise about writes, so it has to be bigger than the slowest
one. A save that takes longer than the window between recording its change and
committing — a delete cascading through thousands of children is the realistic
case — can still be stepped over by a consumer that polled while it ran, and
that event is then never delivered. The server measures every write and logs a
warning naming the save when one outruns the window, so the answer is to watch
the log and raise `EVENT_LAG_SECONDS` above the slowest write you see. Raising
it costs only delivery latency.

If you cannot afford to miss an event at all, treat the feed as a prompt rather
than the record: re-read the records it names through the API, and reconcile
periodically against the object itself.

**The log is pruned.** `EVENT_RETENTION_DAYS`, default 7. A consumer offline
longer than that has to resync from the record API rather than catch up. The
log is a delivery queue — for permanent history, see field history and the
audit log.

## Cascades

Deleting a record that others reference emits an event for every record the
cascade touched, not just the one deleted: `deleted` for each cascaded child,
`updated` for each child whose lookup was cleared. An integration mirroring
Mission Flow elsewhere will not silently orphan the children.

## Polling from an automation platform

Every platform has the same three pieces: a schedule, a stored cursor, and an
HTTP call.

| Platform | Schedule | Where the cursor lives |
| --- | --- | --- |
| Windmill | Scheduled script | `getState` / `setState` |
| n8n | Schedule Trigger | Workflow static data |
| Power Automate | Recurrence | Connector or variable state |
| Cron + script | `cron` | A file or a row |

Poll every minute or two. There is no rate limit, but there is also nothing to
gain from polling faster than the lag window.
