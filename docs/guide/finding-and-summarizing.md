---
layout: "doc"
title: "Finding and summarizing"
source: "docs/guide/finding-and-summarizing.md"
---

[Documentation](../) › [User guide](./)

# Finding and summarizing

Searching a list, saving your own, summarizing it, and getting the result into a
spreadsheet.

## Views: the list and the report are the same thing

When you click an object in the left nav, you're looking at a **view**: a
saved set of choices about which records show, which columns, and in what order.
The picker at the top left of the list switches between the views you can see.

The list opens on the view you used last. To make it always open on one view,
choose it and click the pin (📌) beside the picker. The pin follows you to any
computer or phone you sign in on. Click it again to unpin the view. A link that
names a view still opens that view.

Anything you'd want a report for, such as filters, subtotals, and totals, is a
view with more switched on. There's no second place to go.

![The Transactions list with a view picker, search box and Edit view](../images/view-list-picker.png)

## Search or jump anywhere

The **Search or jump to…** box at the top of every page finds both records
and places in the app. Click it, or press **Ctrl+K** (**⌘K** on a Mac) from
anywhere.

- **Pages first.** As soon as you type, it offers lists, views, dashboards,
  help pages, and "New …" for anything you can create. Typing loosely works:
  "new per" finds **New Person**, and "trash" finds the Recycle Bin. A small
  tag on each result (Object, View, Setup…) tells apart things with the same
  name.
- **Records below.** From 3 characters it also searches records in every
  object you can open, up to 5 per object, exact name matches first. **See
  all … matching** opens that object's list with the search filled in.
  Pasting a record's ID opens that record.
- **The page you're on.** With the box empty, it lists actions for the
  current page, such as **Edit this record** or **View history**, then what
  you opened recently. Things you open often move up the list.
- **Actions only.** Start with `>` to list only things that do something,
  like `> new` for every "New …".

Use the arrow keys and Enter, or click a result. It shows only records,
fields, and pages you're allowed to see.

**People who can open Setup** can also jump straight into their parts of it. "Person fields", "person
layout", or "person validation rules" open those parts of Object Manager.
Typing a field's name, such as "person email", opens that field's settings. And
you can find users, profiles, and forms by name.

## Search and sort a list

1. Click any object in the left nav.
2. Type in the **Search** box to narrow the view as you type. Search matches the
   record's name. On People it matches email, phone, and notes as well, because
   their name is calculated from other fields.
3. Click a column header to sort by it. Click it again to reverse the order.
   This sorts what you're looking at without changing the saved view.

   Calculated columns like People's Full Name sort the whole list too.
   A couple of columns can't: encrypted ones and fields from a related
   record. Those sort only the records on the current page, and their arrow
   carries an asterisk (**▲\***) with a note under the list saying so.

   ![The People list sorted by Full Name](../images/page-sort.png)

4. Use **Previous** and **Next** at the bottom to move through pages.

Search doesn't cover every field. To find records by amount, date, stage, or
any other field, make a view.

## Make your own view

Say you want every gift over $1,000 received this spring.

1. On the Transactions list, click **New view**.
2. Name it "Spring gifts over $1,000".
3. Under **Columns**, search for each field you want and press Enter. Remove
   one with its ×, and drag or use ‹ › to change the order. The first few are
   there for you. For this view, choose Transaction Number, Amount, Stage,
   Date, and Person. You can show fields from a linked record, like **Person ›
   Email**, but you can't filter or sort on them.
4. Under Filters, click **Add filter** three times and set:
   - Amount, *at least*, 1000
   - Stage, *equals*, Received
   - Date, *at least*, 2026-03-01
5. Check the rows in the preview on the right. It updates as you go.
6. Under Sort & limit, click **Add sort**, then choose Amount and Descending.
7. Choose **Who can see it**: only you, everyone, or the profiles you pick.
8. Click **Save**.

Your new view now appears in the picker on the Transactions list, and under
**Views** in the left nav.

**Filter logic.** A view combines its filters with AND unless you say
otherwise. To ask for *this and either of those*, type the logic in the box
beside **Add filter**, using each filter's number:

```
1 AND (2 OR 3)
```

**Filters worth knowing:** *contains* and *starts with* for text, *includes*
for multi-select fields, and *is blank* or *is not blank* for finding gaps,
like People with no email.

A view shows only records you're allowed to see, so your row count may differ
from a colleague's on the same view.

![The view builder with columns chosen, filters set and a live preview beside them](../images/view-builder.png)

*The preview runs the view without keeping it.*

## Summarize it

To add up a column, edit the view, find **Summarize**, click **Add total**,
and choose what to work out, such as Sum of Amount. The sum shows under the
Amount column.

![A list of gala gifts with the sum and average of Amount under the Amount column](../images/view-totals.png)

To turn that list into a subtotal for each stage:

1. Edit the view and find **Summarize**.
2. Click **Add grouping** and choose the field to summarize by, such as Stage,
   or **Owner** to see each person's records.
3. Click **Add total** and choose what to work out, such as Sum of Amount.
4. Leave **Keep the records on screen under each group** selected to see the
   records beneath their headings, or deselect it for one row per stage.

![A view summarized by stage, one row per stage with totals](../images/view-summary.png)

Totals cover every record that matches, not just the ones on screen, so they
stay right when a long list is split into pages. You can summarize by and total
calculated fields too. MissionFlow works those out over up to 20,000 matching
records, and the view warns you when more matched; see
[Calculated fields](../admin/views.html#calculated-fields).

## Export to a spreadsheet

1. Open the view from **Views**.
2. Click **Export CSV**.
3. Open the downloaded file in Excel, Numbers, or Google Sheets.

The export contains the rows the view shows now, so if you need everything,
raise the view's row limit first.

The first column is each record's **Record ID**. Keep it if you plan to change
the file and [import it back](../admin/importing.html#updating-records-by-their-id):
it's how the import finds the same records. An export of a form's entries has
no ID column, because entries can't be imported back.

## See all your views

**Views** in the left nav lists every view you can see, sorted by object, with
what each one does and who it's shared with.

![The Views list sorted by object](../images/views-list.png)

---

Next: [Dashboards](dashboards.html)
