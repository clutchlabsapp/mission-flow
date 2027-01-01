---
layout: "doc"
title: "Importing records"
source: "docs/admin/importing.md"
---

[Documentation](../) › [Administrator guide](./)

# Importing records

**Setup › Import** loads a CSV (comma-separated values) file into one object.
It's how you move your records in from a spreadsheet, or from whatever system
you're leaving.

Importing takes the **Data model**
[admin permission type](users-and-profiles.html#admin-permission-types), because one import
can change thousands of records. It also follows the person's own permissions:
a row they couldn't have saved by hand fails.

## Choosing the file

Pick the object first, then the file. Select **First row is a header** when row
one holds column names rather than a record. It starts selected, because almost
every export has one.

Files exported from Excel, Google Sheets, and LibreOffice all work. Quoted
fields keep their commas, quotes, and line breaks. MissionFlow also handles
Windows line endings, the hidden mark some programs put at the start of a file,
and files from European versions of Excel that use semicolons instead of
commas. You can import up to 5,000 rows and 10 MB in one go.

## Mapping the columns

![Mapping columns to fields](../images/admin-import.png)

Every column goes to one field, or to **Ignore this column**. MissionFlow
matches headings to fields by name first, so *First Name*, *first_name*, and
*firstname* all find `firstName`. Most files arrive with most columns already
mapped. An asterisk marks required fields.

Two column types are worth knowing about:

- **A lookup** (Person, Group, Initiative) takes either a record's ID or its
  **name**. A name is what a spreadsheet actually holds, so `Riverside School`
  finds that group. A name that matches no record is an error for that row, and
  so is a name two records share. An import that guessed would be worse than one
  that stops.
- **A multi-select** takes several values separated by semicolons.

The import doesn't offer formula, roll-up, and auto-number fields, because the
app works those out.

## Creating or updating records

**Always create new records** is the default. Every row becomes a record.

Choose **Match on …** instead, and a row whose value already exists updates
that record rather than adding a second one. The field has to be one you're
importing, such as an email address, a membership number, or a code from the
old system. A value that matches two records fails that row and says so. You
can't match on an [encrypted field](fields.html#encrypted-fields), because the
database can't compare its values, so it isn't offered.

### Updating records by their ID

A [view's export](../guide/finding-and-summarizing.html#export-to-a-spreadsheet)
starts with a **Record ID** column. Change the other columns in a spreadsheet,
then import the file into the same object. MissionFlow maps a heading of *ID*
or *Record ID* to **Record ID** for you.

A row with an ID updates the record it names. A row with a blank ID adds a new
record, or updates the record it matches if you chose **Match on …**. An ID
that names no record of this object fails that row, rather than adding a new
one. That happens when the record is in the recycle bin, or when the file came
from another object's view. The app gives out IDs, so you can't choose one for
a new record.

## Check before you import

![The result of a check](../images/admin-import-check.png)

**Check** runs the whole import, including validation rules, unique fields, and
lookups, and then throws the results away. It reports exactly what the real
run would do, because it *is* the real run, undone. Nothing is saved.

**Import** does the same and keeps it. MissionFlow handles rows one at a time.
For a row that fails, it reports the line number your spreadsheet shows and the
reason, and the rest still go in. It skips and counts blank lines.

The [audit log](audit-log.html) records each real import with the file's name and
the counts.

## When an import goes wrong

To undo an import that created records you didn't want, you delete them one
record at a time, and they go to the [recycle bin](recycle-bin.html). So it's
worth running **Check** on a sample of 10 rows first.

You can't undo an import that *updated* records in one step. The old values are
in [field history](field-history.html), field by field. Match with care.

## What importing doesn't do yet

You can't import spreadsheet files (`.xlsx`) directly. Export them as CSV
first. There's also no scheduled import or import through the API. An import is
a person, a file, and a screen.

---

Next: [Recycle bin](recycle-bin.html)
