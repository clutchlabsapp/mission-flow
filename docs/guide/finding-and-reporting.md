[Documentation](../README.md) › [User Guide](README.md)

# Finding and reporting

Searching a list, building a report, and getting the result into a spreadsheet.

## Search and sort a list

1. Select any object in the left nav.
2. Type in the **Search** box to filter as you type. Search matches the
   record's name. On People it matches email, phone and notes as well, because
   their name is calculated from other fields.
3. Select a column header to sort by it; select it again to reverse.
4. Use **Previous** and **Next** at the bottom to move through pages of 25.

Search doesn't cover every field. To find records by amount, date, stage or any
other field, use a [report](#build-a-report).

![The People list view with a search box and sortable columns](../images/people-list.png)

## Build a report

Say you want every gift over $1,000 received this spring.

1. Select **Reports**, then **New Report**.
2. Name it — "Spring gifts over $1,000".
3. Choose the **Object**: Transactions.
4. Under **Columns**, tick what you want to see and untick what you don't —
   the first few are ticked for you. For this report: Transaction Number,
   Amount, Stage, Date, Person.
5. Under Filters, select **Add filter** three times and set:
   - Amount — *at least* — 1000
   - Stage — *equals* — received
   - Date — *at least* — 2026-03-01
6. Select **Preview** to check the rows before saving.
7. Under Sort & limit, select **Add sort**, choose Amount, Descending.
8. Select **Save**.

**Filter logic.** Filters are combined with AND by default. To express *this
and either of those*, type the logic in the box beside **Add filter**, using
each filter's number:

```
1 AND (2 OR 3)
```

**Filters worth knowing:** *contains* and *starts with* for text, *includes*
for multi-select fields, *is blank* / *is not blank* for finding gaps — like
People with no email.

A report shows only records you're allowed to see, so your row count may differ
from a colleague's on the same report.

![The report builder with columns ticked, three filters set and a preview of two rows](../images/report-builder.png)

*Preview before you save — it runs the report without keeping it.*

## Export a report to a spreadsheet

1. Open the report from **Reports**.
2. Select **Export CSV**.
3. Open the downloaded file in Excel, Numbers or Google Sheets.

The export contains the rows currently shown, so widen the row limit in the
report first if you need everything.

![A saved report showing four matching gifts with an Export CSV button](../images/report-run.png)

## Your saved reports

![The Reports list with two saved reports, their objects and column counts](../images/reports-list.png)

---

Next: [When something goes wrong](when-something-goes-wrong.md)
