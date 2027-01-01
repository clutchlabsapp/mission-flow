---
layout: "doc"
title: "Architecture"
source: "docs/development/architecture.md"
---

[Documentation](../) › Development

# Architecture

## What runs where

```
web/     Vue 3 + Vite single-page app (TypeScript), styled with Bootstrap 5.3
server/  Go JSON API, which also serves the built web app
         SQLite (default) or Postgres 18: system tables plus one JSON records table
```

The browser talks only to `/api/*`. Vite proxies that to the Go server in
development; in production the server embeds the built app and serves both.

## Storing object definitions as rows

Most CRMs have a table for each object and a migration for each field. In
MissionFlow, an object's definition is one row:

| table | holds |
| --- | --- |
| `object_definitions` | one JSONB `schema` per object: fields, picklists, lookups, validation rules |
| `page_layouts` | one JSONB `definition` per object: sections, field placement, related lists, list columns |
| `views` | one JSONB `definition`: object, columns, filters, filter logic, sorts, summaries |
| `profiles` | one JSONB `permissions`: per-object CRUD and per-field access |
| `records` | every record of every object: `object_api_name` + a JSONB `data` blob |
| `api_tokens` | bearer credentials, each bound to a user whose profile it inherits |

Adding a field is an `UPDATE` on one row. No DDL runs at runtime, so an admin
mistake cannot lock a table or drop a column.

This means queries have to read values out of JSONB. `records.Query` (`server/internal/records/query.go`) casts
each field to its metadata-declared type (`::numeric`, `::timestamptz`,
`::boolean`) so filters and sorts behave like typed columns.

### Indexes

| Index | Serves |
| --- | --- |
| `records_pkey (id)` | Record lookups, and the batched `id IN (…)` fetches behind reference labels and cross-object formulas |
| `records_object_updated_idx (object_api_name, updated_at DESC NULLS LAST) WHERE deleted_at IS NULL` | Every list view's page and ordering. The `NULLS LAST` must match the ORDER BY the app emits, or Postgres ignores the index and sorts the whole object |
| `records_object_owner_idx (object_api_name, owner_id) WHERE deleted_at IS NULL` | Private-sharing reads, which add `owner_id = $me`, and object counts |
| `records_object_created_idx (object_api_name, created_at DESC NULLS LAST) WHERE deleted_at IS NULL` | Sorting a list view by created date |

Outside the records table: `user_sessions (user_id)` and `(expires_at)` for
signing a user out everywhere and for purging expired sessions,
`page_layouts (object_api_name)` for the metadata read on nearly every request,
and `users (profile_id)` for the per-profile user counts.

Measured on 370k records with 300k in a single object: a list page is 0.09 ms
against 40 ms without the ordering index.

There is **no GIN index on `data`**, because the app's queries didn't use it. We
had one (`jsonb_path_ops`). At 370k records it was the largest index on the table at
36 MB, took zero scans across a full benchmark of the app's real queries, and
paid write cost on every insert. Only the multi-select `includes` filter emits
the containment operator it serves, and even that plans as a scan once
`object_api_name` is in the predicate.

### Per-field indexes

A field marked `indexed` in metadata gets a partial expression index. So does
every lookup, unique field, and auto-number, which are indexed without asking:

```sql
CREATE INDEX CONCURRENTLY mfidx_transaction_person_… ON records ((data ->> 'person'))
WHERE object_api_name = 'transaction' AND deleted_at IS NULL
```

`objects.SyncIndexes` (`server/internal/objects/indexes.go`) owns this. Saving an object diffs what the
schema wants against what the database has and creates or drops the difference.
The `reindex` command does the same for every object, and both are safe to
repeat. Index names are derived from the object, the field, the expression *and*
the predicate, so redefining any of them produces a new name and the stale index
is dropped.

## Request path

```
Request
  └─ App.Authenticate   session cookie or bearer token → user +
      │                  profile permissions
      └─ auth.Require / auth.RequireType / auth.RequireAdmin
          └─ route handler   parses input, loads ObjectSchema from the database
              └─ records.Service    object + field + row-level access
                  └─ records.Validator  coercion, field rules, uniqueness,
                     │                   reference integrity
                     └─ formula evaluator  admin-authored validation rules
                         └─ SQL + SearchIndex + ChangeLog
                                          the JSON write, its search entry and
                                          the logs, in one transaction
```

An API token authenticates as a user,
so everything after the middleware treats both the same way, with one set of
permission checks.

