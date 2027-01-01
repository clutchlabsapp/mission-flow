---
layout: "doc"
title: "Views"
source: "docs/admin/views.md"
---

[Documentation](../) › [Administrator guide](./)

# Views

A **view** is one saved question about one object, or about one form's
entries: which records, which columns, in what order, and, when you summarize
it, what the subtotals and totals are.

The screen you get when you click an object in the left nav is a view. What
other systems call a report is a view that summarizes. You build both in the
same place, with the same filters, so there's nothing to learn twice.

![The Transactions list with a view picker, search and Edit view](../images/view-list-picker.png)

*Every object list runs a view. The picker switches between them.*

## Which view an object opens on

Every object has a **default view**, created with the object and named "All
People", "All Groups", and so on. An administrator can make any shared view the
default from the view's own editor. One view per object can be the default. A
private view can't be one, because nobody else could open it.

After that, each person gets whichever view they last used on an object. Their
browser remembers it.

## Columns

Search for a field to add it as a column. The columns show in the order of their
tokens. Drag a token, or use its ‹ › arrows, to move it.

**Fields from a related record.** The view builder offers each lookup's fields
under the lookup's name, so a Transaction view can show **Person › Email** next
to its own fields. These columns are for display only. You can't filter, sort,
summarize by, or total a value that lives on another record. The builder
doesn't offer formula fields or further lookups on the related record. A
related record or field the person running the view can't see shows as blank.

