---
layout: "doc"
title: "Changing a live schema"
source: "docs/admin/changing-a-live-schema.md"
---

[Documentation](../) › [Administrator guide](./)

# Changing a live schema

What you can change on an object that already holds records, what MissionFlow
refuses, and why.

## What MissionFlow refuses

MissionFlow refuses these changes, with a message saying why. Each one
protects data that already exists.

| Change | Why it's blocked | What to do instead |
| --- | --- | --- |
| An object's API name | Every record, layout, and report refers to it | Change the label. Users don't see the API name |
| A field's type | Stored values were written under the old type's rules | Add a new field, copy the data across, and remove the old one. [A plugin's update](plugins.html#updating-a-plugin) can make some of these changes itself |
| A field or rule that came with a plugin, or the names of its objects | The plugin's screens and code count on them | [Update the plugin](plugins.html#updating-a-plugin), or add a field of your own |
| Removing a field that a formula, view, form, rule, roll-up, or lookup uses | It would stop working | Change what uses it first. The message names each one |
| What a lookup points to | Existing values point at records of the old object | Add a new lookup field |
| Deleting an object that other objects' lookups point to | Their lookups would point at nothing | Remove those lookups first |
| A field named `id`, `ownerId`, `createdAt`, `updatedAt`, `createdBy`, `updatedBy`, or `objectApiName` | These are real columns on the records table | Pick another name |
| A name field that doesn't exist, or is a multi-select | Records would have no title | Point it at a text, formula, or auto-number field |
| A picklist with no values | Nobody could ever pick anything | Add at least one |
| A required or unique formula field | The value isn't the user's to enter | Deselect Required or Unique |
| Encrypting a field a view filters, sorts, summarizes by, or totals on | The database can't compare encrypted values, so the view would break | Change those views first. The message names them |
| Encrypting a field that is unique, indexed, the name field, or not text-like | Those need values the database can compare | Deselect that setting, or encrypt a different field. See [Encrypted fields](fields.html#encrypted-fields) |
| Encrypting any field while the server has no `ENCRYPTION_KEY` | There's no key to encrypt with | Set the key and restart |

## What MissionFlow allows, with a side effect

MissionFlow allows these changes, but each has a side effect worth knowing.

**Removing a field** deletes its values from every record when you save the
object, including records in the recycle bin. You can't undo it, and adding the
field again brings nothing back. If you may want the values later, export them
first.

**Renaming a field** moves its values to the new API name in every record.
Formulas, views, forms, layouts and everything else in MissionFlow that uses
the field follows. Integrations, plugins and import files are outside its
reach, so change the old name there yourself. **Rename** is beside the field on
the object's page. To change only what people see, edit the label instead.

Both rewrite every record on the object. On a large one that could lock the
database until it finishes, so nobody can save meanwhile.

**Deactivating an object** hides it from the app but keeps the records.

**Encrypting or decrypting a field** rewrites every stored value of it when you
save the object: in records, history, and the event feed. So the more records
the object has, the longer the save takes.

---

Next: [Branding](branding.html)
