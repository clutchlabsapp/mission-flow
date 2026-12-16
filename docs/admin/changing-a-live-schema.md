[Documentation](../README.md) › [Administrator guide](README.md)

# Changing a live schema

What you can change on an object that already holds records, what is refused, and why.

These are refused with an explanation. All of them protect data that already
exists.

| Change | Why it's blocked | What to do instead |
| --- | --- | --- |
| An object's API name | Every record, layout and report references it | Change the label; the API name is internal |
| A field's type | Stored values were written under the old type's rules | Add a new field, migrate the data, remove the old one |
| What a lookup references | Existing values point at records of the old object | Add a new lookup field |
| Deleting an object other objects reference | Their lookups would dangle | Remove those lookups first |
| A field named `id`, `ownerId`, `createdAt`, `updatedAt`, `createdBy`, `updatedBy`, `objectApiName` | These are real columns on the records table | Pick another name |
| A name field that doesn't exist, or is a multi-select | Records would have no title | Point it at a text, formula or auto-number field |
| A picklist with no values | Nothing could ever be selected | Add at least one |
| A required or unique formula field | The value isn't the user's to enter | Drop the flag |
| Encrypting a field a view filters, sorts, groups or totals on | The database can't compare encrypted values, so the view would break | Change those views first; the message names them |
| Encrypting a field that is unique, indexed, the name field, or not text-like | Those need values the database can compare | Drop the flag, or encrypt a different field — see [Encrypted fields](fields.md#encrypted-fields) |
| Encrypting any field while the server has no `ENCRYPTION_KEY` | There is nothing to encrypt with | Set the key and restart |

Two changes are allowed but lossy in a quieter way:

**Removing a field** stops showing it and stops writing it. The values stay in
the database — restoring the field with the same API name and type brings them
back. That is a deliberate escape hatch, not a guarantee; treat it as a way to
undo a mistake, not as a backup.

An encrypted field's values stay encrypted when it is removed; restore it as
encrypted to read them again.

**Deactivating an object** hides it from the app but keeps the records.

**Encrypting or decrypting a field** is allowed and rewrites every stored value
of it — records, history and the event feed — when the object is saved, so the
save takes longer the more records the object has.

---

Next: [Naming rules](naming.md)
