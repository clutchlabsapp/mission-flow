---
layout: "doc"
title: "Reading the code"
source: "docs/development/reading-the-code.md"
---

# Reading the code

A map for developers: which way calls go, where things connect, and what to
know before changing them. [Architecture](architecture.html) covers why it is
built this way.

## Where to start

Read these five, in order. The rest of the server repeats their patterns.

1. `server/internal/serve/serve.go`: `Boot` opens the database, brings it up
   to date and builds the app. `upkeep.go` lists the background jobs.
2. `server/internal/app/routes.go`: every group of routes. Each has its own
   `app/*_routes.go`, with its paths at the top.
3. `server/internal/app/record_routes.go`: typical handlers.
4. `server/internal/records/service.go` and `write.go`: reading and saving
   records.
5. `server/internal/meta/schema.go`: what an object and a field are.

## Which package does what

| Layer | Packages |
| --- | --- |
| Requests | `api` (router, errors, JSON), `auth` (who is calling), `app` (handlers) |
| Records | `records`, with `formula` for expressions and `meta` for definitions |
| Features | `objects`, `forms`, `email`, `jobs`, `importer`, `help`, `connections`, `events` |
| Plugins | `plugins` (install, update, bundle), `pluginrun` (run their code) |
| Everything else stored | `store`: users, profiles, views, dashboards, pages, audit log |
| Database | `db` (connections, transactions, reading rows), `sqlq` (building SQL), `migrate` (tables) |

`app` imports the others; none of them import `app`. Where one has to call
back, `Boot` or `app.New` gives it a function: `Email.OnSent` and
`records.Service.BeforeSave` are two.

## A request

`App.Authenticate` puts an `auth.Context` on the request, or nothing. **It
turns nobody away.** Each handler starts with `auth.Require`, or
`auth.RequireType` under `/api/admin/`.

A handler returns a value or an error, and `api` writes the response:

- `api.Fail(status, message)` and `api.BadRequest(format, …)` reach the person.
- Any other error is logged and answered as a plain 500.

## A record

Always go through `records.Service`, made by `App.newRecordService(caller)`. It
enforces access and includes plugins' checks. For work with no person behind
it, use `SystemRecordService`.

A save, in one transaction (`CreateIn` and `UpdateIn`):

1. Drop the fields the caller can't edit
2. Validate
3. Plugins' `BeforeSave`, then validate what they changed
4. Seal encrypted fields and write the row
5. Search index, then event feed and field history
6. Roll-ups on parent records (`childChanged`)

Formulas are never stored; `computed` works them out on each read. A list that
filters or sorts on one takes a different path, `workedout.go`.

## Transactions

| Use | When |
| --- | --- |
| `a.together((*App).handler)` | A handler saves more than once, or saves and reads back |
| `db.InTx` | The same, outside a handler |
| `db.WriteTx` | One function with several statements |
| `db.AfterCommit` | Work that must wait for the save, such as audit entries |

Inside `together` or `InTx`, use only the database you are given. SQLite has
one writer, so using the original waits forever. For the same reason, don't
call another service from inside one.

## Reading rows

Use `db.List`, `db.One` (nil when there is no row), `db.Each` and `db.Pairs`,
each with a function that scans one row. `sqlq.List` and `sqlq.Each` do the
same for SQL built from parts. SQLite and Postgres store ids and times
differently, so pass them through `d.ID`, `d.OptionalID` and `d.Time`.

## Pages administrators arrange

Home pages and sidebars are both `store.Page`. `app/page_routes.go` has their
shared routes; `home_routes.go` and `sidebar_routes.go` say what is valid in
each. `nav_reader.go` decides which sidebar links someone can open.

## The web app

- `api.ts` makes every request. `session.ts` holds who is signed in, their
  objects and their sidebar.
- `router.ts` maps addresses to `views/`; Setup is `views/admin/`.
- Words on screen come from `t('key')`, with the English in `i18n/en.ts`.
- `formula/` repeats the server's formula evaluator. Both run the cases in
  `server/internal/formula/testdata/cases.json`, so change them together.

## Tests that catch you out

| If you | Then |
| --- | --- |
| Add or reword a server message | Run `UPDATE_WORDS=1 go test ./internal/app -run TestServerWords` in `server/` |
| Add a route under `/api/admin/` | Write the path out in a `*_routes.go` file, and add it to `adminRoutes` in `app/admin_types_test.go` |
| Change the tables | Add a migration; never rename one that has shipped |
| Add database calls | `dbtest.Sweep` tests break each call in turn, and expect an error and no changes |

`make test` runs the server and web tests. The browser tests are in
[`user-testing`](https://github.com/clutchlabsapp/mission-flow/blob/main/user-testing/README.md).
