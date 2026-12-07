[Documentation](../README.md) › [Administrator Guide](README.md)

# Fields

The seventeen field types, what each accepts, and the settings that matter.

Sixteen types. Every value is stored as JSON, so a field costs nothing to add
and adding one never locks a table.

![The field editor with API name, label, type, required, unique, help text and track history settings](../images/admin-field-editor.png)

*Add field opens an editor below the field list. Apply updates the draft; Save object persists it.*

## Default value

A field can have a default value: what a new record starts with in that
field, until someone changes it. It is set with the same control the record
uses, so a picklist offers its choices and a lookup searches its records.
Records already saved keep their values. When a record is created through the
API without the field, it gets the default too.

The default must be something the field could hold: a number for a number
field, a choice on the list for a picklist. Formula fields, repeating
sections and auto-numbers have no default.

## Help text

Every field takes optional help text. It appears as a **?** beside the field's
label — on the edit form and on the detail page — and opens on hover, on
keyboard focus, or on tap.

![A transaction form with the Stage field's help tooltip open](../images/help-tooltip.png)

*Field help, as users see it.*

Write it as plain text with a small amount of formatting:

| Syntax | Renders as |
| --- | --- |
| `[label](https://example.org)` | A link, opened in a new tab |
| `` `code` `` | Inline code |
| `**bold**` | Bold |

Only `http` and `https` links are turned into anchors, and any other markup is
escaped and shown as literal text — help text cannot inject HTML into the page.

Good help text explains a decision the user has to make, not the obvious. "The
date this happened" earns its place only when paired with something like
"Interactions are a record of the past — if it still needs doing, create a Task
instead."

## Indexing a field

Records of every object share one table, so a filter or sort on a field reads
every record of that object unless the field has an index. At 300k records that
is roughly 35 ms per query, growing linearly.

Ticking **Indexed** on a field creates one for it. Saving the object builds the
index immediately — a few seconds on a large object — and unticking it drops it.
Nothing has to be run by hand.

Three kinds of field are indexed automatically, because the system itself
queries them:

| Field | Why |
| --- | --- |
| Lookups | Related lists find children by their lookup |
| Unique fields | Every save checks the value isn't taken |
| Auto-numbers | Every create reads the highest number issued |

**What it costs.** Each index is a little slower on write and takes disk —
around 1.5 MB per 50k records for a text field. Index the fields people filter,
sort and search on; leave notes fields and rarely used pickers alone.

**Multi-select picklists** get a different kind of index automatically, because
their values are lists rather than single values. Filtering them with *includes*
uses it; the other operators do not.

**Search is handled separately.** List-view search uses a "contains" match,
which a normal index can't serve, so the system builds its own search index over
each object's name field — or, where the name is a formula, over its text
fields. You don't tick anything to get it, and it keeps itself current as
records change. Terms shorter than three characters can't use it and fall back
to a slower scan.

If an index build ever fails — a restore, a server killed mid-build — the
command `reindex` puts every object back in order (`go run . reindex` in
`server/`, or `docker compose run --rm mission-flow reindex`). It only
touches what differs, so it is safe to run any time.

## Track history

Every field keeps a permanent record of its changes — old value, new value, who
and when — on the record's History list. It is **on by default**, because
history cannot be reconstructed after the fact: a field that was untracked when
it changed has simply lost that change.

Turn it off for fields that change constantly and that nobody will audit.
Formula fields are never tracked whatever the checkbox says, having no stored
value to have changed.

See [Field history](field-history.md) for what the History list shows.

## Encrypted fields

Tick **Encrypted** on a field and its values are stored encrypted — in the
record, in its field history and in the event feed — on SQLite and Postgres
alike. Anyone who copies the database file or reads a backup sees scrambled
text; people using the app see the plain value as usual, subject to the normal
sharing rules.

Only text-like fields can be encrypted: `text`, `textarea`, `email`, `phone`
and `url`. Use it for things like tax IDs, account numbers or private notes.

![The field editor for Phone with Encrypted ticked, and the warning that encrypted fields cannot be searched or filtered on](../images/admin-field-encrypted.png)

*Ticking Encrypted warns what the field gives up, and that saving encrypts the values already stored.*

**What you give up.** Every value is encrypted with fresh randomness, so the
database cannot compare one value with another. An encrypted field:

- is left out of list search,
- cannot be filtered, sorted, grouped or totalled in a view — the view builder
  does not offer it, though it can still be a column,
- cannot be unique or indexed, or be the object's name field,
- cannot be the field an import matches on.

**Switching it on or off.** Saving the object converts the existing values in
place: ticking it encrypts every stored value of that field, unticking it
decrypts them. A view that filters, sorts, groups or totals on the field has to
be changed first; saving tells you which. The conversion does not count as an
edit, so records keep their *Last modified* time.

### The key

Encryption needs a key, set as `ENCRYPTION_KEY` in the container's environment
(in `.env` beside the compose file). It must be at least 32 characters. Make one
with:

```bash
docker run --rm clutchlabsapp/mission-flow generate-key
```

Until a key is set, the **Encrypted** checkbox is disabled. A key shorter than
32 characters stops the app at startup with a message saying so.

**Keep a copy of the key somewhere other than the server.** Without it the
encrypted values cannot be read by anyone, including you. If fields are
encrypted and the key is missing — or is not the one they were encrypted with —
the app refuses to start rather than run without them.

### Changing the key

1. Set the new key as `ENCRYPTION_KEY` and the old one as
   `ENCRYPTION_KEY_PREVIOUS`, then restart. Everything stays readable.
2. Re-encrypt everything, encrypted form answers included, with the new key:
   `docker compose run --rm mission-flow rekey`
3. Remove `ENCRYPTION_KEY_PREVIOUS` and restart.

### What it does not cover

- Backups taken before a field was encrypted still hold its plain values.
- The database can keep old copies of a changed row on disk for a while
  (SQLite free pages, Postgres dead rows) until it reuses or vacuums that space.
- Anyone with both the database and the key — such as someone with access to
  the server itself — can read the values. Encryption protects the database and
  its backups, not a compromised server.


## Text and contact types

| Type | Accepts | Notes |
| --- | --- | --- |
| `text` | A single line | `maxLength` enforced on save |
| `textarea` | Multiple lines | Rendered full-width on layouts |
| `email` | `name@domain` | Lower-cased on save; rejected if there's no `@` |
| `phone` | Any text | Not validated — phone formats vary too much to police |
| `url` | A URL | Must parse as one; shown as a link |

## Numbers

| Type | Accepts | Notes |
| --- | --- | --- |
| `number` | Any number | `minValue`, `maxValue`, `scale` |
| `currency` | Any number | Displayed with a currency symbol; set `scale` to 2 |
| `percent` | Any number | Displayed with `%` |

`scale` rounds on save — `scale: 2` turns 10.005 into 10.01. `minValue` and
`maxValue` reject out-of-range values with a message naming the field.

## Dates and booleans

| Type | Accepts | Notes |
| --- | --- | --- |
| `checkbox` | true / false | Never blank; defaults to false |
| `date` | `YYYY-MM-DD` | Stored as text, sorts and filters as a date |
| `datetime` | An ISO timestamp | Stored in UTC as `YYYY-MM-DDTHH:mm:ssZ` |

## Choices

| Type | Accepts | Notes |
| --- | --- | --- |
| `picklist` | One value from a list | Each entry has a stored value, a label, and an active flag |
| `multipicklist` | Several values | Stored as a JSON array |

Picklists are **restricted by default**: a value that isn't on the list is
rejected. Set `restrictedPicklist` to false to allow free entry.

Deactivating a value (rather than deleting it) stops it appearing in new
records while leaving existing records intact. That is almost always what you
want — deleting a value orphans every record already using it.

Changing the *label* of a picklist entry is safe and instant. Changing its
*stored value* is not: existing records keep the old value and will show it raw.

## Repeating sections

A `repeat` field holds a list of rows inside the record, such as a family's
children, each with a name and an age. Define the **fields in each row** in the
object builder; they can be text, long text, email, phone, URL, number,
currency, percent, checkbox, date, date and time, picklist or multi-select.

| Setting | Notes |
| --- | --- |
| Fields in each row | Each one is checked like a field of its own: required, limits, picklist values. An error names the row, as in *Children row 2: Age must be at least 0* |
| Maximum rows | 1 to 200; 200 if left empty |

A row left entirely blank is dropped rather than saved. On the detail page the
rows show as a table; in list columns the field shows how many rows there are.

The rows are stored with the record, not as records of their own, so a
repeating section **cannot be filtered, sorted, grouped or totalled** in a
view, and cannot be unique, indexed or encrypted. When each row needs its own
owner, history or related lists, make a separate object with a lookup instead
— see [Relationships](relationships.md).

Once a section holds data, a row field cannot change type, for the same
reason a field cannot: see [Changing a live schema](changing-a-live-schema.md).

## Generated values

| Type | Notes |
| --- | --- |
| `autoNumber` | Set the format in Default Value, using `{0}` for the number — `TXN-{0}` produces `TXN-1`, `TXN-2`. Numbering continues from the highest ever issued, so deleting records never reuses a number |
| `formula` | Computed on read from other fields on the same record — see below |

Both are read-only for users, and both are ignored if someone tries to write to
them through the API.

Lookups have a page of their own: [Relationships](relationships.md).

---

Next: [Relationships](relationships.md)
