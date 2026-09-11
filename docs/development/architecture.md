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

### Per-field indexes

A field marked `indexed` in metadata — and every lookup, unique field and
auto-number, which are indexed implicitly — gets a partial expression index:

```sql
CREATE INDEX CONCURRENTLY mfidx_transaction_person_… ON records ((data ->> 'person'))
WHERE object_api_name = 'transaction' AND deleted_at IS NULL
```

`Services/RecordIndexService.swift` owns this. Saving an object diffs what the
schema wants against what the database has and creates or drops the difference;
`swift run App reindex` does the same for every object, and both are safe to
repeat. Index names are derived from the object, the field, the expression *and*
the predicate, so redefining any of them produces a new name and the stale index
is dropped rather than silently left behind.

Three details decide whether Postgres will actually use these:

- **The expression must match the query's.** `RecordQuery` casts numbers to
  `numeric` and checkboxes to `boolean`, so the index carries the same cast.
  Dates compare as text rather than `timestamptz`, because a `timestamptz` cast
  is not immutable and therefore cannot be indexed at all — ISO dates order
  correctly as text anyway.
- **The JSONB key must be a literal, not a bind parameter.** `data ->> $1` does
  not match an index built on `data ->> 'amount'`. Keys are rendered through
  `JSONKey.literal`, which rejects anything outside letters, digits and
  underscores, so no user input reaches the SQL.
- **The predicate must match too.** Auto-number indexes deliberately omit
  `deleted_at IS NULL`, because the high-water mark is read across deleted
  records so a number is never handed out twice.

Measured on 370k records, 300k in one object:

| | Without | With |
| --- | --- | --- |
| Create a transaction (auto-number) | 199 ms | 42 ms |
| A person's five related lists | 121 ms | 38 ms |
| Create a person (unique check) | 11,353 ms | 19 ms |

### Still unindexed

List-view search is `ILIKE '%term%'`, which no btree can serve; it needs a
trigram index (`pg_trgm`) and is not wired up. Pagination counts remain O(rows
in the object) — 12 ms at 300k.

## Guardrails on schema edits

`SchemaValidator` refuses changes that would strand data: renaming an object's
API name, changing a field's type or lookup target, deleting an object other
objects still reference, or a name field that does not exist. Deleting an object
deactivates it; removing a field stops showing it but leaves the JSON key in
place, so both are recoverable.

Deleting a *record* honours each child lookup's `deleteConstraint`: `cascade`
deletes the children, `restrict` blocks the delete, `setNull` clears the lookup.
