---
layout: "doc"
title: "Formulas"
source: "docs/admin/formulas.md"
---

[Documentation](../) › [Administrator guide](./)

# Formulas

A formula works out a value from other values, like a spreadsheet cell. You use
the same language in three places:

- [Formula fields](#formula-fields) on objects
- [Validation rules](validation-rules.html)
- Form [calculations](forms.html#calculated), and the conditions and defaults of
  [form questions](forms.html#hidden-and-required), including rows of
  [repeating sections](forms.html#repeating-rows)

What a formula can read changes from place to place, but you write it the same
way everywhere.

## Writing a formula

| You write | It means |
| --- | --- |
| `amount` | The value of the field (or form question) whose API name is *amount* |
| `group.name` | The *Name* of the record picked in the *Group* lookup. See [Reading through lookups](#reading-through-lookups) |
| `12`, `2.5` | A number |
| `"Paid"` or `'Paid'` | Text. Either kind of quote works |
| `TRUE`, `FALSE` | Yes and no |
| `NULL` | Blank |
| `UPPER(name)` | A function. Function names work in any case: `upper(name)` too |

**Blank** means no value, text with nothing but spaces, or an empty
multi-select. Arithmetic counts a blank as 0, so `amount + 1` is 1 when
*Amount* is empty.

**Yes or no.** Wherever a formula is used as a condition (in `IF`, `AND`, a
validation rule, or a hidden-when rule), a value reads as *no* when it's
`FALSE`, 0, blank, or the text *false*, *no*, or *0*. Anything else reads as
*yes*.

**When a formula fails**, for example by dividing by zero, doing sums with
text, or giving a number too large to store, a formula field or form
calculation is left blank. A validation rule blocks the save with a message saying it couldn't be worked out.

## Operators

| Operator | Meaning | Example | Gives |
| --- | --- | --- | --- |
| `+` `-` `*` `/` | Add, subtract, multiply, divide | `(2 + 3) * 4` | 20 |
| `-` before a value | Negative | `-amount` when *Amount* is 5 | -5 |
| `&` | Join as text | `firstName & " " & lastName` | Ada Lovelace |
| `=` or `==` | Equal | `stage = "Paid"` | yes when *Stage* is Paid |
| `!=` or `<>` | Not equal | `amount != 0` | yes unless *Amount* is 0 |
| `<` `<=` `>` `>=` | Less than, at most, more than, at least | `amount >= 100` | yes from 100 up |
| `AND` or `&&` | Both | `amount > 0 AND stage = "Paid"` | yes when both are |
| `OR` or `\|\|` | Either | `ISBLANK(email) OR doNotContact` | yes when either is |
| `NOT` or `!` | The opposite | `NOT doNotContact` | yes when the box isn't selected |

**Order.** `*` and `/` go first, then `+`, `-`, and `&`, then comparisons, then
`NOT`, `AND`, and `OR`, in that order. Use brackets when in doubt:
`2 + 3 * 4` is 14, and `(2 + 3) * 4` is 20.

**Comparing.**

- Equal is forgiving: two blanks are equal, and `"100" = 100` is yes. Text must
  match exactly, so `"paid" = "Paid"` is no. Use `LOWER` on both sides to
  ignore capitals.
- `<` and `>` compare numbers when either side is a number, counting a blank
  as 0. Otherwise they compare as text, which puts dates written as
  *2026-01-31* in the right order: `startDate < endDate` works.
- `+` joins instead of adding when either side is text in quotes:
  `"No. " + 5` is *No. 5*. Use `&` to join, because it's clearer.

`AND` and `OR` stop as soon as the answer is known, so
`ISBLANK(group) OR group.name = "Board"` never reads a missing group's name.

## Functions

| Kind | Functions |
| --- | --- |
| [Logic](#logic) | [IF](#if) · [AND](#and) · [OR](#or) · [NOT](#not) |
| [Blanks](#blanks) | [ISBLANK](#isblank) · [ISNULL](#isnull) · [NOTBLANK](#notblank) · [BLANKVALUE](#blankvalue) |
| [Text](#text) | [LEN](#len) · [UPPER](#upper) · [LOWER](#lower) · [TRIM](#trim) · [TEXT](#text-1) · [CONTAINS](#contains) · [STARTSWITH](#startswith) · [ENDSWITH](#endswith) |
| [Choices](#choices) | [INCLUDES](#includes) |
| [Numbers](#numbers) | [VALUE](#value) · [ABS](#abs) · [ROUND](#round) · [FLOOR](#floor) · [CEILING](#ceiling) |
| [Totals and lists](#totals-and-lists) | [COUNT](#count) · [SUM](#sum) · [AVG](#avg) · [MIN](#min) · [MAX](#max) |
| [Dates](#dates) | [TODAY](#today) · [NOW](#now) · [YEAR](#year) · [MONTH](#month) · [DAY](#day) · [DAYSBETWEEN](#daysbetween) |

In the examples, *When* gives the field values the example assumes.

### Logic

#### IF

`IF(test, then, otherwise)` gives *then* when *test* reads as yes, and
*otherwise* when it doesn't. Only the side chosen is worked out.

| Formula | When | Gives |
| --- | --- | --- |
| `IF(amount > 100, "Large", "Small")` | *amount* is 500 | Large |
| `IF(amount > 100, "Large", "Small")` | *amount* is 20 | Small |
| `IF(member, 0, 25)` | *member* is selected | 0 |
| `IF(ISBLANK(endDate), "Ongoing", "Ended")` | *endDate* is blank | Ongoing |

IFs can sit inside each other:
`IF(amount >= 1000, "Major", IF(amount >= 100, "Mid", "Small"))`.

#### AND

`AND(a, b, …)` is yes when every value is yes. It takes any number of values,
and means the same as writing `AND` between them.

| Formula | When | Gives |
| --- | --- | --- |
| `AND(amount > 0, stage = "Paid")` | *amount* is 50, *stage* is Paid | yes |
| `AND(amount > 0, stage = "Paid")` | *amount* is 0, *stage* is Paid | no |

#### OR

`OR(a, b, …)` is yes when at least one value is yes.

| Formula | When | Gives |
| --- | --- | --- |
| `OR(ISBLANK(email), doNotContact)` | *email* is blank | yes |
| `OR(stage = "Paid", stage = "Pledged")` | *stage* is Refunded | no |

#### NOT

`NOT(x)` is the opposite of *x*: yes becomes no, and no becomes yes.

| Formula | When | Gives |
| --- | --- | --- |
| `NOT(doNotContact)` | *doNotContact* isn't selected | yes |
| `NOT(ISBLANK(email))` | *email* is a@b.org | yes |

### Blanks

#### ISBLANK

`ISBLANK(x)` is yes when *x* is blank: nothing, text of only spaces, or an
empty multi-select.

| Formula | When | Gives |
| --- | --- | --- |
| `ISBLANK(email)` | *email* is empty | yes |
| `ISBLANK(email)` | *email* is three spaces | yes |
| `ISBLANK(email)` | *email* is a@b.org | no |
| `ISBLANK(amount)` | *amount* is 0 | no, because 0 is a value |

#### ISNULL

`ISNULL(x)` is another name for `ISBLANK`, for people used to it from
spreadsheets.

| Formula | When | Gives |
| --- | --- | --- |
| `ISNULL(phone)` | *phone* is empty | yes |

#### NOTBLANK

`NOTBLANK(x)` is the opposite of `ISBLANK`: yes when *x* has a value.

| Formula | When | Gives |
| --- | --- | --- |
| `NOTBLANK(email)` | *email* is a@b.org | yes |
| `NOTBLANK(email) AND doNotContact` | *email* is a@b.org, *doNotContact* is selected | yes |

#### BLANKVALUE

`BLANKVALUE(x, fallback)` gives *x*, or *fallback* when *x* is blank.

| Formula | When | Gives |
| --- | --- | --- |
| `BLANKVALUE(nickname, firstName)` | *nickname* is empty, *firstName* is Ada | Ada |
| `BLANKVALUE(nickname, firstName)` | *nickname* is Addie | Addie |
| `BLANKVALUE(group.name, "—")` | no group picked | — |

### Text

#### LEN

`LEN(text)` is how many characters the text has, spaces included. A blank
has 0.

| Formula | When | Gives |
| --- | --- | --- |
| `LEN(postalCode)` | *postalCode* is 90210 | 5 |
| `LEN("café")` | | 4 |
| `LEN(notes) > 500` | *notes* is 600 characters | yes |

#### UPPER

`UPPER(text)` is the text in capitals.

| Formula | When | Gives |
| --- | --- | --- |
| `UPPER(state)` | *state* is ca | CA |
| `UPPER("ada lovelace")` | | ADA LOVELACE |

#### LOWER

`LOWER(text)` is the text in small letters. Use it on both sides to compare
text whatever its case.

| Formula | When | Gives |
| --- | --- | --- |
| `LOWER(email)` | *email* is Ada@Example.org | ada@example.org |
| `LOWER(stage) = "paid"` | *stage* is PAID | yes |

#### TRIM

`TRIM(text)` is the text without spaces at its start and end. Spaces in the
middle stay.

| Formula | When | Gives |
| --- | --- | --- |
| `TRIM(name)` | *name* is "  Ada  " | Ada |
| `TRIM(firstName & " " & lastName)` | *firstName* is Ada, *lastName* is blank | Ada |

#### TEXT

`TEXT(x)` is *x* written as text. Whole numbers have no decimal point, yes and
no become *true* and *false*, and a blank becomes empty text.

| Formula | When | Gives |
| --- | --- | --- |
| `TEXT(2)` | | 2 |
| `TEXT(1.5)` | | 1.5 |
| `"Gift of " & TEXT(amount)` | *amount* is 250 | Gift of 250 |
| `TEXT(1 / 3)` | | 0.3333333333333333, so use `ROUND` first |

#### CONTAINS

`CONTAINS(text, part)` is yes when *part* appears anywhere in *text*. Capitals
count: use `LOWER` on both to ignore them.

| Formula | When | Gives |
| --- | --- | --- |
| `CONTAINS(email, "@")` | *email* is a@b.org | yes |
| `CONTAINS(notes, "urgent")` | *notes* is URGENT call back | no |
| `CONTAINS(LOWER(notes), "urgent")` | *notes* is URGENT call back | yes |

#### STARTSWITH

`STARTSWITH(text, start)` is yes when *text* begins with *start*. Capitals
count.

| Formula | When | Gives |
| --- | --- | --- |
| `STARTSWITH(reference, "CHK-")` | *reference* is CHK-1042 | yes |
| `STARTSWITH(phone, "+1")` | *phone* is 555-0100 | no |

#### ENDSWITH

`ENDSWITH(text, end)` is yes when *text* finishes with *end*. Capitals count.

| Formula | When | Gives |
| --- | --- | --- |
| `ENDSWITH(email, ".edu")` | *email* is ada@uni.edu | yes |
| `ENDSWITH(email, ".edu")` | *email* is ada@uni.org | no |

### Choices

#### INCLUDES

`INCLUDES(field, "choice")` is yes when a multi-select field has *choice*
selected. Write the choice's stored value exactly, capitals included.

| Formula | When | Gives |
| --- | --- | --- |
| `INCLUDES(roles, "board")` | *roles* are donor and board | yes |
| `INCLUDES(roles, "staff")` | *roles* is donor | no |

For a single-choice picklist, compare instead: `stage = "Paid"`.

### Numbers

#### VALUE

`VALUE(text)` reads text as a number. Text that isn't a number, including one
with spaces around it, gives blank.

| Formula | When | Gives |
| --- | --- | --- |
| `VALUE("12.5")` | | 12.5 |
| `VALUE(postalCode) > 90000` | *postalCode* is 90210 | yes |
| `VALUE("twelve")` | | blank |

#### ABS

`ABS(x)` is *x* without its minus sign.

| Formula | When | Gives |
| --- | --- | --- |
| `ABS(-2)` | | 2 |
| `ABS(goalAmount - raised)` | *goalAmount* is 100, *raised* is 130 | 30 |

#### ROUND

`ROUND(x)` rounds to a whole number; `ROUND(x, places)` keeps that many
decimal places. Halves round away from zero. Negative places round to tens,
hundreds and so on.

| Formula | When | Gives |
| --- | --- | --- |
| `ROUND(2.5)` | | 3 |
| `ROUND(-2.5)` | | -3 |
| `ROUND(3.14159, 2)` | | 3.14 |
| `ROUND(1234, -2)` | | 1200 |
| `ROUND(amount * 0.075, 2)` | *amount* is 19.99 | 1.5 |

Computers store most decimals slightly off, so a value that looks like a half
can round down: `ROUND(1.005, 2)` is 1.

#### FLOOR

`FLOOR(x)` rounds down to the whole number below.

| Formula | When | Gives |
| --- | --- | --- |
| `FLOOR(2.7)` | | 2 |
| `FLOOR(-2.5)` | | -3 |
| `FLOOR(DAYSBETWEEN(birthDate, TODAY()) / 365.25)` | *birthDate* is 2000-06-15, today is 2026-03-04 | 25 |

#### CEILING

`CEILING(x)` rounds up to the whole number above.

| Formula | When | Gives |
| --- | --- | --- |
| `CEILING(2.1)` | | 3 |
| `CEILING(guests / 8)` | *guests* is 50 | 7 tables of eight needed |

### Totals and lists

A [repeating section](forms.html#repeating-rows) on a form is a list of rows,
and `rows.column` is that column's answer in every row: `tickets.cost` is every
row's cost. These functions work on lists and on single values alike.

#### COUNT

`COUNT(x)` is how many items a list has, leaving out blanks. A single value
counts as 1, or 0 when blank.

| Formula | When | Gives |
| --- | --- | --- |
| `COUNT(tickets)` | 3 rows of *tickets* | 3 |
| `COUNT(tickets.seat)` | 3 rows, one with no seat | 2 |
| `COUNT(tickets)` | no rows | 0 |

#### SUM

`SUM(…)` adds up numbers, lists of numbers, or both. Blank items in a list are
left out, and a blank given on its own counts as 0. A sum of nothing is 0.

| Formula | When | Gives |
| --- | --- | --- |
| `SUM(1, 2, 3)` | | 6 |
| `SUM(tickets.cost)` | costs of 5, 2.5 and 4 | 11.5 |
| `SUM(tickets.cost) + fee` | costs as above, *fee* is 3 | 14.5 |
| `SUM(tickets.cost)` | no rows | 0 |

Text that isn't a number makes the formula fail.

#### AVG

`AVG(…)` is the average of the numbers given, leaving out blank items in a
list. The average of nothing is blank.

| Formula | When | Gives |
| --- | --- | --- |
| `AVG(scores.points)` | points of 2, 1 and a blank | 1.5 |
| `AVG(4, 8)` | | 6 |
| `AVG(scores.points)` | no rows | blank |

#### MIN

`MIN(…)` is the smallest of the numbers given. The smallest of nothing is
blank.

| Formula | When | Gives |
| --- | --- | --- |
| `MIN(3, 1, 2)` | | 1 |
| `MIN(tickets.cost)` | costs of 5, 2.5 and 4 | 2.5 |
| `MIN(amount, 500)` | *amount* is 800 | 500 (a cap) |

#### MAX

`MAX(…)` is the largest of the numbers given. The largest of nothing is blank.

| Formula | When | Gives |
| --- | --- | --- |
| `MAX(3, 1, 2)` | | 3 |
| `MAX(tickets.cost, 10)` | costs of 5, 2.5, and 4 | 10 (at least 10) |
| `MAX(amount - discount, 0)` | *amount* is 20, *discount* is 25 | 0 (never below zero) |

### Dates

Dates are written *year-month-day*, like 2026-03-04, and times like
2026-03-04T17:30:00Z. Today's date follows the organization's time zone, set
in [Setup › Scheduled jobs](scheduled-jobs.html). The time from `NOW()` is in
UTC (Greenwich time).

#### TODAY

`TODAY()` is today's date.

| Formula | When | Gives |
| --- | --- | --- |
| `TODAY()` | it is 4 March 2026 | 2026-03-04 |
| `dueDate < TODAY()` | *dueDate* is 2026-03-01, and it's March 4, 2026 | yes (overdue) |
| `transactionDate > TODAY()` | *transactionDate* is next week | yes (in the future) |

#### NOW

`NOW()` is the current date and time.

| Formula | When | Gives |
| --- | --- | --- |
| `NOW()` | it is 5:06:07 on 4 March 2026 | 2026-03-04T05:06:07Z |

#### YEAR

`YEAR(date)` is the year of a date or date and time. Anything that isn't a
date gives blank.

| Formula | When | Gives |
| --- | --- | --- |
| `YEAR(transactionDate)` | *transactionDate* is 2026-03-04 | 2026 |
| `YEAR(transactionDate) = YEAR(TODAY())` | *transactionDate* is in this year | yes |

#### MONTH

`MONTH(date)` is the month, from 1 for January to 12 for December.

| Formula | When | Gives |
| --- | --- | --- |
| `MONTH(transactionDate)` | *transactionDate* is 2026-03-04 | 3 |
| `MONTH(transactionDate) >= 7` | *transactionDate* is 2026-09-01 | yes (second half of the year) |

#### DAY

`DAY(date)` is the day of the month, from 1 to 31.

| Formula | When | Gives |
| --- | --- | --- |
| `DAY(dueDate)` | *dueDate* is 2026-03-04 | 4 |

#### DAYSBETWEEN

`DAYSBETWEEN(from, to)` is the number of days from one date to another:
negative when *to* is earlier. Times are counted, rounded to the nearest day.
Blank when either isn't a date.

| Formula | When | Gives |
| --- | --- | --- |
| `DAYSBETWEEN(startDate, endDate)` | 2026-03-01 to 2026-03-04 | 3 |
| `DAYSBETWEEN("2024-02-28", "2024-03-01")` | | 2 (a leap year) |
| `DAYSBETWEEN(TODAY(), dueDate)` | *dueDate* was two days ago | -2 |
| `DAYSBETWEEN(startDate, endDate) > 365` | *endDate* is blank | no |

## Context variables

| Variable | Value |
| --- | --- |
| `$User.id` | The signed-in user's ID |
| `$User.name` | Their name |
| `$User.email` | Their email |
| `$User.isAdmin` | Whether they're an administrator |

These work in formula fields and validation rules. Form formulas have no
`$User`, because people filling in a form aren't signed in.

## Formula fields

MissionFlow works out a formula field every time it reads a record, and never
stores it. Person's `fullName` is one:

```
TRIM(firstName & " " & lastName)
```

Limits worth knowing:

- **Not required, not unique.** MissionFlow refuses both, because the value
  isn't the user's to control.
- **Worked out for views.** There's no stored value, so a view that filters,
  sorts, summarizes by, or totals a formula works it out over up to 20,000
  matching records, and warns when more matched. See
  [Calculated fields](views.html#calculated-fields).
- **Search adapts.** When an object's name field is a formula, list-view search
  covers every stored text field instead, so searching People for "Chen" still
  works even though `fullName` isn't stored.

## Reading through lookups

A formula can follow a lookup with a dot. On Transaction:

```
group.name                  the donor group's name
person.primaryGroup.city    the donor's group's city, two hops
```

Each dot is one hop, and a formula can take at most **three** hops. Every hop
is another batch of database lookups when records are read, which is why the
limit is low.

![The field editor checking the formula person.primaryGroup.city](../images/formula-editor.png)

*Check syntax checks the path against the objects and fields, so it catches a
wrong field name here rather than at save time.*

![A transaction's Attribution section showing Donor Group and Donor City filled in from related records](../images/formula-related-values.png)

*Two formula fields reading through lookups: one hop, and two.*

### What's refused

| Written | Why it's refused |
| --- | --- |
| `group.nope` | `nope` isn't a field on Group |
| `amount.name` | `amount` isn't a lookup, so nothing can be read through it |
| `person.fullName` | Formulas can't read other formulas. Use the fields it's built from |
| `a.b.c.d.e` | More than three hops |

Because a formula can't read another formula, two objects can never end up
waiting on each other's calculations. We set that limit on purpose.

### Permissions still apply

A formula reads a related value only if the person viewing the record is
allowed to see it. If their profile can't read the related object, or hides the
field being read, or the related record is private and owned by someone else,
the formula gets a blank for that value instead. That's the same as if the
lookup were empty.

So two people can rightly see different values in the same formula field, and
nobody can use a formula to get around permissions.

Write formulas so a blank reads sensibly: `BLANKVALUE(group.name, "—")` rather
than `"Given by " & group.name`.

### What it costs

MissionFlow fetches values in batches. For a page of records, it makes one
database lookup per related object per hop, not one per record. So a page of
100 transactions with a two-hop formula costs the same handful of lookups as a
page of 10.

---

Next: [Validation rules](validation-rules.html)
