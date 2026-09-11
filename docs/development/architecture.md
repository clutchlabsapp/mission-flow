# Architecture

## Shape

```
web/     Vue 3 + Vite single-page app (TypeScript)
server/  Swift 6 + Vapor 4 JSON API
         Postgres 16 — system tables plus one JSONB records table
```

The browser talks only to `/api/*`. Vite proxies that to the Vapor server in
development.

## Why metadata, not migrations

A conventional CRM gets a table per object and a migration per field. Here the
definition of an object *is a row*:

| table | holds |
| --- | --- |
| `object_definitions` | one JSONB `schema` per object: fields, picklists, lookups, validation rules |
| `page_layouts` | one JSONB `definition` per object: sections, field placement, related lists, list columns |
| `reports` | one JSONB `definition`: object, columns, filters, filter logic, sorts |
| `profiles` | one JSONB `permissions`: per-object CRUD and per-field access |
| `records` | every record of every object: `object_api_name` + a JSONB `data` blob |
| `api_tokens` | bearer credentials, each bound to a user whose profile it inherits |

Adding a field is an `UPDATE` on one row. No DDL runs at runtime, so an admin
mistake cannot lock a table or drop a column.

The cost is that queries go through JSONB. `records` carries a GIN index on
`data`, plus btree indexes on `object_api_name` and `owner_id`;
`Services/RecordQuery.swift` casts each field to its metadata-declared type
(`::numeric`, `::timestamptz`, `::boolean`) so filters and sorts behave like
typed columns.

## Request path

```
Request
  └─ AuthenticationMiddleware   session cookie or bearer token → user +
      │                          profile permissions
      └─ RequireAuth / RequireAdmin
          └─ Controller         parses input, loads ObjectSchema from Postgres
              └─ RecordService  object + field + row-level access
                  └─ ValidationService  coercion, field rules, uniqueness,
                     │                   reference integrity
                     └─ Evaluator       admin-authored validation rules
                         └─ SQL + ChangeLog   JSONB write, then the logs,
                                              in one transaction
```

An API token authenticates as a user rather than as a second kind of principal,
so everything downstream of the middleware is identical for both. There is no
parallel permission model to keep in step.

## The three logs

Every write goes through `RecordService`, which is the single choke point where
a change becomes observable. The change is computed once as a `RecordChange` and
handed to `ChangeLog`, on the same transaction as the record itself — an event
can never exist for a save that rolled back, and the logs can never disagree
about what happened.

| Table | Purpose | Retention | Read by |
| --- | --- | --- | --- |
| `events` | Integration change feed | Days, pruned | Cursor scan, `id > ?` |
| `field_history` | Record audit trail | For ever | By record, by actor, by field |
| `audit_log` | Administrative and security events | For ever | By actor, by action |

They are separate tables rather than one, because they conflict on every axis
that matters. `events` has to be pruned or it grows without bound; the other two
must never be. A feed is read as a tail scan by cursor, history is read as a
point lookup by record — opposite indexes on the same rows. And the feed carries
whole records because a consumer needs context to act, while history stores only
the delta because it is kept for years.

`audit_log` is written from the controllers instead, since the events it records
— a permission grant, a sign-in, a report run — are not record changes at all.

### The lag window

`events.id` is a sequence. A sequence issues ids in request order, but
transactions commit out of order, so id 101 can become visible before id 100. A
consumer polling `id > cursor` would step over the gap and never come back for
it.

So the feed withholds events until they are older than `EVENT_LAG_SECONDS`
(default 5), by which time anything with a lower id has settled. This is the
single most important detail in the feed: without it the loss is silent.

## Access control

Three layers, all evaluated server-side:

1. **Object** — the profile's `create/read/edit/delete` plus the escalations
   `viewAll` and `modifyAll`.
2. **Field** — `hidden`, `read`, or `edit` per `object.field`. Hidden fields are
   stripped from every response and ignored on write, so the client never sees
   or sets them.
3. **Row** — each record has an `owner_id`. The object's `sharingModel`
   (`private`, `publicRead`, `publicReadWrite`) decides what non-owners get.
   Private objects add an `owner_id = $me` clause to the SQL itself, which keeps
   paging and totals honest.

Admins bypass all three.

## The formula language

`Sources/App/Formula` is a lexer, recursive-descent parser, and tree-walking
evaluator over `JSONValue`. It backs two things:

- **Validation rules** — the condition is evaluated on save; `true` blocks it
  and returns the admin's error message, attached to a field when specified.
- **Formula fields** — computed on read, never stored.

Operators: `+ - * / & = == != <> < <= > >= AND OR NOT`.
Functions: `IF AND OR NOT ISBLANK ISNULL NOTBLANK BLANKVALUE LEN UPPER LOWER
TRIM TEXT VALUE CONTAINS STARTSWITH ENDSWITH INCLUDES ABS ROUND FLOOR CEILING
MIN MAX TODAY NOW YEAR MONTH DAY DAYSBETWEEN`.
Context variables: `$User.id`, `$User.name`, `$User.email`, `$User.isAdmin`.

Expressions are compiled when the schema is saved, so a broken rule is rejected
at setup time rather than at the user's next save.

## Naming rules

A metadata-driven product has to be strict about words, because admins will see
them in three places at once (object names, permission screens, report builders).

- **Group** is the record type that holds families and organizations. Nothing
  else may use the word. Grouping users for access is an **Access Group**, and
  the report control that buckets rows is **Summarize by**.
- **Initiative**, not Program — "program" already means service delivery in most
  mission organizations, and an object by that name would collide with it.
- **Interaction** is past tense, **Task** is future tense. Keeping them apart is
  what lets "what do I do today" be a list view rather than a filter.
- An object's **API name is permanent** (`SchemaValidator` blocks renames) while
  its **label is editable** at any time. So API names should be neutral and
  durable; labels can follow the language a particular org actually uses.

## Guardrails on schema edits

`SchemaValidator` refuses changes that would strand data: renaming an object's
API name, changing a field's type or lookup target, deleting an object other
objects still reference, or a name field that does not exist. Deleting an object
deactivates it; removing a field stops showing it but leaves the JSON key in
place, so both are recoverable.

Deleting a *record* honours each child lookup's `deleteConstraint`: `cascade`
deletes the children, `restrict` blocks the delete, `setNull` clears the lookup.
