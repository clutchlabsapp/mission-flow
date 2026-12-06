[Documentation](../README.md) › [Administrator Guide](README.md)

# Formulas

The expression language, and how to use it for calculated fields.

Both use the same small expression language, evaluated on the server.

## Operators

| Operator | Meaning |
| --- | --- |
| `+ - * /` | Arithmetic |
| `&` | Join text — `firstName & " " & lastName` |
| `= == != <>` | Equal, not equal |
| `< <= > >=` | Comparison; ISO dates compare correctly as text |
| `AND OR NOT` | Logic (`&&`, `\|\|`, `!` also work) |

## Functions

| Group | Functions |
| --- | --- |
| Logic | `IF(test, a, b)` `AND(…)` `OR(…)` `NOT(x)` |
| Blanks | `ISBLANK(x)` `ISNULL(x)` `NOTBLANK(x)` `BLANKVALUE(x, fallback)` |
| Text | `LEN` `UPPER` `LOWER` `TRIM` `TEXT` `CONTAINS(a, b)` `STARTSWITH(a, b)` `ENDSWITH(a, b)` |
| Multi-select | `INCLUDES(field, "value")` |
| Numbers | `VALUE(text)` `ABS` `ROUND(x[, places])` `FLOOR` `CEILING` `MIN(…)` `MAX(…)` |
| Lists | `COUNT(list)` `SUM(…)` `AVG(…)` |
| Dates | `TODAY()` `NOW()` `YEAR(d)` `MONTH(d)` `DAY(d)` `DAYSBETWEEN(a, b)` |

### Lists

On a form, a repeating question is a list of rows, and `rows.column` is that
column's answer in each row: `tickets.cost` is every row's cost. `COUNT` gives
how many non-blank items a list has. `SUM`, `AVG`, `MIN` and `MAX` take
numbers, lists or both, and skip blank items in a list: `SUM(tickets.cost)`
is the total, and `MAX(tickets.cost, 10)` is the largest cost, or 10 if that
is more. `SUM` of nothing is 0; `AVG`, `MIN` and `MAX` of nothing are blank.

## Context variables

| Variable | Value |
| --- | --- |
| `$User.id` | The signed-in user's id |
| `$User.name` | Their name |
| `$User.email` | Their email |
| `$User.isAdmin` | Whether they're an administrator |

A form's [record lookup](forms.md#record-lookups) filter has `$Form.name`
instead: the form's answer to the question named *name*. A lookup in
repeating rows also has `$Row.name`, that row's answer to *name*.

## Formula fields

Computed every time a record is read, never stored. Person's `fullName` is one:

```
TRIM(firstName & " " & lastName)
```

Limits worth knowing:

- **Not required, not unique.** Both are rejected — the value isn't the user's
  to control.
- **Sorts the page only.** A view can't sort by a formula, because there's no
  stored value to sort on. Clicking its column header sorts just the records on
  the current page, marked with an asterisk.
- **Search adapts.** When an object's name field is a formula, list-view search
  covers every stored text field instead, so searching People for "Chen" still
  works even though `fullName` isn't stored.

## Reading through lookups

A formula can follow a lookup with a dot. On Transaction:

```
group.name                  the donor group's name
person.primaryGroup.city    the donor's group's city — two hops
```

Each dot is one hop, and at most **three** hops are allowed. Every hop is
another batch of queries when records are read, which is why the ceiling is low.

![The field editor checking the formula person.primaryGroup.city](../images/formula-editor.png)

*Check syntax compiles the path against the schema, so a wrong field name is
caught here rather than at save time.*

![A transaction's Attribution section showing Donor Group and Donor City filled in from related records](../images/formula-related-values.png)

*Two formula fields reading through lookups: one hop, and two.*

### What's refused

| Written | Why it's rejected |
| --- | --- |
| `group.nope` | `nope` isn't a field on Group |
| `amount.name` | `amount` isn't a lookup, so nothing can be read through it |
| `person.fullName` | Formulas cannot read other formulas — reference the fields it's built from |
| `a.b.c.d.e` | More than three hops |

The rule against reading another formula is what makes cycles impossible: two
objects can't end up waiting on each other's calculations. It's a deliberate
restriction and may loosen later.

### Permissions still apply

A related value is only read if the person viewing the record is allowed to see
it. If their profile can't read the related object, or hides the field being
read, or the related record is private and owned by someone else, the formula
gets a blank for that value instead — the same as if the lookup were empty.

This means two people can legitimately see different values in the same formula
field, and it means a formula can never be used to reach around permissions.
Write formulas so a blank reads sensibly: `BLANKVALUE(group.name, "—")` rather
than `"Given by " & group.name`.

### What it costs

Values are fetched in batches: for a page of records, one query per referenced
object per hop, not one query per record. A page of 100 transactions carrying a
two-hop formula costs the same handful of queries as a page of 10.

---

Next: [Validation rules](validation-rules.md)