Two-step sign-in (`internal/mfa`, `app/mfa_routes.go`) happens before
there is a session, so the middleware doesn't handle it. When a user has it on, or their profile requires
it, the password step answers with a ticket instead of a session cookie. The
ticket is HMAC-signed with a key derived from `ENCRYPTION_KEY`, lasts five
minutes, and names a fingerprint of the password hash, so a password reset
spends it. The code step (or, for a required setup, the confirm step) takes the
ticket and starts the session. Nothing is stored for a ticket. TOTP secrets are
sealed like an encrypted field and counted by the startup key check and by
`rekey`. Recovery codes are stored as SHA-256 hashes. The last accepted 30-second
step is stored per user, and an update that checks it stops a code
working twice, even when two requests arrive at once. API tokens never meet any of
this, because a token is already a secret.

Password resets (`app/password_routes.go`, `store/password_resets.go`) are made
in two halves. The request only queues an email with no code in it. The worker's
`Fill` hook (`App.FillEmail`) makes the code and link as each try is sent, and
stores only their HMACs, so the send log and the database never hold either.
The page always gives the same answer: the account is looked up in the background after
the reply, and a refused code takes at least `resetRefusalTime`. The link's
secret comes after the `#`, which browsers don't send, so no server log has it,
and only finishing a reset uses it up, because mail scanners open links.
`store.SetPassword` is the only way a password changes, and it closes any open
reset. The links' address is saved from an administrator's own sign-in, never
from the request for a reset, where a faked `Host` header could point a real
email at someone else's site.

Administrators are the people on the built-in Admin profile (`profiles.builtin
= 'admin'`). `users.is_admin` is kept, because the middleware and every
`auth.Context` read it, but the store writes it only from the profile, so the
two can't disagree. The Admin profile requires two-step sign-in, except on a
server without `ENCRYPTION_KEY`, where it can't be set up. There the password
step lets administrators in rather than locking every one of them out.

Admin permission types (`meta/admin_types.go`) open parts of Setup to other
profiles. They are stored in the profile's permissions as `adminTypes`. Each
route under `/api/admin/` names the types that may use it with
`auth.RequireType`, which administrators always pass; `auth.RequireAdmin` is
for the few that stay with the Admin profile. `adminRoutes` in
`app/admin_types_test.go` lists every one of those routes with its types, and a
route missing from it fails the test.

## The three logs

Every write goes through `records.Service`, so there is one
place that records changes. The change is computed once as a `records.Change` and
handed to `ChangeLog`, on the same transaction as the record itself. If
the save rolls back, its log entries do too.

| Table | Purpose | Retention | Read by |
| --- | --- | --- | --- |
| `events` | Integration change feed | Days, pruned | Cursor scan, `id > ?` |
| `field_history` | Record audit trail | Forever | By record, by actor, by field |
| `audit_log` | Administrative and security events | Forever | By actor, by action |

They are separate tables because they are kept for different times and read in
different ways. `events` has to be pruned or it keeps growing; the other two
must never be. A feed is read as a tail scan by cursor, history is read as a
point lookup by record, which needs the opposite index on the same rows. The feed carries
whole records because a consumer needs them to act. History stores only what
changed because it is kept for years.

`audit_log` is written from the route handlers instead, because the events it
records, such as a permission grant, a sign-in, or a CSV export, aren't record
changes at all.

### The lag window

`events.id` is a sequence. A sequence issues ids in request order, but
transactions commit out of order, so id 101 can become visible before id 100. A
consumer polling `id > cursor` would skip event 100 and never read it.

So the feed withholds events until they are older than `EVENT_LAG_SECONDS`
(default 5), by which time anything with a lower id has settled. Without the
delay, a consumer would miss events and nothing would report it.

## Getting the database to use its indexes

Postgres uses the per-field indexes only when all of these are true:

- **The expression must match the query's.** `records.Query` casts numbers to
  `numeric` and checkboxes to `boolean`, so the index carries the same cast.
  Dates compare as text, because a `timestamptz` cast
  isn't immutable and so can't be indexed at all. ISO dates sort correctly as
  text anyway.
- **The JSONB key must be a literal, not a bind parameter.** `data ->> $1` does
  not match an index built on `data ->> 'amount'`. `records.ValidKey`
  checks each key and rejects anything outside letters, digits and
  underscores, so no user input reaches the SQL.
- **The predicate must match too.** Auto-number indexes leave out
  `deleted_at IS NULL`, because the high-water mark is read across deleted
  records so a number is never handed out twice. Every other query has to
  carry that predicate to use its index. A cascading `setNull` update that
  left it out ran as an 11.9 ms sequential scan where the index does 0.069 ms.
