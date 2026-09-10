[Documentation](../README.md) › [Administrator Guide](README.md)

# Fields

The sixteen field types, what each accepts, and the settings that matter.

Sixteen types. Every value is stored as JSON, so a field costs nothing to add
and adding one never locks a table.

![The field editor with API name, label, type, required and unique settings](../images/admin-field-editor.png)

*Add field opens an editor below the field list. Apply updates the draft; Save object persists it.*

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
