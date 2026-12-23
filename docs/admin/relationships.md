---
layout: "doc"
title: "Relationships"
source: "docs/admin/relationships.md"
---

[Documentation](../) › [Administrator guide](./)

# Relationships

Lookups between objects, and what happens to the records below a record when
someone deletes it.

A `reference` field is a lookup: a field that points to a record of another
object. If you know databases, it's a foreign key.

| Setting | What it does |
| --- | --- |
| References | Which object this points at. Permanent once set |
| Relationship name | Names the reverse direction, such as `transactions` on Person |
| On parent delete | What happens to this record when the referenced record is deleted |

**On parent delete** matters most, because it decides what a delete takes with
it:

| Setting | What it does | Use it for |
| --- | --- | --- |
| `setNull` | Clears the lookup, keeps the record | Optional context, such as Task → Initiative |
| `cascade` | Deletes this record too | Records that mean nothing alone, such as Membership |
| `restrict` | Blocks the delete and says why | Records that must never be left pointing at nothing, such as Transaction → Person |

When you delete a record, MissionFlow checks the setting on every record below
it, all in one step. If a `restrict` anywhere below blocks the delete, Mission
Flow undoes the whole delete, so nothing is left half-deleted.

To fill in a lookup, people type part of a record's name and pick it from the
list. Text that was only typed names no record, so the page won't save until
they pick one or clear the box.

A lookup can point at its own object (Initiative → Parent Initiative).

![The field editor showing a reference field with References, On parent delete and Relationship name](../images/admin-field-editor.png)

*Choosing the reference type shows the three settings that define the relationship.*

## Reading values through a lookup

A lookup isn't only a link. [Formula fields](formulas.html#reading-through-lookups)
can read values through it with a dot, up to three lookups deep:
`person.primaryGroup.city`. MissionFlow checks permissions again at every
step, so a related value the viewer can't see comes back blank rather than
leaking.

To count or total the records that point at a record, such as the signups
on a shift, add a [roll-up](fields.html#roll-ups) field to the record's object.

---

Next: [Formulas](formulas.html)
