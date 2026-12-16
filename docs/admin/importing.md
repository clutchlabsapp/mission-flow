[Documentation](../README.md) › [Administrator guide](README.md)

# Importing records

**Setup › Import** loads a CSV into one object. It is where a migration from a
spreadsheet, or from whatever system you are leaving, actually happens.

Administrators only. An import writes to every field at once and can change
thousands of records in a stroke, which is not something a profile's field
permissions were meant to hold back.

## Choosing the file

Pick the object first, then the file. Tick **First row is a header** when row
one holds column names rather than a record — it is ticked by default, because
almost every export has one.

Files exported from Excel, Google Sheets and LibreOffice all work. Quoted
fields keep their commas, quotes and line breaks; Windows line endings, a
leading byte-order mark, and semicolon-separated files from a European Excel are
all handled. Up to 5,000 rows and 10 MB in one go.

## Mapping the columns

![Mapping columns to fields](../images/admin-import.png)

Every column goes to one field, or to **Ignore this column**. Headings are
matched to fields by name first — *First Name*, *first_name* and *firstname* all
find `firstName` — so most files arrive mostly mapped. Required fields are
marked with an asterisk.

Two column types are worth knowing about:

- **A reference** (Person, Group, Initiative) takes either a record's id or its
  **name**. A name is what a spreadsheet actually holds, so `Riverside School`
  finds that group. A name nothing answers to is an error for that row, and so
  is a name two records share — an import that guessed would be worse than one
  that stops.
- **A multi-select** takes several values separated by semicolons.

Formula and auto-number fields are not offered: the app computes those.

## Creating or updating

**Always create new records** is the default: every row becomes a record.

Choose **Match on …** instead and a row whose value already exists updates that
record rather than adding a second one. The field has to be one you are
importing — an email address, a membership number, a code from the old system.
A value that matches two records fails that row and says so. An
[encrypted field](fields.md#encrypted-fields) can't be matched on, because the
database can't compare its values, so it isn't offered.

## Check before you import

![The result of a check](../images/admin-import-check.png)

**Check** runs the entire import — validation rules, uniqueness, reference
lookups, the lot — and then throws the results away. It reports exactly what the
real run would do, because it *is* the real run, undone. Nothing is saved.

**Import** does the same and keeps it. Rows are handled one at a time: a row
that fails is reported with its line number as your spreadsheet shows it and the
reason it was refused, and the rest still go in. Blank lines are skipped and
counted.

A real import is recorded in the [audit log](audit-log.md) with the file's name
and the counts.

## When it goes wrong

An import that created records you did not want is undone from the
[recycle bin](recycle-bin.md) — one delete per record, though, so it is worth
running **Check** on a sample of ten rows first.

An import that *updated* records is not undoable in one step; the old values are
in [field history](field-history.md), field by field. Match with care.

## What is not here yet

Spreadsheet files (`.xlsx`) cannot be imported directly — export them as CSV
first. Nor is there a scheduled or API-driven import; this is a person, a file
and a screen.
