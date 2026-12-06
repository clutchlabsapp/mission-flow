[Documentation](../README.md) › [Administrator Guide](README.md)

# Forms

**Setup › Forms** builds pages that anyone with the link can fill in: a
volunteer sign-up, an event registration, an application. Nobody needs an
account. Each filled-in form is an **entry**, kept with its form and moved
through the form's own statuses, such as *New*, *In review* and *Done*.

Entries are not records of an object. Only administrators see them. A form
reaches records in one place only: a [record lookup](#record-lookups)
question, which saves the id of the record picked.

## Making a form

| Setting | What it does |
| --- | --- |
| Name | What the form is called on the Forms list |
| Link | The form is at `/f/` followed by this, such as `/f/volunteer`. Lowercase letters, numbers and dashes. Changing it breaks links already shared |
| Open | Untick to stop taking entries. The link then says the form is closed |
| Title, Introduction | The heading and the words under it |
| Button wording, Message after sending | Default to *Submit* and *Thank you. Your entry has been received.* |

## Questions

Each question has:

| Setting | What it does |
| --- | --- |
| Question | The wording people see |
| Kind of answer | Short answer, paragraph, email, phone, web address, number, amount of money, percent, tick box, date, date and time, pick one, pick several, repeating rows, calculated, or record lookup |
| Name | What the answer is stored under and what formulas call it. Made from the wording; fixed once saved, so entries already in keep their answers |
| Help text | A hint beside the question |
| Hidden, and its formula | Keeps the question off the page; see [Hidden and required](#hidden-and-required) |
| Required, and its formula | Must be answered. A required tick box must be ticked, as in *I agree to the terms* |
| Width, Start a new row | Where it sits on the page; see [Layout](#layout) |

Answers are checked the way [fields](fields.md) are: an email must look like
one, a number must be a number, a choice must be on the list. Every problem is
shown beside its question at once.

Once a form has entries, a saved question's kind of answer cannot change.

### Repeating rows

A *repeating rows* question collects a list, such as each child's name and
age. Choose what each row asks, and the most rows allowed (200 at most). A row
left blank is dropped. The answers are kept inside the entry, as one list.

### Calculated

A *calculated* question is worked out from the other answers, such as a
total, rather than answered. Give it a [formula](formulas.md) and say what it
is shown as: a number, an amount of money, a percent, text, yes or no, or a
date. Money is rounded to the cent.

| Formula | Works out |
| --- | --- |
| `IF(member, 0, 25)` | A fee of 25, or nothing for members |
| `COUNT(tickets)` | How many rows of *Tickets* were filled in |
| `SUM(tickets.cost)` | The total of the *Cost* column of *Tickets* |
| `SUM(tickets.cost) * (1 - discount / 100)` | That total, less a discount |

A repeating question's row fields can be calculated too, from the same row:
`seats * 12.5` gives each row its own cost, and `SUM(tickets.cost)` adds them
up. A row's calculation can also read the questions people answer, but not
other calculated questions. A calculated question can read the calculated
questions above it.

People see each calculation update as they type. The server works it out
again when the entry is sent, ignoring anything sent for it, and saves the
result with the entry. A calculation that cannot be worked out, such as one
dividing by zero, is left blank.

### Hidden and required

Every question, and every field of a repeating question's rows, has two tick
boxes: **Hidden** and **Required**. Beside each is a box for a
[formula](formulas.md). Leave the formula blank and the tick box decides.
Write one and the formula decides instead, as the other answers change:

| Hidden when | Hides the question while |
| --- | --- |
| `NOT(hasChildren)` | The *Has children* box is not ticked |
| `size <> 'L'` | *Size* is anything but L |
| `total < 100` | The calculated *Total* is under 100 |
| `COUNT(children) <= 2` | Two or fewer rows of *Children* are filled in |

| Required when | Must be answered while |
| --- | --- |
| `wantsCall` | The *Call me* box is ticked |
| `age < 18` | *Age* is under 18 |

A formula on a row's field reads that row's fields and the questions people
answer: on a *Children* row, `NOT(attending)` hides a field until that child's
*Attending* box is ticked. A formula that cannot be worked out leaves the tick
box in charge.

**What a hidden question saves.** Only its default, or its calculation, never
anything typed into it. So a hidden question with a default tags every entry,
such as *Source: website*, and a hidden calculation still saves its result.
Anything typed into a question that is then hidden is dropped. Hiding a
question can hide the questions whose formulas read it.

## Layout

Each question takes a **width** of its row: a quarter, a third, a half, two
thirds, three quarters, or the whole row. Questions sit side by side until a
row is full, then wrap. Tick **Start a new row** to begin a row with a
question even if the one before has room. On a phone, every question takes
the whole row.

Row fields of a repeating question have widths too, laid out inside each row.

The **Preview** under the questions shows the form as people will see it, and
follows its formulas as you fill it in. Nothing typed into the preview is
saved.

## Record lookups

A **record lookup** question picks a record, such as the site someone
volunteers at or the church that referred them. Choose:

| Setting | What it does |
| --- | --- |
| Records of | The object to pick from. Fixed once the form has entries |
| Only offer records where | A [formula](formulas.md) over the record's own fields, such as `active` or `type = 'school'`. `$Form.name` reads this form's answer to *name*, so the list can follow other answers: `site = $Form.site` offers only programs at the site picked above. Blank offers every record |
| Show each choice as | The fields that label each choice, such as *Name* and *City*. None ticked shows the record's name |

People type part of a name and pick from what matches, up to 25 at a time.
The form shows only records the filter lets through, and only the fields
ticked to label them; nothing else about the records leaves the server.
Sealed (encrypted) fields cannot label a choice.

The entry saves the record's id, and the entries screen shows its name, linked
to the record. When the entry is sent, the server checks the record again: if
it is gone, or the filter no longer lets it through given the other answers,
the person is asked to choose again.

A row of a repeating rows question can have a lookup too, such as the
partner each visit was with. Its filter can also read that row's answers:
`$Row.name` is the row's answer to *name*, so `type = $Row.kind` offers only
records of the kind picked in the same row. Each row is checked on its own
when the entry is sent.

## Statuses

The steps an entry moves through, in order. A new entry takes the first. Up to
20, each up to 40 characters. A form with none gets *New*.

Renaming or removing a status does not change entries that already have it;
they keep showing it until moved.

## Entries

The **Entries** count on the Forms list, or the link on a form, opens its
entries, newest first.

- Filter by status with the buttons along the top.
- Change an entry's status from its row.
- **View** shows every answer, repeating rows as a table. Answers to questions
  removed since are shown as text.
- **Delete entry** erases it for good, and is recorded in the
  [audit log](audit-log.md).

Each new entry, status change and deletion is also in the
[change feed](../integrations/events.md#form-entries), so an integration can
act on it.

## What people filling it in can do

Only answer the questions. Anything else sent with an entry is ignored. Entries
are limited to 20 per address in 10 minutes, to slow down scripts.

## Deleting a form

Deleting a form deletes its entries with it. To stop taking entries but keep
them, untick **Open** instead. Creating, changing and deleting forms are
recorded in the [audit log](audit-log.md).

---

Next: [Importing records](importing.md)
