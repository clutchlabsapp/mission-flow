---
layout: "doc"
title: "Field history"
source: "docs/admin/field-history.md"
---

[Documentation](../) › [Administrator guide](./)

# Field history

Every record carries a **History** list showing what changed, what it changed
from, who changed it, and when. MissionFlow keeps it forever and never trims
it.

![A record's History list showing a created entry and three field changes](../images/record-history.png)

*History sits at the bottom of every record's detail page, newest first.*

## What gets recorded

| Change | What MissionFlow stores |
| --- | --- |
| A record is created | One entry with the values it was created with |
| A tracked field changes | One entry per field: old value and new value |
| The record owner changes | One entry naming both users |
| A record is deleted | One entry with the record's final values |

An update that changes nothing records nothing. History ignores untracked
fields, so if a save changed only an untracked field, no history entry appears.

Deletes that take other records with them are recorded too. When deleting a
Group deletes its Memberships, each Membership gets its own deletion entry.

## Choosing what to track

**Tracking is on by default.** Every field is tracked unless you turn it off, on
the field's editor in the Object Manager.

![The field editor, with the Track history checkbox selected](../images/admin-field-editor.png)

*Track history sits with the other field settings, on by default.*

That default is on purpose. You can't rebuild history after the fact. If a
field wasn't tracked when it changed, that change is gone. Tracking a field
nobody asks about costs some disk space. *Not* tracking the field an auditor
asks about means you can't answer.

Turn tracking off for fields that change constantly and that nobody will ever
audit, such as a "last synced" time or a scratch note field.

**Formula fields are never tracked**, whatever the checkbox says. MissionFlow
works them out when a record is read and never stores them, so there's no
stored value to change. If you need history for a calculated result, store it
in a real field.

## Who can see it

The same rules as the record itself. To see a record's history, you must be
able to see the record. A field hidden from a profile is hidden from that
profile's history too, including inside the created and deleted entries.

## Telling history apart from the event feed

They look similar, and we kept them separate on purpose.

| | History | [Event feed](../integrations/events.html) |
| --- | --- | --- |
| Kept for | Ever | 7 days, then deleted |
| Read by | People, on a record | Integrations, by cursor |
| Holds | Only what changed | The whole record |
| Controlled by | Tracking on each field | Nothing. Every change goes in the feed |

Turning tracking off for a field does **not** hide it from the event feed. The
feed is how integrations stay in step with MissionFlow, so it needs every
change. Tracking decides what the audit trail keeps.

---

Next: [Audit log](audit-log.html)
