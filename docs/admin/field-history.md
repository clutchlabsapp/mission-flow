[Documentation](../README.md) › [Administrator Guide](README.md)

# Field history

Every record carries a **History** list showing what changed, what it changed
from, who changed it and when. It is kept permanently and never pruned.

![A record's History list showing a created entry, three field changes and an owner change](../images/record-history.png)

*History sits at the bottom of every record's detail page, newest first.*

## What gets recorded

| Change | What is stored |
| --- | --- |
| A record is created | One entry with the values it was created with |
| A tracked field changes | One entry per field: old value and new value |
| The record owner changes | One entry naming both users |
| A record is deleted | One entry with the record's final values |

An update that changes nothing records nothing. Untracked fields are ignored —
if the only thing a save changed was an untracked field, no history entry
appears.

Cascading deletes are recorded too: when deleting a Group deletes its
Memberships, each Membership gets its own deletion entry.

## Choosing what to track

**Tracking is on by default.** Every field is tracked unless you turn it off, on
the field's editor in the Object Manager.

![The field editor, with the Track history checkbox ticked](../images/admin-field-editor.png)

*Track history sits with the other field settings, on by default.*

That default is deliberate. History cannot be reconstructed after the fact — if
a field was untracked when it changed, that change is simply gone. The cost of
tracking a field nobody asks about is some disk; the cost of *not* tracking the
field an auditor asks about is that you cannot answer.

Turn tracking off for fields that change constantly and that nobody will ever
audit — a "last synced" stamp, a scratch note field.

**Formula fields are never tracked**, whatever the checkbox says. They are
calculated when a record is read and never stored, so there is no stored value
to have changed. If you need history for a calculated result, store it in a real
field.

## Who can see it

The same rules as the record itself. Seeing a record's history requires being
able to see the record, and a field hidden from a profile is hidden from that
profile's history too — including inside the created and deleted snapshots.

## History is not the event feed

They look similar and they are deliberately separate.

| | History | [Event feed](../integrations/events.md) |
| --- | --- | --- |
| Kept for | Ever | Seven days, then pruned |
| Read by | People, on a record | Integrations, by cursor |
| Holds | Only what changed | The whole record |
| Controlled by | Per-field tracking | Nothing — every change is published |

Turning tracking off for a field does **not** hide it from the event feed. The
feed is how integrations stay in sync and needs every change; tracking is about
what the audit trail keeps.