- **Multi-select fields need GIN, not btree.** Their values are JSON arrays
  matched by containment, so `objects.SyncIndexes` builds
  `USING GIN ((data -> 'field') jsonb_path_ops)` for them, and `records.Query`
  emits containment for multi-selects and equality for everything else rather
  than an `OR` of both, which would make neither index usable.

Measured on 370k records, 300k in one object:

| | Without | With |
| --- | --- | --- |
| Create a transaction (auto-number) | 199 ms | 42 ms |
| A person's five related lists | 121 ms | 38 ms |
| Create a person (unique check) | 11,353 ms | 19 ms |

### Search

List-view search is a substring match, which no btree can serve, so each engine
uses a different kind of index. The searchable fields are the same on both: an
object's name field, or every plain text field when the name is a formula.
Encrypted fields are never among them: their stored text is ciphertext.

- **Postgres** keeps the `ILIKE '%term%'` query and indexes each searchable
  field with `GIN ((data ->> 'field') gin_trgm_ops)`, built by
  `objects.SyncIndexes` alongside the ordinary indexes. The first
  migration creates `pg_trgm`; if the database user may not install
  extensions the migration logs a warning and search falls back to scanning.
- **SQLite** has no trigram operator class, so `records.SearchIndex` maintains an
  FTS5 table, `record_search`, tokenized `trigram`. `records.Query` then filters
  with `id IN (SELECT record_id FROM record_search WHERE … body MATCH ?)`.
  Creates, updates, deletes and cascades keep it current; the `reindex` command rebuilds
  it.

Terms under three characters have no trigram to look up, on either engine, so
they scan every record. The results are right, but slower.

Measured on 50k people:

| | Without | With |
| --- | --- | --- |
| Postgres, `ILIKE` on three fields | 21.5 ms | 0.763 ms |
| SQLite, `LIKE` on six fields | 71.3 ms | 0.289 ms |

App-wide search (`GET /api/search?q=`, `records.Service.SearchAll`) runs that
same list search once per object the caller may read, through
`Service.Where`, so sharing, hidden fields and encrypted fields are handled by
the one code path that already handles them for lists. Each object returns at
most 5 rows, ranked in SQL by a stored name equal to the term, then starting
with it, then newest; formula names are ranked in Go after they are worked
out. Objects with nothing the caller may search are skipped, since an empty
search narrows nothing. Terms must be 3 characters so every query can use the
index; the route caps it at 60 searches a minute per user and 5 seconds a
search. One query per object keeps each object's rules separate; if an
install grows to hundreds of objects, these could run in parallel.

The same box opens pages in the app. `web/src/navigator/destinations.ts` lists
every place it can jump to and the actions for the current page; a test holds
that list to the router's route names, so a new page is either listed or
left out on purpose. Objects and plugin screens come from the session;
views, dashboards, help pages and, for admins, forms, users, profiles, home pages, sidebars and
fields come from `GET /api/navigation`, which applies each page's own access
checks. Matching (`navigator/match.ts`) is word starts and letters in order,
with synonyms, and what each person opens is ranked up from a per-user list
in `localStorage`. That list holds only keys and links, never names: record
names are looked up through `/api/lookup` when the box shows them, which also
forgets any record that is gone or no longer allowed, and signing out clears
it. Links that stay on the same page (only `?query` or `#section` changes) do
not trigger the unsaved-changes prompt, since nothing on the page is lost. Admin pages take deep links for it: `?field=` and
`?new=field` in Object Manager, `?profile=` on Profiles, and `#user-<id>`,
`#history` and `#validation-rules`, which the router scrolls to once drawn.

### Still unindexed

Pagination counts still take time in proportion to the rows in the object:
12 ms at 300k.

## Views

List screens and reports run the same kind of query, so both use one saved
definition, `ViewDef`. It carries the object (or a
form, below), columns, filters and filter logic, sorts, a row limit, and
optionally `summarizeBy` and `aggregates`. Aggregates without `summarizeBy` are
a totals row over the whole list.

`records.Service.Run` answers it in the shape the definition asks for:

- **Rows** come from `list`, as any list screen always did.
- **Groups** come from `records.Summarizer`: one `GROUP BY` over the same WHERE
  clause the rows use, built by `Service.Where` for both.
  Aggregates run in SQL, so a summary over 300k records reads no records at all.
  The totals row is the same `SELECT` without the `GROUP BY`; a view with
  totals but no grouping runs only that.
- **Both** bucket the page's records under their groups. The counts come from
  SQL and the records from Go, and the two write values differently. A
  checkbox groups as `true` on Postgres and `1` on SQLite, and 500 comes back
  as 500.0. So `groupkey.go` canonicalizes both sides in one place, and a group key is
  decoded as the type its expression produced, not as text.

