[Documentation](../README.md) › [Administrator Guide](README.md)

# Reports

How saved reports work, and what they will and will not show.

**Reports → New Report.** A report is a saved query: an object, some columns,
some filters, a sort, and a row limit.

| Operator | Meaning |
| --- | --- |
| `equals` / `not equal to` | Exact match |
| `less than` / `at most` / `greater than` / `at least` | Ordered comparison; works on numbers and dates |
| `contains` / `starts with` | Text match, case-insensitive |
| `includes` | Any of the given values, for multi-select picklists |
| `is blank` / `is not blank` | Empty or not |

Filters combine with AND unless you write **filter logic**, which references
filters by their number:

```
1 AND (2 OR 3)
```

**Preview** runs the report without saving it.

Reports respect the viewer's permissions, not the author's. Two people opening
the same report can see different row counts, and neither sees fields hidden
from their profile. A report is not a way to widen access.

Filters and columns are checked against the object when the report is saved, so
a report naming a field that no longer exists is rejected rather than failing
later.

Row limit defaults to 500. **Export CSV** on the report page exports the rows
currently shown.

![The report builder with columns, three filters, a sort and a live preview](../images/report-builder.png)

*The report builder. Preview runs the query without saving it.*

---

Next: [Changing a live schema](changing-a-live-schema.md)
