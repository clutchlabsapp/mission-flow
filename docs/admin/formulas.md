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
| Dates | `TODAY()` `NOW()` `YEAR(d)` `MONTH(d)` `DAY(d)` `DAYSBETWEEN(a, b)` |

## Context variables

| Variable | Value |
| --- | --- |
| `$User.id` | The signed-in user's id |
| `$User.name` | Their name |
| `$User.email` | Their email |
| `$User.isAdmin` | Whether they're an administrator |

## Formula fields

Computed every time a record is read, never stored. Person's `fullName` is one:

```
TRIM(firstName & " " & lastName)
```

Limits worth knowing:

- **Same record only.** A formula can read any field on its own record, but not
  fields on a lookup's target. `TEXT(primaryGroup)` gives you an id, not a name.
- **Not required, not unique.** Both are rejected — the value isn't the user's
  to control.
- **Not sortable in the database.** Clicking a formula column header won't
  reorder the list, because there's no column to sort on.
- **Search adapts.** When an object's name field is a formula, list-view search
  covers every stored text field instead, so searching People for "Chen" still
  works even though `fullName` isn't stored.

---

Next: [Validation rules](validation-rules.md)