SQL can only summarize and total stored fields. A formula is evaluated per record
after the read, so a view that uses one finishes in Go, as described below. Grouping by a field hidden from the reader is refused, since
the group keys would show its values. A total of a hidden field is dropped
for that reader by `Service.Readable` before the run, as its column is, and a
dashboard tile drawing it fails with its reason.

**Form entries.** A `ViewDef` with `form` set reads a form's entries instead of
`records`. Entries are JSON inside `form_entries` with no per-question
columns, so `forms.Report` answers it in Go: it reads every entry (refusing
past `MaxReportEntries`, 50,000), turns each into one line, or one per row of
the repeating question named in `form.rows` (row fields as `rows.field`),
then filters, searches, sorts, groups and totals the lines with the same
semantics as the SQL path. Filter logic is shared through `records.MatchFilters`
and `CheckLogic`, group keys through `records.GroupKey`. Because it works on
opened values, calculated and encrypted answers can be filtered and totaled
there. These views need an administrator, or someone in a group one of the
form's access rules shares entries with, and read only the entries they may see.

Object views use the same in-memory engine (`records.MatchFilter`,
`SortLines`, `Summarize`) for formula fields, which have no stored value.
When a filter, sort, grouping or total names a formula, `records.workedOut`
lets SQL narrow by everything else (stored filters joined by AND go in the
WHERE; under other logic each one is read as a 0/1 column beside its row),
reads at most `MaxWorkedOut` (20,000) records in the view's order, works out
their formulas, and finishes in Go, presenting only the page shown. When more
matched, `Page.checkedOnly` is set and the web app shows a warning.

A dashboard tile names a view and a figure; running a dashboard runs each view
separately, as the person looking, and a tile whose view they cannot see carries
its reason instead of a number, and the rest of the page still works. Charts are Vega-Lite specs,
compiled to Vega by a Vite plugin at build time: the browser downloads the
runtime that draws them, not the compiler that produced them (~80 KB gzipped
saved). The runtime is assembled from the Vega packages these charts use rather
than the published bundle, which also carries map projections, force layouts,
wordclouds, and hierarchies. What remains, about 145 KB gzipped, sits in the
dashboard's own chunk, which loads only when someone opens a dashboard.

Because a compiled spec has its colors baked in, the ones that vary aren't in
it. The accent and the surface are Vega signals the runtime sets from the app's
CSS tokens, and the categorical colors are a scheme registered for the theme in
use. So a tile follows the branding and the theme without being redrawn by
hand. The categorical palette is a fixed order, checked for color blindness,
because colors generated from the brand accent could be too alike to tell
apart. The accent colors single-series
charts, where the axis says what each mark is.

A list screen's search box and a clicked column header narrow or reorder one
run without touching the definition: `search`, `sortField` and `sortDirection`
on `/views/:id/run` override it for that request. A sort the database cannot
do (an encrypted field, a related column) is ignored by the
server. The browser sorts those over the page it already has instead
(`web/src/columnSort.ts`) and marks the header with an asterisk, because that
order covers only the rows loaded.

Views aren't records, so visibility is decided on the view
(`private`, `shared`, or named `profiles`) instead of by the record sharing
rules. Every object gets a default view when it is created, seeded from the
columns its layout named, which is why a list screen has no "no view yet" case.

## Files

Two tables. `files` holds the bytes, keyed by the SHA-256 of the content: the
same document uploaded twice is one row, so a policy PDF attached to forty
records is stored once. `file_links` says where each file is used. Its role
says whether the file hangs off a record (`attachment`), is referred to from
inside the record's content (`inline`), or is a picture help pages show by
name (`help`). Both directions are indexed, because both are asked: what is
on this record, and who may read this file. A file is deleted only when no
link of any role is left, so a help picture with the same bytes as a record's
file survives that file being taken off the record.

A file is readable through the records it's attached to. If you can read any
one of them, you can read the file. Attaching a file can
show it to more people, so it is audited. The bytes are deleted when the last
link to them is removed, so unused files don't build up.

The content decides the media type, never the filename or the browser's header,
and downloads carry the hash as their ETag under a policy that lets an uploaded
SVG do nothing. An administrator sets the cap from 1 to 25 MB, and it
starts at 10: what fits in memory per request without streaming. To go past 25,
we would have to store files in chunks.

### Showing a file

`FileViewer.vue` is the overlay a file opens in. It owns the frame (title,
download, closing, stepping between files, keyboard, and focus) and knows
nothing about any format. What fills the middle comes from
`web/src/viewers/registry.ts`, which maps a media type to a component handed the
file and a URL for its bytes. A type with no entry is not shown at all, and its
row keeps the plain link the browser already handles well.

