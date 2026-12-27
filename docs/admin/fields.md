---
layout: "doc"
title: "Fields"
source: "docs/admin/fields.md"
---

[Documentation](../) › [Administrator guide](./)

# Fields

The 18 field types, what each accepts, and the settings that matter.

MissionFlow stores every value as JSON (a standard text format for data), so a
field costs nothing to add, and adding one never locks a table.

![The field editor with API name, label, type, required, unique, help text and track history settings](../images/admin-field-editor.png)

*Add field opens an editor below the field list, or beside it on a wide screen, so the list stays in view. Apply updates the draft, and Save object saves it.*

## Default value

A field can have a default value: what a new record starts with in that
field, until someone changes it. You set it with the same control the record
uses, so a picklist offers its choices and a lookup searches its records.
Records already saved keep their values. A record created through the API
(application programming interface) without the field gets the default too.

The default must be something the field could hold: a number for a number
field, a choice on the list for a picklist. Formula fields, repeating
sections, and auto-numbers have no default.

## Help text

Every field takes optional help text. It appears as a **?** beside the field's
label, on the edit form and on the detail page. It opens when you hover over it,
tab to it, or tap it.

![A transaction form with the Stage field's help tooltip open](../images/help-tooltip.png)

*Field help, as users see it.*

Write it as plain text with a small amount of formatting:

| Syntax | Renders as |
| --- | --- |
| `[label](https://example.org)` | A link, opened in a new tab |
| `` `code` `` | Inline code |
| `**bold**` | Bold |

Only `http` and `https` links become links. Any other markup shows as the text
you typed, so help text can't add HTML to the page.

Good help text explains a decision the user has to make, not the obvious. "The
date this happened" earns its place only when paired with something like
"Interactions are a record of the past. If it still needs doing, create a Task
instead."

## Indexing a field

Records of every object share one table, so a filter or sort on a field reads
every record of that object unless the field has an index. An index is a sorted
list the database keeps so it can find values without reading every record. At
300,000 records, a search without one takes about 35 milliseconds, and the time
grows in step with the number of records.

Selecting **Indexed** on a field creates an index for it. Saving the object
builds the index right away, which takes a few seconds on a large object.
Deselecting it removes the index. You don't have to run anything by hand.

MissionFlow indexes three kinds of field by itself, because it looks them up
all the time:

| Field | Why |
| --- | --- |
| Lookups | Related lists find children by their lookup |
| Unique fields | Every save checks the value isn't taken |
| Auto-numbers | Every create reads the highest number issued |

**What it costs.** Each index makes saves a little slower and takes disk space:
about 1.5 MB per 50,000 records for a text field. Index the fields people
filter, sort, and search on. Leave notes fields and rarely used picklists alone.

**Multi-select picklists** get a different kind of index by themselves, because
their values are lists rather than single values. Filtering them with
*includes* uses it, and the other operators don't.

**Search has its own index.** List-view search uses a "contains" match, which a
normal index can't serve. So MissionFlow builds its own search index over each
object's name field or, where the name is a formula, over its text fields. You
don't select anything to get it, and it keeps itself current as records change.
Terms shorter than 3 characters can't use it and fall back to a slower scan.

If an index build ever fails, such as after a restore or a server stopped
halfway through, the `reindex` command puts every object back in order
(`go run . reindex` in `server/`, or
`docker compose run --rm mission-flow reindex`). It only touches what differs,
so it's safe to run any time.

## Track history

Every field keeps a permanent record of its changes on the record's History
list: old value, new value, who, and when. It's **on by default**, because you
can't rebuild history after the fact. If a field wasn't tracked when it
changed, that change is lost.

Turn it off for fields that change constantly and that nobody audits. MissionFlow
never tracks formula fields, whatever the checkbox says, because they have
no stored value to change. A roll-up's changes are tracked like any other
field's, shown as made by the system.

See [Field history](field-history.html) for what the History list shows.

## Encrypted fields

Select **Encrypted** on a field and MissionFlow stores its values scrambled with
a secret key: in the record, in its field history, and in the event feed, on
both SQLite and Postgres. Anyone who copies the database file or reads a backup sees scrambled
text. People using the app see the plain value as usual, under the normal
sharing rules.

You can only encrypt text-like fields: `text`, `textarea`, `email`, `phone`,
and `url`. Use it for things like tax ID numbers, account numbers, or private
notes.

![The field editor for Phone with Encrypted selected, and the warning that encrypted fields cannot be searched or filtered on](../images/admin-field-encrypted.png)

*Selecting Encrypted warns what the field gives up, and that saving encrypts the values already stored.*

**What you give up.** Each value is scrambled differently, even when two values
are the same, so the database can't compare one value with another. An
encrypted field:

- is left out of list search.
- can't be filtered, sorted, summarized by, or totaled in a view. The view
  builder doesn't offer it, though it can still be a column.
- can't be unique or indexed, or be the object's name field.
- can't be the field an import matches on.

**Switching it on or off.** Saving the object converts the existing values in
place. Selecting it encrypts every stored value of that field, and deselecting it
decrypts them. You must first change any view that filters, sorts, summarizes
by, or totals on the field. Saving tells you which ones. The conversion doesn't
count as an edit, so records keep their *Last modified* time.

### The key

Encryption needs a key, set as `ENCRYPTION_KEY` in the container's environment
(in `.env` beside the compose file). It must be at least 32 characters. Make
one with:

```bash
docker run --rm clutchlabsapp/mission-flow generate-key
```

Until a key is set, the **Encrypted** checkbox is disabled. A key shorter than
32 characters stops the app at startup with a message saying so.

**Keep a copy of the key somewhere other than the server.** Without it, nobody
can read the encrypted values, including you. If fields are encrypted and the
key is missing, or isn't the one they were encrypted with, the app refuses to
start rather than run without them.

### Changing the key

1. Set the new key as `ENCRYPTION_KEY` and the old one as
   `ENCRYPTION_KEY_PREVIOUS`, then restart. Everything stays readable.
2. Re-encrypt everything with the new key, including encrypted form answers and
   two-step sign-in secrets:
   `docker compose run --rm mission-flow rekey`
   It changes everything or nothing. If it meets a value it can't read, it
   stops, names it, and leaves the old key in use.
3. Remove `ENCRYPTION_KEY_PREVIOUS` and restart.

### What encryption doesn't protect

- Backups taken before a field was encrypted still hold its plain values.
- The database can keep old copies of a changed row on disk for a while
  (SQLite free pages, Postgres dead rows) until it reuses or cleans up that
  space.
- Anyone with both the database and the key, such as someone with access to
  the server itself, can read the values. Encryption protects the database and
  its backups, not a server someone has broken into.


## Text and contact types

| Type | Accepts | Notes |
| --- | --- | --- |
| `text` | A single line | `maxLength` enforced on save |
| `textarea` | Multiple lines | Rendered full-width on layouts |
| `email` | `name@domain` | Changed to lowercase on save. Refused if there's no `@` |
| `phone` | Any text | Not checked, because phone formats vary too much |
| `url` | A URL | Must parse as one; shown as a link |

## Numbers

| Type | Accepts | Notes |
| --- | --- | --- |
| `number` | Any number | `minValue`, `maxValue`, `scale` |
| `currency` | Any number | Shown with a currency symbol. Set `scale` to 2 |
| `percent` | Any number | Displayed with `%` |

`scale` rounds on save, so `scale: 2` turns 10.005 into 10.01. `minValue` and
`maxValue` refuse values outside the range, with a message naming the field.

## Dates and booleans

| Type | Accepts | Notes |
| --- | --- | --- |
| `checkbox` | true or false | Never blank. Starts as false |
| `date` | `YYYY-MM-DD` | Stored as text, sorts and filters as a date |
| `datetime` | An ISO 8601 date and time | Typed and shown in the [organization's time zone](scheduled-jobs.html#the-organizations-time-zone). Stored in UTC (Coordinated Universal Time) as `YYYY-MM-DDTHH:mm:ssZ`. A value sent or imported with no zone, such as `2027-05-01T18:00`, is in the organization's |

## Choices

| Type | Accepts | Notes |
| --- | --- | --- |
| `picklist` | One value from a list | Each entry has a stored value, a label, and an active flag |
| `multipicklist` | Several values | Stored as a JSON array |

Picklists are **restricted by default**, so MissionFlow refuses a value that
isn't on the list. Set `restrictedPicklist` to false to let people type their
own.

Deactivating a value, rather than deleting it, stops it appearing in new
records and leaves existing records as they are. That's almost always what you
want, because deleting a value leaves every record that uses it holding a value
that's no longer on the list.

People choose from a picklist's entries in the order the editor lists them.
Move an entry with ↑ ↓, then Apply and Save object. The order changes no
stored values, so it's safe to change at any time.

Changing the *label* of a picklist entry is safe and takes effect at once.
Changing its *stored value* isn't safe. Existing records keep the old value and
show it as it's stored, without a label.

## Repeating sections

A `repeat` field holds a list of rows inside the record, such as a family's
children, each with a name and an age. Define the **fields in each row** in the
object builder. They can be text, long text, email, phone, URL, number,
currency, percent, checkbox, date, date and time, picklist, or multi-select.

| Setting | Notes |
| --- | --- |
| Fields in each row | Each one is checked like a field of its own: required, limits, picklist values. An error names the row, as in *Children row 2: Age must be at least 0* |
| Maximum rows | 1 to 200. 200 if left empty |

MissionFlow drops a row left entirely blank rather than saving it. On the
detail page the rows show as a table. In list columns the field shows how many
rows there are.

The rows are stored with the record, not as records of their own, so a
repeating section **can't be filtered, sorted, summarized by, or totaled** in a
view. It can't be unique, indexed, or encrypted either. When each row needs its
own owner, history, or related lists, make a separate object with a lookup
instead. See [Relationships](relationships.html).

Once a section holds data, a row field can't change type, for the same reason
a field can't. See [Changing a live schema](changing-a-live-schema.html).

## Generated values

| Type | Notes |
| --- | --- |
| `autoNumber` | Set the format in Default Value, using `{0}` for the number. `TXN-{0}` produces `TXN-1`, `TXN-2`. Numbering continues from the highest number ever given, so deleting records never reuses a number |
| `formula` | Worked out each time the record is read, from other fields on the same record. See [Formulas](formulas.html) |
| `rollup` | A count or total of related records, saved on the record and kept up to date. See [Roll-ups](#roll-ups) |

Users can't edit any of these types, and MissionFlow ignores any attempt to
write to them through the API.

## Roll-ups

A roll-up counts or totals the related records that point at a record through
a lookup: the confirmed signups on a shift, or the gifts a person gave this
year. It can also take a field from the first or last of them by date: the
site of a household's latest visit. It needs a lookup on the related object
first. See [Relationships](relationships.html).

![A roll-up field on Person that sums the amount of each received transaction](../images/rollup-editor.png)

*Total Received on Person: the sum of Amount over the person's transactions
whose Stage is received.*

| Setting | What it does |
| --- | --- |
| Related records | The object whose records are counted. Only objects with a lookup to this one are listed |
| Linked by | Which lookup, when the related object has more than one pointing here |
| Work out | Count, Sum, Average, Smallest, Largest, First or Last |
| Of | The field to work on. Sum and Average take number, currency and percent fields. Smallest and Largest also take dates and date-times. First and Last take any field except formulas, encrypted fields and repeating sections |
| Earliest by / Latest by | First and Last only: the date that picks the record, either one of its date or date-time fields, or when it was created or last changed |
| Only count related records where | Filters, the same as a [view's](views.html). All of them must match |

Count and Sum show 0 when nothing matches. Average, Smallest, Largest, First
and Last show blank.

First and Last pass over related records with no date in the field they go
by. When two records share a date, the one created first counts as first.
The value shows the way the field it took does: a picklist's label, or a
link to the record a lookup names.

### How it stays up to date

MissionFlow saves the value on the record, so views can filter, sort, group and
total by it like any other field. It recounts a record's roll-ups whenever a
related record is added, changed, deleted, restored from the recycle bin, or
moved to another record. A move recounts both records.

Each recount is a full save of the record. Its validation rules run, plugins
see the change, and its history shows the change as made by the system. A
rule can therefore refuse a related record's save. With a rule "Signups must
not be more than Slots", adding a signup to a full shift fails with that
rule's message.

A roll-up whose filters compare a date with today, such as *is this year*,
is recounted every night just after midnight in the organization's time zone,
so the total is right on 1 January without any related record changing. The
recount is the *Nightly roll-up recount* in
[Setup › Scheduled jobs](scheduled-jobs.html).

### Adding or changing a roll-up

After Save object, MissionFlow works the roll-up out for every existing record
in the background. **Setup › Overview** shows its progress. If a record's
rules refuse its new value, that record keeps its old value and the overview
lists it. Fix the record or the rule, then click **Recalculate** in the
field's editor to recount every record.

### Limits

- A roll-up counts every related record, including ones the person looking
  can't see.
- It can't be required, unique, encrypted or have a default.
- It can't count by a [formula field](formulas.html), or filter on one, because
  formulas are worked out when read and aren't saved.
- A roll-up can total another object's roll-up, such as gifts to campaigns to
  funds, but not in a loop. Saving one that would work on itself is refused,
  and the message names the roll-ups in the loop.
- Two objects can each take a first or last value from the other, by when a
  record was last changed. One save counts as one moment for every record it
  changes, so the values settle. If a plugin keeps such records changing each
  other, the save is refused.
- A related object that a roll-up counts can't be deactivated until the
  roll-up is removed.

Lookups have a page of their own: [Relationships](relationships.html).

---

Next: [Relationships](relationships.html)
