[Documentation](../README.md) › [Administrator Guide](README.md)

# Recycle bin

Deleting a record hides it. The row stays in the database with the time of its
deletion on it, which is why a deleted record vanishes from every list, search
and report without anything being erased. **Setup › Recycle Bin** is where that
half of the database is visible, and it is administrators only — a deleted
record is invisible to everyone else.

![The recycle bin](../images/admin-recycle-bin.png)

## One row per delete

Deleting a record can take others with it: a person's interactions go when the
person does, because the relationship says
[cascade](relationships.md). The bin lists the record somebody deleted, not
every row that delete removed, and says how many went along — *with 2 related
records*. The related ones never appear on their own, since restoring an
interaction whose person is still deleted would put it nowhere.

## Restoring

**Restore** undoes that delete: the record and everything it took. The records
come back with the values they had, they return to search and to their lists,
and their attached files come back with them.

One thing a restore does not undo. Where a relationship says *set null* rather
than *cascade*, deleting the parent leaves the children alone and only clears
the link — a task's Person field empties when that person is deleted. Restoring
the person puts the person back but leaves those fields empty, because nothing
records what they used to point at. [Field history](field-history.md) does, if
you need to put them back by hand.

## Deleting for good

**Delete for good** is the only action in Mission Flow that erases anything. It
removes the records, their search entries, and any files attached to them and
to no other record. Nothing brings them back afterwards, so it asks first, and
the fact of it is recorded in the [audit log](audit-log.md) with the number of
records it removed.

You need it for a request to erase someone's data. You do not need it for
housekeeping — a deleted record costs a row, and a database keeps rows cheaply.

## What deleting a record no longer does

Files attached to a deleted record stay in the database until the record is
purged. They are unreadable in the meantime: a file is readable through the
records it is attached to, and a deleted record is not readable by anyone. This
is why a restored record still has its attachments.