| Format | Renderer | Cost, gzipped |
| --- | --- | --- |
| Images | `<img>` | none |
| PDF | the browser's own viewer, in a frame | 0.6 KB |
| Word | `@vue-office/docx` | 52 KB |
| Excel | `@vue-office/excel` | 506 KB |
| PowerPoint | `@vue-office/pptx` | 431 KB |

Every one but images sits behind `defineAsyncComponent`, so its chunk is fetched
the first time someone opens that kind of file and not before. The app's shared bundle is unchanged by all five: 42.95 KB before
and after.

Two things to know when adding another:

- **Import the `.mjs` build by path.** These packages' CommonJS entries reach
  Vue through `require`, which drags the template compiler into the *shared*
  bundle, adding 21 KB gzipped. The ESM build doesn't.
- **Hand the renderer bytes, not a URL.** Ours needs the session cookie and
  returns a response under a policy meant for a file opened on its own, which a
  renderer should not have to interpret. Each viewer fetches with
  `credentials: 'include'` and passes an `ArrayBuffer`, or, for PDF, a blob URL,
  because that response's `sandbox` policy can stop a browser running its own
  viewer.

Showing a file in the app is riskier than downloading it. The Office renderers
are JavaScript that reads a file someone uploaded, and they run in our origin,
with the reader's session. Keep them up to date. They are ordinary
dependencies, so `npm audit` reports known problems in them. Don't use a package
that copies its dependencies into its own code, because `npm audit` can't see
those.

## Encrypted fields

A field marked `encrypted` is sealed just before it is stored and opened as it
is read, so validation, formulas, the API and the event payload all see plain
values, and only the database sees ciphertext. `cipher.Cipher` does both; it is
called where `records.Service` writes and reads `records.data`, where `ChangeLog`
writes `events` and `field_history`, and where the history and event
routes read them back.

- **Cipher.** AES-256-GCM (Go's standard library). The key is HKDF-SHA256 over
  `ENCRYPTION_KEY`, which must be at least 32 characters.
- **Stored form.** `enc:v1:<key id>:<base64 nonce+ciphertext+tag>`, still a JSON
  string, so the records table does not change. The key id is a short
  fingerprint of the derived key, which is how a value written under
  `ENCRYPTION_KEY_PREVIOUS` still opens during a rotation.
- **Bound to its field.** `object.field` is the associated data, so a value
  copied into another field or object fails to open there.
- **Not comparable.** A fresh nonce per value means equal values never encrypt
  alike. That is why these fields are refused for filters, sorts, grouping,
  totals, uniqueness, indexes, the name field and import matching, and left
  out of search. `objects.Validate`, `records.Query`, `records.Summarizer`,
  the view routes, and the importer check this.
- **Kept if it won't open.** A value that won't open is returned still
  sealed, not blank, so a save cannot overwrite the only copy. Text that
  merely looks sealed is encrypted like any other value.

**Key check.** The `encryptionCheck` row of `settings` holds one known value sealed with the key.
`Cipher.Verify` opens it before serving: encrypted fields with no key, or
with a key that does not open it, stop the app with a `startup.Error` before
anything can be written under the wrong key.

**Switching and rotating.** `objects.Encryption` rewrites a field's values
wherever they're kept: records (deleted ones too), field history snapshots
and values, and event `data` and `prior`. It does this in the same transaction
as the schema save that switched it. Records are updated with raw SQL so `updated_at`
does not move. The `rekey` command uses the same rewrite to move every value onto the
current key, then rewrites the key check. Encrypted form questions are sealed
as `form:<id>` with the question, or `question.rowField`, as the field; the
forms package reseals entries and their events when a form switches one, and
the key check and `rekey` cover them alongside objects. `mission-flow generate-key` runs before the
server starts, so it works even while a bad key is what stops startup.

## Forms

A form is a `Definition` (sections of questions, each a `meta.FieldDef` plus
form `Rules` and an optional `Lookup`) stored as JSON in `forms`; each entry
is a JSON document in `form_entries` with its status. Nothing about a form
touches `object_definitions`, so editing one is not a schema change.

The browser and the server work a form out the same way: rules, defaults and
calculations use the same formula language, through `web/src/formula` on the
page and `internal/formula` on the server, and the server's answer is the one
saved. `forms.Answers` drops what the page sent for hidden and calculated
questions and works them out again.

A lookup's `expose` names the fields of the picked record formulas may read,
as `lookup.field`. On the server `forms.Records` fetches the picked records
once per submission, as an administrator, and `reach.go` gives each question
or row the lookups it can see: its own row's, then the form's. On the page the
same fields arrive with each lookup choice, so nothing else about the record
leaves the server.

A prefill link (`?entry=`) is decoded into the page's starting answers;
the server treats it as `Prefill`, which may set hidden questions but never
calculated ones.

`PublicForm.vue` draws a form both at `/f/` and on other sites. The embed is
a second Vite build (`vite.embed.config.ts`) into `dist/embed`: `form.js`,
with Vue in it, and `form.css`, the app's stylesheet. The script points
`apiConfig` at the server it was loaded from and sends no cookie, which the
API's open CORS needs. MissionFlow's look mounts the form in a shadow root
holding `form.css` and the branding colors. The page's look mounts it in the
page with only `embed/page.css`, every rule inside `:where()` so the site's
own rules always win.

## Email

`server/internal/email` sends through each account's SMTP server, using
go-mail; SES and SendGrid are fixed SMTP hosts, and Office 365 and Gmail sign
in with XOAUTH2. Nothing sends inline: `email.Queue` writes a row to
`email_messages`, and the scheduler's `email.send` job (`Worker.Send`) claims due rows (an
`UPDATE … WHERE status = 'queued'`, so two servers never take the same one),
sends, and marks each sent, queued for a retry (1, 5, 30, 120 minutes) or
failed. `PermanentError` skips the retries. `Worker.Wake` asks the scheduler
to run the job at once. On start `Worker.Recover` requeues rows a stopped
server left `sending`.