**Encrypted fields** can be columns, but the builder doesn't offer them for
filters, sorts, summaries, or totals, because the database can't compare their
values. See [Encrypted fields](fields.html#encrypted-fields).

## Layouts

**Show records as** picks how a view draws its records. Each layout uses the
view's filters, sorts and columns. Only a table summarizes, so the Summarize
card shows for tables alone. A view of form entries is always a table.

- **Table:** a row per record, as views have always been.
- **Kanban board:** a column for each choice of a picklist, in the picklist's
  order, plus **None** for records without one. Each card shows the view's
  columns. Someone who may edit a record can drag its card to another column,
  which changes that field. The change goes through the normal save, so
  validation rules and plugin checks still run, and a refused move puts the
  card back with the reason.
- **Calendar:** each record on its date, from a date or date and time field.
  Pick an **End field** of the same kind for records that last, such as shifts
  or events. Without one, a record with a time lasts an hour. The **Day** view
  is a column of hours, with records at the same time side by side and
  date-only records in a row at the top. **Week** is seven day columns, and
  **Month** a grid of days. The arrows move back and forward, and **Today**
  comes back. Times are in the organization's time zone. A calendar shows up to
  500 records at a time.
- **Editable grid:** like a spreadsheet. Each field you may change is a box in
  its row. A changed row is marked and has its own **Save**, and **Save all
  changes** saves every changed row. Rows that pass are saved even when
  another fails; a failing row is highlighted with its error and stays changed.
  Leaving with unsaved rows asks first.
  If you may create the object's records, **New** beside **Save all changes**
  adds an empty row. New at the top adds it at the top. A grid of more than 8
  rows repeats both buttons at the bottom, and New there adds the row at the
  bottom. A new row becomes a record when you save it, so fill in every
  required field the grid shows. A required field the grid doesn't show stops
  the save, and the row says why.

## Filters

| Operator | Meaning |
| --- | --- |
| `equals`, `not equal to` | Exact match |
| `less than`, `at most`, `greater than`, `at least` | Compares numbers or dates |
| `contains`, `starts with` | Text match, ignoring capitals |
| `includes` | Any of the given values, for multi-select picklists |
| `is blank`, `is not blank` | Empty or not |
| `is today`, `is this week`, `is this month`, `is this year` | Dates in that day, week (Monday to Sunday), month, or year |
| `is in the last … days`, `is in the next … days` | Dates from that many days ago up to today, or from today up to that many days ahead, today included |
| `is before today`, `is after today` | Dates before or after today |

The date filters count from today, so a view like **Grant reports due in the
next 60 days** keeps up by itself. They're offered for date and date-and-time
fields, and for formulas that give a date. "Today" is the date in the
organization's time zone, set in [Setup › Scheduled jobs](scheduled-jobs.html),
the same day a formula's `TODAY()` gives.

Filters combine with AND unless you write **filter logic**, which names filters
by their number:

```
1 AND (2 OR 3)
```

The search box on a list screen narrows whichever view is open without changing
it, and so does clicking a column header to sort. Some columns can't sort the
whole view: encrypted fields and fields from a related record. Those sort only
the records on the current page, and their arrow carries an asterisk to say so.

### Calculated fields

You can filter, sort, summarize by, and total formula fields like any other.
Their values aren't stored: MissionFlow works each one out when a record is
read. So when a view uses one, the database first narrows the records by
everything else, and MissionFlow then works out the formulas for up to
**20,000** of the records that are left and finishes the view from those. A
view that doesn't use a formula runs fully in the database, as before.

If more than 20,000 records match the view's other filters, the view shows a
warning that its results are incomplete: only the first 20,000 in the view's
order were checked. Add a filter on a regular field, such as a date range, to
bring it under the limit.

## Summarizing

**Add total** works out a figure from a field, over the whole view and, once
you summarize it, for each value of the field you summarize by. **Add grouping**
adds a **Summarize by** field, which gathers the records under one heading for
each of its values. Either works without the other.

| Total | What it gives you |
| --- | --- |
| Sum | Added up, for numbers, money, and percentages |
| Average | The mean |
| Smallest, Largest | The lowest and highest value |
| Count with a value | How many records have that field filled in |

Every heading already shows how many records it holds, so there's no plain
"count" total to add.

**Where totals show.** A total of a column on screen sits under that column: a
row of sums, a row of averages, and so on, at the foot of the table and under
each heading. A total of a field that isn't a column shows as a badge beside
the heading, or below the table. On a phone, each total is labeled with its
column.

![A list of gala gifts with the sum and average of Amount under the Amount column](../images/view-totals.png)

*Totals with no Summarize by: a row of each kind of total, under its column.*

![The same totals on a phone, each labeled with its column](../images/view-totals-phone.png)

You can summarize by up to two fields, such as stage, then month. **Keep the
records on screen under each group** decides what the view looks like:

- **Selected**: headings with their totals, and the records underneath. Good for
  working through the records themselves.
- **Deselected**: one row per heading and nothing else. Good for the numbers
  alone, and the shape a [dashboard](../guide/dashboards.html) chart reads.

![A view summarized by stage, one row per stage with totals](../images/view-summary.png)

The database works out summaries and totals over every matching record, not
just the page you can see, so the totals are right even when the row limit cuts
off the list. A summary of a calculated field is worked out over up to 20,000
records instead; see [Calculated fields](#calculated-fields). Also:

- **Hidden fields.** MissionFlow refuses to summarize by a field your profile
  can't see, because the headings would show its values. It leaves out a total
  of a hidden field for you, like its column. A dashboard tile drawing it says
  it totals a field you can't see.

## Views over form entries

Pick a form under **Form entries** in **Reads** to report on its entries. The
**Report on entries** button on a form's entries screen starts one too. The
columns, filters, and Summarize by fields are the form's questions, plus
**Status** and **Submitted**.

**One line per** decides what a line is:

| Choice | Each line is |
| --- | --- |
| Entry | One entry |
| Row of *a repeating section* | One row of that section. The entry's other answers repeat beside each row, so an order with three items gives three lines. An entry with no rows still gives one line |

Row questions are named after their section, like *Items › Product*. A view
reads one repeating section at a time. To see a section's answers, switch
**One line per** from **Entry** to a line per row of it.

![A view with a line per guest, summarized by meal, with the ticket total under each meal](../images/form-entry-report.png)

*A line per guest across every registration: the entry's answers repeat
beside each guest.*

Record lookups show the picked record's name, and summarizing by one names each
heading after its record. Calculated answers are plain columns here. Filter,
summarize, and total them like any other.

Only administrators and the
[user groups the form shares entries with](forms.html#who-sees-entries) can open
a view over form entries, whoever it's shared with. Each person sees only the
entries shared with them. A view over form entries can't be an object's
default. A form with more than 50,000 entries is too big to report on.

## Who can see a view

| Setting | Who gets it |
| --- | --- |
| Only me | You alone |
| Everyone | Anyone who can read the object |
| Chosen profiles | Anyone who can read the object and carries one of the profiles you select |

Administrators can see and edit every view. Otherwise only the person who made
a view can change or delete it. Sharing a view doesn't hand it over.

A view never widens access to records. It shows only records the person running
it is allowed to see, and never a field hidden from their profile, so two people
opening the same view can rightly see different row counts.

## Saving a view, and its row limit

Saving a view checks its columns and filters against the object. So MissionFlow
refuses a view naming a field that no longer exists, rather than letting
it fail later.

**Row limit** is how many records a page of the view holds. **Preview** runs
the view without saving it. **Export CSV** on a view exports the rows shown, so
raise the limit before exporting everything.

![The view builder: columns, filters, summarize, and a live preview beside them](../images/view-builder.png)

*Preview runs the view without keeping it.*

---

Next: [Home pages](home-pages.html)
