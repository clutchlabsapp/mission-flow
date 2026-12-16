[Documentation](../README.md) › [Administrator guide](README.md)

# Relationships

Lookups between objects, and what happens to the children when a parent is deleted.

`reference` is a lookup to another object — the equivalent of a foreign key.

| Setting | What it does |
| --- | --- |
| References | Which object this points at. Permanent once set |
| Relationship name | Names the reverse direction, e.g. `transactions` on Person |
| On parent delete | What happens to this record when the referenced record is deleted |

The delete constraint is the important one:

| Constraint | Behavior | Use it for |
| --- | --- | --- |
| `setNull` | Clears the lookup, keeps the record | Optional context, e.g. Task → Initiative |
| `cascade` | Deletes this record too | Junctions and children with no independent meaning, e.g. Membership |
| `restrict` | Blocks the delete and says why | Records that must not be silently orphaned, e.g. Transaction → Person |

Deleting a record evaluates every child object's constraint in one database
transaction. If a `restrict` anywhere in the tree fires, the whole delete is
rolled back — nothing is half-deleted.

A lookup can point at its own object (Initiative → Parent Initiative).

![The field editor showing a reference field with References, On parent delete and Relationship name](../images/admin-field-editor.png)

*Choosing the reference type reveals the three settings that define the relationship.*

## Reading values through a lookup

A lookup isn't only a link — [formula fields](formulas.md#reading-through-lookups)
can read values through it with a dot, up to three hops:
`person.primaryGroup.city`. Permissions are re-checked at every hop, so a
related value the viewer can't see comes back blank rather than leaking.

---

Next: [Formulas](formulas.md)