Account secrets and refresh tokens are sealed like encrypted fields, bound to
`_email.secret` and `_email.refreshToken`; `email.KeySchemas` makes startup
demand the key once any exist, and `rekey` re-seals them. `SignIns` trades a
refresh token for an access token, caches it until a minute before expiry,
and stores the new refresh token Microsoft returns on each use. Sign-in
state for the authorization-code flow is random and held in memory for 15
minutes, tied to the admin who started it. `EMAIL_DELIVERY=log` swaps in
`LogSender`.

The worker's `Fill` hook finishes a message just before it is sent, for what the
log must not hold. Its `OnSent` hook runs after a message is marked sent; `serve` sets
it to `App.LogEmailInteraction`, which creates an `interaction` record on the
person: the record it was sent from, or else the first person whose
unencrypted email field matches the recipient, ignoring case. Fields are
filled only where the object still has them, and a failure is logged, never
returned, so it cannot resend the email.

## Scheduled jobs

`server/internal/jobs` runs everything in the background. A `Job` has an id,
a default `Schedule` (every N seconds, daily at HH:MM, weekly, or every N minutes, hours or days from a start, which is what administrators set) and a `Run`
function; `serve.scheduler` lists MissionFlow's own, and `Runner.Jobs` adds
one per plugin schedule. The `Scheduler` asks its sources for jobs every 30
seconds, so plugins' come and go, sleeps until the next one is due, and runs
each in its own goroutine, never two runs of one job at once.

What admins change (paused, their own schedule) and each job's last run are
in `scheduled_jobs`, one row per job id, written by two upserts that touch
different columns so a run finishing can't undo an admin's change. A job
every few seconds writes its row at most once a minute unless its result
changes. A `next_run` already past at start runs straight away. Daily and
weekly times are read in `meta.Zone()`, the organization's time zone from
the `timeZone` setting, which also sets where `meta.Today` and the date
filters turn over. Date-and-time values are stored in UTC and typed and shown
in that zone: `meta.ParseMoment` reads one on the server, and `web/src/zone.ts`,
told the zone by `/api/branding`, does both in the browser. There is no lock between servers: run one copy.

## Plugins

`server/internal/plugins` installs plugins from git repositories. `Releases`
lists a repository's version tags with go-git; `Fetch` clones one tag at depth
1 into memory, records the commit it resolves to, and reads
`mission-flow-plugin.json` and the files it lists, within size limits. Only
`https` addresses are accepted, and a token is sent as the password for
private repositories and not stored. `catalog.go` reads the list of plugins on
offer; the runner keeps the last copy in its private state. The app reaches git through the `Source`
interface, so tests use a stand-in.

