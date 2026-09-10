# Administrator Guide

Reference for the people who shape the system: objects, fields, validation
rules, layouts, permissions and users.

Everything here is edited under **Setup** in the left nav, which only
administrators see. Changes take effect on the next request — there is no
migration, no restart, no deploy.

- [The starter schema](#the-starter-schema)
- [Objects](#objects)
- [Fields](#fields)
- [Formulas and validation rules](#formulas-and-validation-rules)
- [Page layouts](#page-layouts)
- [Permissions](#permissions)
- [Users and profiles](#users-and-profiles)
- [Reports](#reports)
- [What you cannot change, and why](#what-you-cannot-change-and-why)
- [Naming rules](#naming-rules)

---

## The starter schema

A new install ships with eight objects. They are a starting point, not a
fixture — rename their labels, add fields, or ignore the ones you don't need.

| Object | API name | Holds | Sharing |
| --- | --- | --- | --- |
| Person | `person` | An individual | Public read/write |
| Group | `group` | Families, households, companies, foundations, agencies | Public read/write |
| Membership | `membership` | Person ↔ Group: role, dates, primary flag | Public read/write |
| Initiative | `initiative` | An appeal, event, drive or grant cycle | Public read |
| Participation | `participation` | Person ↔ Initiative: invited, attended, declined | Public read/write |
| Transaction | `transaction` | Money in or out, from pledge to received | Public read |
| Interaction | `interaction` | A call, email, meeting or note that happened | Public read/write |
| Task | `task` | Something that still needs doing | Public read |

**Why one Group object for both families and companies.** They behave
identically in a CRM: people belong to them, money comes from them, and they
carry relationships. Splitting them would mean every lookup, every report and
every rollup existed twice. The `type` field tells them apart.

**Why Membership and Participation exist.** A person's *role* in a group, and
whether they *attended* an initiative, are facts about the pair — they belong
to neither record alone. Someone can be a board member at one foundation and an
employee at another, with different dates. These two objects are hidden from
the nav bar (`showInNavigation` is off) because they're reached through related
lists on the records they connect.

**Why Interaction and Task are separate.** Interaction is past tense, Task is
future tense. Keeping them apart means "what do I owe someone today" is a list
view rather than a filter on a mixed pile of records.

**Person also has `primaryGroup`.** That duplicates what Membership stores, on
purpose: it's what list views and page headers show, so common screens don't
have to query the junction. Membership stays the full picture.

---

## Objects

**Setup → Object Manager** lists every object with its field count and record
count.

### Creating one

**New Object** asks for three things:

| Field | Rules |
| --- | --- |
| API name | Permanent. Letters, numbers and underscores; must start with a letter; 60 characters max |
| Label | The singular name users see. Editable later |
| Plural label | Used in nav and list views. Editable later |

The new object starts with a single required `name` text field. Add the rest on
the object's page.

### Object properties

| Property | What it does |
| --- | --- |
| Label / Plural label | Display names. Change these freely |
| Name field | Which field titles a record in lists, lookups and page headers. Cannot be a multi-select picklist |
| Sharing model | Who can see and edit records other people own — see [Permissions](#permissions) |
| Show in navigation | Off for junction objects reached through related lists |
| Navigation order | Lower sorts first; blank sorts last, alphabetically |
| Description | Internal note for other admins |

### Saving

The object page is a draft until you press **Save object**. Adding a field with
**Apply** changes the draft only. If you navigate away first, nothing is saved.

### Deleting

Deleting deactivates an object rather than dropping it: records stay in the
database, the object disappears from the app. If another object has a lookup
pointing at it, the delete is refused until that lookup is removed.

---

## Fields

Sixteen types. Every value is stored as JSON, so a field costs nothing to add
and adding one never locks a table.

### Text and contact types

| Type | Accepts | Notes |
| --- | --- | --- |
| `text` | A single line | `maxLength` enforced on save |
| `textarea` | Multiple lines | Rendered full-width on layouts |
| `email` | `name@domain` | Lower-cased on save; rejected if there's no `@` |
| `phone` | Any text | Not validated — phone formats vary too much to police |
| `url` | A URL | Must parse as one; shown as a link |

### Numbers

| Type | Accepts | Notes |
| --- | --- | --- |
| `number` | Any number | `minValue`, `maxValue`, `scale` |
| `currency` | Any number | Displayed with a currency symbol; set `scale` to 2 |
| `percent` | Any number | Displayed with `%` |

`scale` rounds on save — `scale: 2` turns 10.005 into 10.01. `minValue` and
`maxValue` reject out-of-range values with a message naming the field.

### Dates and booleans

| Type | Accepts | Notes |
| --- | --- | --- |
| `checkbox` | true / false | Never blank; defaults to false |
| `date` | `YYYY-MM-DD` | Stored as text, sorts and filters as a date |
| `datetime` | An ISO timestamp | Stored in UTC as `YYYY-MM-DDTHH:mm:ssZ` |

### Choices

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

### Relationships

`reference` is a lookup to another object — the equivalent of a foreign key.

| Setting | What it does |
| --- | --- |
| References | Which object this points at. Permanent once set |
| Relationship name | Names the reverse direction, e.g. `transactions` on Person |
| On parent delete | What happens to this record when the referenced record is deleted |

The delete constraint is the important one:

| Constraint | Behavior | Use it for |
| --- | --- | --- |
| `setNull` | Clears the lookup, keeps the record | Optional context, e.g. Task → Initiative |
| `cascade` | Deletes this record too | Junctions and children with no independent meaning, e.g. Membership |
| `restrict` | Blocks the delete and says why | Records that must not be silently orphaned, e.g. Transaction → Person |

Deleting a record evaluates every child object's constraint in one database
transaction. If a `restrict` anywhere in the tree fires, the whole delete is
rolled back — nothing is half-deleted.

A lookup can point at its own object (Initiative → Parent Initiative).

### Generated values

| Type | Notes |
| --- | --- |
| `autoNumber` | Set the format in Default Value, using `{0}` for the number — `TXN-{0}` produces `TXN-1`, `TXN-2`. Numbering continues from the highest ever issued, so deleting records never reuses a number |
| `formula` | Computed on read from other fields on the same record — see below |

Both are read-only for users, and both are ignored if someone tries to write to
them through the API.

---

## Formulas and validation rules

Both use the same small expression language, evaluated on the server.

### Operators

| Operator | Meaning |
| --- | --- |
| `+ - * /` | Arithmetic |
| `&` | Join text — `firstName & " " & lastName` |
| `= == != <>` | Equal, not equal |
| `< <= > >=` | Comparison; ISO dates compare correctly as text |
| `AND OR NOT` | Logic (`&&`, `\|\|`, `!` also work) |

### Functions

| Group | Functions |
| --- | --- |
| Logic | `IF(test, a, b)` `AND(…)` `OR(…)` `NOT(x)` |
| Blanks | `ISBLANK(x)` `ISNULL(x)` `NOTBLANK(x)` `BLANKVALUE(x, fallback)` |
| Text | `LEN` `UPPER` `LOWER` `TRIM` `TEXT` `CONTAINS(a, b)` `STARTSWITH(a, b)` `ENDSWITH(a, b)` |
| Multi-select | `INCLUDES(field, "value")` |
| Numbers | `VALUE(text)` `ABS` `ROUND(x[, places])` `FLOOR` `CEILING` `MIN(…)` `MAX(…)` |
| Dates | `TODAY()` `NOW()` `YEAR(d)` `MONTH(d)` `DAY(d)` `DAYSBETWEEN(a, b)` |

### Context variables

| Variable | Value |
| --- | --- |
| `$User.id` | The signed-in user's id |
| `$User.name` | Their name |
| `$User.email` | Their email |
| `$User.isAdmin` | Whether they're an administrator |

### Formula fields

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

### Validation rules

A rule blocks the save **when its condition is true**. That reads backwards the
first time: you write the description of the *problem*, not of the valid state.

Transaction ships with:

```
amount <= 0
```
→ *Amount must be greater than zero*

```
ISBLANK(person) AND ISBLANK(group)
```
→ *Link this transaction to a person or a group*

| Setting | What it does |
| --- | --- |
| API name | Identifies the rule; permanent-ish, but rules can be deleted |
| Label | Shown to you, not to users |
| Condition | Blocks the save when true |
| Error message | Exactly what the user sees — write it as an instruction |
| Show error on field | Attaches the message to one field, which highlights it in the form. Leave blank for a record-level error |
| Active | Turn a rule off without deleting it |

**Check syntax** compiles the expression against the object's fields before you
save. Use it — a rule that references a misspelled field is rejected when the
object is saved, but the message is easier to read here.

Rules run on both create and edit, and on API writes as well as UI ones.
Existing records that violate a new rule are left alone until someone edits
them, at which point the save is blocked. Adding a strict rule to an object with
messy data will surface that data one edit at a time.

Blank values are the usual trap. `ISBLANK` treats null, empty text and
whitespace as blank, so guard date comparisons:

```
NOT(ISBLANK(startDate)) AND NOT(ISBLANK(endDate)) AND endDate < startDate
```

Without those guards, a record with no dates would trip the rule.

---

## Page layouts

**Object Manager → an object → Edit layout.**

A layout controls the detail page, the edit form, the list view columns, and
the related lists. Each object has one.

| Piece | What it does |
| --- | --- |
| Section | A titled block. Choose 1, 2 or 3 columns |
| Field | Placed in a section; reorder with ↑ ↓ |
| Read only | Shown but not editable, even to users who could edit it |
| Required | Required on this layout even if the field itself is optional |
| List view columns | Which columns the object's list view shows. The first is the link |
| Related lists | Child records shown at the bottom of the detail page |

A related list needs three things: the child object, the lookup field on that
child pointing back here, and the columns to show. Person's layout uses
Membership via `person`, Transaction via `person`, and so on. If the lookup
field doesn't actually point at this object, the layout is rejected on save.

Fields a profile can't see are stripped from the layout before it reaches that
user, so hiding a field in a profile doesn't leave a gap in the form.

An object with no saved layout falls back to a generated one: every field in a
single Details section, first five fields as list columns.

---

## Permissions

Three layers, all enforced on the server. A user must clear every one.

Administrators bypass all three. There is no way to hide anything from an
administrator, which is why the flag should be rare.

### Layer 1 — object permissions

Set per profile, per object.

| Permission | Grants |
| --- | --- |
| Create | Making new records |
| Read | Seeing records at all |
| Edit | Changing records they're allowed to change |
| Delete | Deleting records they're allowed to delete |
| View All | Seeing every record regardless of owner or sharing model |
| Modify All | Editing and deleting every record |

### Layer 2 — field permissions

Per profile, per field: **Edit**, **Read only**, or **Hidden**. Unset fields
default to Edit.

Hidden means hidden: the field is stripped from every API response and ignored
on write. A user with a hidden field cannot see it in a report, an export, or
by calling the API directly.

### Layer 3 — record ownership

Every record has an owner — whoever created it, unless an admin reassigns it.
The object's **sharing model** decides what everyone else gets:

| Sharing model | Non-owners can read | Non-owners can edit |
| --- | --- | --- |
| Private | No | No |
| Public read | Yes | No |
| Public read/write | Yes | Yes |

Deletion is stricter than editing everywhere: only the owner, or someone with
Modify All, can delete a record. Public read/write does not grant that.

Private objects are filtered in SQL, not in the app, so record counts and
paging reflect what the user can actually see.

### Reading the layers together

A user editing a Transaction they don't own needs: `edit` on Transaction, the
field set to Edit in their profile, and either Modify All or a public
read/write sharing model on the object. Transaction ships as public *read*, so
by default people edit only their own — deliberately, since money records are
the ones you least want quietly changed.

---

## Users and profiles

### Profiles

**Setup → Profiles.** A profile is a named bundle of the permissions above,
assigned to users. Two ship by default:

| Profile | Grants |
| --- | --- |
| Standard User | Create, read, edit, delete on all eight objects |
| Read Only | Read and View All, no writes |

Editing a profile takes effect on the affected users' next request. A profile
with users assigned cannot be deleted — reassign them first.

New objects are not automatically added to existing profiles. After creating an
object, open each profile that should see it and grant access, or nobody but
administrators will know it exists.

### Users

**Setup → Users.**

| Action | Notes |
| --- | --- |
| New User | Email, name, password (10 characters minimum), profile, admin flag |
| Change profile | Takes effect immediately |
| Administrator | Bypasses all permissions |
| Active | Unchecking signs the user out and blocks sign-in |
| Reset password | Sets a new one and signs the user out of every session |

Record ownership is set on the record, not here: administrators get an
**Owner** picker at the top of any record's edit form. On Tasks, the owner is
the assignee.

You cannot remove your own administrator flag or deactivate yourself. That
guard exists so an org can't lock itself out of its own Setup.

Sessions last 14 days by default (`SESSION_TTL_DAYS`).

---

## Reports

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

---

## What you cannot change, and why

These are refused with an explanation. All of them protect data that already
exists.

| Change | Why it's blocked | What to do instead |
| --- | --- | --- |
| An object's API name | Every record, layout and report references it | Change the label; the API name is internal |
| A field's type | Stored values were written under the old type's rules | Add a new field, migrate the data, remove the old one |
| What a lookup references | Existing values point at records of the old object | Add a new lookup field |
| Deleting an object other objects reference | Their lookups would dangle | Remove those lookups first |
| A field named `id`, `ownerId`, `createdAt`, `updatedAt`, `createdBy`, `updatedBy`, `objectApiName` | These are real columns on the records table | Pick another name |
| A name field that doesn't exist, or is a multi-select | Records would have no title | Point it at a text, formula or auto-number field |
| A picklist with no values | Nothing could ever be selected | Add at least one |
| A required or unique formula field | The value isn't the user's to enter | Drop the flag |

Two changes are allowed but lossy in a quieter way:

**Removing a field** stops showing it and stops writing it. The values stay in
the database — restoring the field with the same API name and type brings them
back. That is a deliberate escape hatch, not a guarantee; treat it as a way to
undo a mistake, not as a backup.

**Deactivating an object** hides it from the app but keeps the records.

---

## Naming rules

The product reserves some words. Keeping to them avoids the situation where one
word means two things on the same screen.

- **Group** is the record type holding families and organizations. Don't reuse
  it. Grouping *users* for access is an **Access Group**; the report control
  that buckets rows is **Summarize by**.
- **Initiative**, not Program. "Program" already means service delivery in most
  mission organizations.
- **Interaction** is past tense; **Task** is future tense.
- API names are permanent, labels are not. Choose neutral, durable API names,
  and let labels follow whatever language your organization actually uses.
