[Documentation](../README.md) › [Administrator Guide](README.md)

# Forms

**Setup › Forms** builds pages that anyone with the link can fill in: a
volunteer sign-up, an event registration, an application. Nobody needs an
account. Each filled-in form is an **entry**, kept with its form and moved
through the form's own statuses, such as *New*, *In review* and *Done*.

Entries are not records of an object. Only administrators see them.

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
| Kind of answer | Short answer, paragraph, email, phone, web address, number, amount of money, percent, tick box, date, date and time, pick one, pick several, repeating rows, or calculated |
| Name | What the answer is stored under and what conditions call it. Made from the wording; fixed once saved, so entries already in keep their answers |
| Help text | A hint beside the question |
| Ask only when | A condition; see below |
| Required | Must be answered. A required tick box must be ticked, as in *I agree to the terms* |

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

### Asking only when

*Ask only when* is a [formula](formulas.md) over the other answers, by their
names:

| Condition | Asks the question when |
| --- | --- |
| `hasChildren` | The *Has children* box is ticked |
| `size = 'L'` | *Size* is L |
| `age >= 18` | *Age* is 18 or more |
| `total >= 100` | The calculated *Total* is 100 or more |
| `COUNT(children) > 2` | More than two rows of *Children* are filled in |

A question not asked is not saved, even if it was answered before the answer
that hid it changed. Hiding a question also hides the questions that depend on
it.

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