`Installer.Plan` parses each object file, requires the `<id>__` prefix,
orders the objects so each comes after the plugin objects it looks up, and
runs `objects.Validate` on all of them before anything is written.
A release of an installed plugin plans as an update: `planUpdate` compares it
with what the last release defined (`plugins.shipped`), merges the
administrators' own fields and rules back in, and lists the changes and the
problems that stop it. `Owner` answers which parts are locked.
`Install` plans again inside its transaction, then creates each object with `objects.Admin` (or `Restore`s one a
removed copy left) and writes a `plugins` row, all in one transaction, so an
install that fails leaves nothing behind. The install route fetches again and refuses if the tag now
resolves to a different commit than the preview showed. `Remove` deactivates
the objects in reverse order and keeps the row, so a reinstall from the same
repository restores them with their records; with `erase` it deletes the
objects, their records and the plugin's code, and forgets the row.

### Plugin logic

`Fetch` also reads the folder of `logic.entry`, and `plugins.Bundle` builds it
with esbuild's Go API from memory into one IIFE that sets `__plugin`. A
resolver plugin allows only the plugin's own files and the virtual
`mission-flow` kit, whose functions all call `__mf.call(name, ...args)`.
`Install` keeps the bundle and sources on the plugin's `plugins` row, makes a user of kind
`plugin` (`<id>@plugins.mission-flow.invalid`) for the plugin to act as, and
starts its event cursor at the newest event. The user exists only so the
plugin's changes have an author. Its kind, never its address, is what keeps it
out of the user list and refuses it sign-in, sessions and tokens; the
installer locks it (inactive, not an admin, no password) every install and
refuses an address a person's account already has. People cannot be given
addresses on that domain.

`plugins/jsvm` runs a bundle in QuickJS compiled to WebAssembly
(fastschema/qjs on wazero). Each call gets a fresh interpreter with no
mounted directory, a context deadline that closes the module, and a copy of
the wasm whose memory section is rewritten to a 64 MB maximum (QuickJS's own
limit misses some allocations). A prelude deletes the `std`, `os` and `bjson`
globals, captures `console`, and leaves one bridge: host functions the caller
passes by name. A name not passed throws, which is how permissions hold.

`pluginrun.Runner` is the record service's `BeforeSave` hook for every
service the app makes. It passes the record to each active plugin that lists
the object, as that plugin's own `auth.Context` built from its manifest
(full access to its objects, read or read-and-write to named ones, and delete
only where an administrator selected the object), with read-only hosts: the save holds SQLite's single writer, so a
write from inside would wait on itself. Logs go through a queue for the same
reason. The scheduler's `plugin.events` job runs `Runner.Events` every five
seconds: it reads each plugin's watched objects from the event feed as that
plugin, claims the cursor in `plugin_state` with a compare-and-set before
each event, and skips events the plugin's own user caused. `Runner.Jobs`
gives each `schedules.<name>` to the scheduler as its own job.
`http.fetch` dials only public addresses and only the hosts the manifest
names.

### Plugin screens

Screens are drawn on the server. `Runner.Screen` runs
`screens.<id>.<handler>(state, event, context)` for a change, then
`screens.<id>.render(state, context)`, as an `auth.Context` that is the
intersection of the viewer's and the plugin's (`Intersect`). `readView`
decodes the returned nodes and refuses unknown fields; `checkNodes` checks
types, tones and the size limits. The state is the plugin's JSON, returned as
text with an HMAC token (key derived from `ENCRYPTION_KEY` by `Cipher.SigningKey`, never stored; only without that key is one kept in `plugin_state` under `_mission-flow`); the
browser sends both back unchanged, and a mismatch is a 409.

Everything a screen does is the viewer's. `Intersect` also sets
`auth.Context.Via` to the plugin's id, which `Actor()` carries into
`events.via_plugin` and `field_history.via_plugin`. The host functions get an
`onScreen` (viewer and screen) beside the merged caller: `email.send` keeps to
accounts `MayUse` allows the viewer and records them as `created_by`;
`store.get`/`set` use `viewer.<userId>.` keys (100 each) while background
code uses `kv.` keys, which a screen reads with `store.getShared`;
`http.fetch` exists only if the screen's manifest entry has `fetch`, and is
rate-limited per plugin and viewer and logged. `mayOpen` checks the screen's
`audience` (`admins` by default) and the profiles an administrator narrowed
it to, kept in `plugin_state` as `screens.<id>.profiles`, a key plugin code
cannot reach.

`PluginScreenView.vue` draws the nodes with `ScreenNode.vue`, through
interpolation only. Controls keep their values in a reactive map. Changes go
out one at a time, each with the state the last answer gave; typed changes
wait 300 ms. Each answer updates only inputs the person has not changed
since that request went out, so typing is never overwritten.

### Plugin endpoints

