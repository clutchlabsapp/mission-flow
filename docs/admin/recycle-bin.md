---
layout: "doc"
title: "Recycle bin"
source: "docs/admin/recycle-bin.md"
---

[Documentation](../) › [Administrator guide](./)

# Recycle bin

Deleting a record hides it. The record stays in the database, marked with the
time it was deleted. So a deleted record vanishes from every list, search, and
report without anything being erased. **Setup › Recycle Bin** shows those
deleted records. Administrators can open it, and so can people with the
**Data model** [admin permission type](users-and-profiles.html#admin-permission-types),
who don't see the names of records they couldn't have opened. Nobody else can
see a deleted record.

![The recycle bin](../images/admin-recycle-bin.png)

## One row for each delete

Deleting a record can take others with it. A person's interactions go when the
person does, because the relationship is set to
[cascade](relationships.html). The bin lists the record somebody deleted, not
every record that delete removed, and says how many went with it, such as *with
2 related records*. The related records never appear on their own, because
restoring an interaction whose person is still deleted would put it nowhere.

## Restoring a record

**Restore** undoes that delete: the record and everything it took. The records
come back with the values they had, they return to search and to their lists,
and their attached files come back with them.

There's one thing a restore doesn't undo. Where a relationship is set to *set
null* rather than *cascade*, deleting the parent leaves the records below it
alone and only clears their lookup. For example, a task's Person field empties
when that person is deleted. Restoring the person puts the person back but
leaves those fields empty, because nothing in the bin records what they used to
point at. [Field history](field-history.html) does, if you need to put them back
by hand.

## Deleting for good

**Delete for good** is the only way to erase a record of your own objects. It
removes the records, their search entries, and any files attached to them and
to no other record. Nothing brings them back afterwards, so it asks first. The
[audit log](audit-log.html) records that it happened and how many records it
removed.

Some things skip the recycle bin and can't be brought back:
[removing a field](fields.html) erases its values, deleting a
[form](forms.html#deleting-a-form) or an entry erases the entries, and
[deleting a plugin](plugins.html#removing-a-plugin) erases its records.

Use **Delete for good** when someone asks you to erase their data. You don't need it to tidy
up, because a deleted record takes very little space.

## What happens to the files on a deleted record

Files attached to a deleted record stay in the database until the record is
deleted for good. Nobody can open them in the meantime, because a file opens
through the records it's attached to, and nobody can open a deleted record.
That's why a restored record still has its attachments.

---

Next: [Help pages](help-pages.html)
