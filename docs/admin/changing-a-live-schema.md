---
layout: "doc"
title: "Changing a live schema"
source: "docs/admin/changing-a-live-schema.md"
---

[Documentation](../) › [Administrator guide](./)

# Changing a live schema

What you can change on an object that already holds records, what Mission Flow
refuses, and why.

Mission Flow refuses these changes, with a message saying why. Each one
protects data that already exists.

| Change | Why it's blocked | What to do instead |
| --- | --- | --- |
| An object's API name | Every record, layout, and report refers to it | Change the label. Users don't see the API name |
| A field's type | Stored values were written under the old type's rules | Add a new field, copy the data across, and remove the old one |
| What a lookup points to | Existing values point at records of the old object | Add a new lookup field |
| Deleting an object that other objects' lookups point to | Their lookups would point at nothing | Remove those lookups first |
| A field named `id`, `ownerId`, `createdAt`, `updatedAt`, `createdBy`, `updatedBy`, or `objectApiName` | These are real columns on the records table | Pick another name |
| A name field that doesn't exist, or is a multi-select | Records would have no title | Point it at a text, formula, or auto-number field |
| A picklist with no values | Nobody could ever pick anything | Add at least one |
| A required or unique formula field | The value isn't the user's to enter | Untick Required or Unique |
| Encrypting a field a view filters, sorts, summarizes by, or totals on | The database can't compare encrypted values, so the view would break | Change those views first. The message names them |
| Encrypting a field that is unique, indexed, the name field, or not text-like | Those need values the database can compare | Untick that setting, or encrypt a different field. See [Encrypted fields](fields.html#encrypted-fields) |
| Encrypting any field while the server has no `ENCRYPTION_KEY` | There's no key to encrypt with | Set the key and restart |

Mission Flow allows these changes, but each has a side effect worth knowing.

**Removing a field** stops showing it and stops writing it. The values stay in
the database, and restoring the field with the same API name and type brings
them back. We left that in on purpose as a way to undo a mistake, but we don't
promise it. Don't treat it as a backup.

An encrypted field's values stay encrypted when you remove it. Restore it as
encrypted to read them again.

**Deactivating an object** hides it from the app but keeps the records.

**Encrypting or decrypting a field** rewrites every stored value of it when you
save the object: in records, history, and the event feed. So the more records
the object has, the longer the save takes.

---

Next: [Naming rules](naming.html)