`callEndpoint` answers `/api/plugins/{plugin}/{endpoint}`. It finds an endpoint
that is on, checks the caller, the rate limit, the method and the body size,
and only then calls `Runner.Endpoint`, which runs `endpoints.<id>(request,
context)`. A token endpoint needs `auth.Context.IsToken()`: a session cookie
never counts, so another site can't use a signed-in browser. Its code gets the
same `Intersect` caller and `onScreen` as a screen, with read-only hosts unless
the manifest says `write`. A public endpoint drops any caller, acts as the
plugin's own `Caller`, and always gets read-only hosts.

`requestHeaders`, `responseHeaders` and `responseTypes` are allow lists, and
every answer carries a CSP that sandboxes it. On is kept in `plugin_state` as
`endpoints.<id>`, holding the endpoint's `Grant()`: who may call it and whether
it writes. If a new release changes that, the values no longer match and the
endpoint is off. Calls are lines in `plugin_logs` with the hook `calls.<id>`,
kept and trimmed apart from the lines the code logs.

## Help pages

`make build-docs` (and the Dockerfile) copies `docs/` into
`server/internal/help/shipped`, which the binary embeds. On each start
`help.Sync` reads it into `help_pages`: titles from each file's first heading,
parents from the nearest README, and order from that README's contents list.
Each shipped row keeps its `source` file and the `shipped_hash` of the version
it last matched: when the row's own words still hash to that, it is unedited
and follows a newer version; otherwise it keeps its words and the API reports
`updateAvailable`. Deleted shipped rows are kept with `deleted_at`, so the
next start does not add them again.

Pages render on the server with goldmark, without its unsafe mode, so raw HTML
and `javascript:` links never reach the browser. Relative `.md` links become
`/help/<slug>` and `images/` pictures `/api/help/images/<name>`; uploaded
pictures are rows in `files`, named by a `help` row in `file_links`, and win over shipped
ones of the same name.

## Refusing unsafe changes to objects

`objects.Validate` and `objects.Admin` refuse changes that would leave data
unusable: renaming an object's
API name, changing a field's type or lookup target (a plugin's update may make the type
changes in `objects/convert.go`), deleting an object other
objects still reference, or a name field that does not exist. Deleting an object
deactivates it, so it is recoverable. Removing a field isn't: `objects/reshape.go`
rewrites every record without it, and also moves values when a field is
renamed. `objects/uses.go` finds what uses a field, to follow a rename or
refuse a removal.

Deleting a record follows each child lookup's `deleteConstraint`: `cascade`
deletes the children, `restrict` blocks the delete, `setNull` clears the lookup.

## When the database fails

An action that saves in several steps keeps all of them or none.
`db.DB.InTx` runs the action with a `*db.DB` that is one transaction: its
reads and writes all go through it, and a transaction begun inside it is a
savepoint. Everything in the action must use the `DB` it is given. On SQLite
the original's one writer is busy until it ends, so using that waits forever.
`AfterCommit` holds work until the save is final: audit entries, waking the
email worker, and index changes, which Postgres can't make in a transaction.

Most routes that save in steps, or save and read back, are wrapped in
`a.together` where they are registered. A route that calls another service or
draws a plugin's screen must not be, because nothing else can write meanwhile.

`dbtest.Sweep` tests this. It runs a piece of work again and again on copies
of a database, failing its first database call, then its second, and so on.
Each run must report the failure, change nothing, not panic, and give back
its connections. In `internal/app`, the tests' `serve` does this for every
request, once per route and kind of caller, so a new route's test covers its
failures too. A request that is refused is replayed as well, because a failure
must not turn into a different refusal. What may fail quietly is listed with its reason
in `faults_test.go`. Background jobs may save part of their work, so their
sweeps check that the next run finishes it.

Every error the server passes on, and every request or setting it refuses, has
a test, apart from the desktop app's window and what the test helpers
themselves report. Add one with each new error. Most packages keep them in
`failures_test.go` (something broke) and `refusals_test.go` (the input was
wrong). For an error that can't happen, such as encoding a list of strings,
use `must.Do` or `must.Get`, which panic, instead of a branch no test can
reach.

Sweeps run on SQLite only. To run the other tests on Postgres, set
`TEST_DATABASE_URL`.

## Versions

`server/internal/version` holds the release number, `Number`, as its date
(year.month.day, no leading zeros), and `Commit`, which `make build` and the
Dockerfile stamp with `-ldflags -X`. `mission-flow version`, `/health` (signed
in only) and the startup log report it; the web app's `package.json` carries the same number, and a test
fails if the two differ. Publishing a GitHub release builds the
image and installers with the number in its tag. Add each release to
`CHANGELOG.md`. Raise `Number` and `web/package.json` together when a plugin
needs something newer, because builds without a tag report that number.

---

Next: [Reading the code](reading-the-code.html)
