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

Adding a field is an `UPDATE` on one row. No DDL runs at runtime, so an admin
mistake cannot lock a table or drop a column.

The cost is that queries go through JSONB. `Services/RecordQuery.swift` casts
each field to its metadata-declared type (`::numeric`, `::timestamptz`,
`::boolean`) so filters and sorts behave like typed columns.

### Indexes

| Index | Serves |
| --- | --- |
| `records_pkey (id)` | Record lookups, and the batched `id IN (…)` fetches behind reference labels and cross-object formulas |
| `records_object_updated_idx (object_api_name, updated_at DESC NULLS LAST) WHERE deleted_at IS NULL` | Every list view's page and ordering. The `NULLS LAST` must match the ORDER BY the app emits, or Postgres ignores the index and sorts the whole object |
| `records_object_owner_idx (object_api_name, owner_id) WHERE deleted_at IS NULL` | Private-sharing reads, which add `owner_id = $me`, and object counts |

Measured on 370k records with 300k in a single object: a list page is 0.09 ms
against 40 ms without the ordering index.

There is deliberately **no GIN index on `data`**. One existed originally
(`jsonb_path_ops`); at 370k records it was the largest index on the table at
36 MB, took zero scans across a full benchmark of the app's real queries, and
paid write cost on every insert. Only the multi-select `includes` filter emits
the containment operator it serves, and even that plans as a scan once
`object_api_name` is in the predicate.

### What is not indexed yet

Filters, sorts and searches on individual metadata fields still scan every row
of that object — roughly 35 ms per query at 300k rows, growing linearly. Two
paths hit this today: report filters, and related lists, which look children up
by `data ->> '<lookup>'`.

The fix is a partial expression index per field
(`ON records ((data ->> 'person')) WHERE object_api_name = 'transaction'`),
which measured 0.019 ms against 35 ms. Doing that generally means letting an
admin mark a field as indexed and having the schema-save path issue
`CREATE INDEX CONCURRENTLY` — runtime DDL, which this architecture otherwise
avoids, though a partial expression index rewrites no data and builds without
locking writes.

## Request path

```
Request
  └─ SessionAuthMiddleware      opaque cookie → user + profile permissions
      └─ RequireAuth / RequireAdmin
          └─ Controller         parses input, loads ObjectSchema from Postgres
              └─ RecordService  object + field + row-level access
                  └─ ValidationService  coercion, field rules, uniqueness,
                     │                   reference integrity
                     └─ Evaluator       admin-authored validation rules
                         └─ SQL         JSONB read/write
```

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
