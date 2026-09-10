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

The cost is that queries go through JSONB. `records` carries a GIN index on
`data`, plus btree indexes on `object_api_name` and `owner_id`;
`Services/RecordQuery.swift` casts each field to its metadata-declared type
(`::numeric`, `::timestamptz`, `::boolean`) so filters and sorts behave like
typed columns.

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

## Guardrails on schema edits

`SchemaValidator` refuses changes that would strand data: renaming an object's
API name, changing a field's type or lookup target, deleting an object other
objects still reference, or a name field that does not exist. Deleting an object
deactivates it; removing a field stops showing it but leaves the JSON key in
place, so both are recoverable.

Deleting a *record* honours each child lookup's `deleteConstraint`: `cascade`
deletes the children, `restrict` blocks the delete, `setNull` clears the lookup.
