# Mission Flow

A metadata-driven CRM built for mission-focused organizations — nonprofits, foundations, and social enterprises that need a flexible system without paying for Salesforce.

Every object type, field, relationship, and validation rule is defined as data, not code. Your team can extend the schema at runtime through the admin UI without touching a database or writing a migration.

## Stack

- **Server** — Go, one static binary for Windows, Linux and Mac, with the web app built in
- **Web** — Vue 3, Vite, TypeScript and Bootstrap 5.3, built and then served by the API itself
- **Storage** — SQLite by default, or Postgres, chosen by `DATABASE_URL`; system tables for users and metadata, and every CRM record in one `records` table as JSON

## Running it

With Docker — the image is on Docker Hub, so this needs no copy of the repository:

```bash
mkdir mission-flow && cd mission-flow
curl -o docker-compose.yml https://raw.githubusercontent.com/clutchlabsapp/mission-flow/main/docs/docker-compose.example.yml
docker compose up -d
```

That runs the app behind Caddy. On its first start it sets up its own database
in `./data` — tables, starter schema and the admin user; later starts only apply
new migrations. Other jobs are one-off commands, such as
`docker compose run --rm mission-flow seed`. See
[Running in containers](docs/install/containers.md); this repository's own
`docker-compose.yml` is for building the image.

Then open <http://localhost>. Set `DOMAIN` to a public hostname and Caddy
obtains and renews an HTTPS certificate on its own — no ACME client to install,
no renewal to schedule.

Or run it locally:

```bash
make serve-all  # build the web app and serve everything on :8080
```

The first start creates `server/mission-flow.sqlite` with the tables, the starter
schema and an admin, `admin@missionflow.local`. Its password is made up and
shown once in the server's log; sign in at <http://localhost:8080> and change
it. To choose them yourself, set `ADMIN_EMAIL` / `ADMIN_PASSWORD` before that
first start.

SQLite is the default and needs nothing installed. For Postgres, see
[Choosing a database](docs/install/configuration.md#choosing-a-database).

While working on the front end, run `make server` and `make web` instead, for
Vite's hot reload on :5173.

One server answers the browser and the API. Which paths are the API, which are
immutable assets, and which fall back to the single-page app are decided in the
application, so nothing in front of it has to be told — Caddy's whole config is
a hostname and `reverse_proxy`.

## What's installed by default

Eight objects, meant to be extended rather than replaced:

| Object | What it holds |
| --- | --- |
| **Person** | An individual |
| **Group** | Families, households, companies, foundations, agencies — anything people belong to |
| **Membership** | How a person is connected to a group: role, dates, primary flag |
| **Initiative** | A time-bound effort you attribute results to: appeal, event, drive, grant cycle |
| **Participation** | A person's involvement in an initiative: invited, registered, attended, declined |
| **Transaction** | Money in or out, staged from pledged through committed to received |
| **Interaction** | Something that already happened: call, email, meeting, note |
| **Task** | Something that still needs doing; the record owner is the assignee |

Membership and Participation are junction objects — they exist because a role or
an attendance status is a fact about a *pair* of records, not about either one.
They're hidden from the nav bar and reached through related lists.

## What ships

**For users** — list views with search, sort and paging; record detail pages with
related lists; create and edit forms generated from the layout; saved views
with filters, filter logic, grouping, totals and CSV export; dashboards.

**For admins** — an object manager for creating objects, fields (16 types
including lookups, picklists and formulas, any text field optionally encrypted
in the database), and validation rules; a page layout
builder; profiles with per-object, per-field and ownership-based permissions;
user management; a permanent audit log of schema changes, permission changes,
sign-ins and CSV exports.

**For integrations** — a change feed every save appends to, polled by cursor, so
an automation platform watches Mission Flow with one connection instead of a
webhook per automation. API tokens are issued in Setup.

## Vocabulary

**Group** means one thing in this product: the record type above. It is
deliberately not reused for anything else — user access grouping is called an
**Access Group**, and the report control that buckets rows is **Summarize by**,
never "Group by".

## Documentation

| Guide | For |
| --- | --- |
| [Installation](docs/install/README.md) | Setting up a server |
| [User guide](docs/guide/README.md) | Day-to-day work: people, money, activity, reports |
| [Administrator guide](docs/admin/README.md) | Objects, fields, validation rules, layouts, permissions, history |
| [Integrations](docs/integrations/README.md) | The event feed, API tokens, connecting Windmill, n8n or Power Automate |
| [Architecture](docs/development/architecture.md) | How the metadata engine works inside |

Start at the [documentation index](docs/README.md).

## How it works

Objects, layouts, views and permissions are rows in the database, not code.
Saving a field in the admin UI updates one JSON document and the next request
sees it — no migration, no restart, no deploy. See [docs/development/architecture.md](docs/development/architecture.md).

## Watching for changes

Every save appends to an append-only event log, written in the same transaction
as the record. Integrations read it with a cursor:

```bash
curl -H "Authorization: Bearer mf_..." \
  "http://localhost:8080/api/events?after=0&object=Transaction"
```

Store the `cursor` that comes back, pass it as `after` next time. Windmill, n8n,
Power Automate and a cron script all consume it the same way, and adding an
automation on their side needs no configuration here. See
[docs/integrations/events.md](docs/integrations/events.md).

Record changes are also kept permanently as
[field history](docs/admin/field-history.md), and administrative actions in an
[audit log](docs/admin/audit-log.md). Those are separate from the feed on
purpose — the feed is pruned, they are not.

## Tests

```bash
cd server && go test ./...
```

That runs on SQLite. Set `TEST_DATABASE_URL` to a Postgres database to run
the same tests there too.

## License

Mission Flow is free software under the **GNU Affero General Public License,
version 3** — see [LICENSE](LICENSE).

Copyright © 2026 Clutch Labs.

In practice, for the people this is built for:

- **Use it for anything, including commercially.** Run it for your
  organization, deploy it for a client, charge for your time. Nothing here
  restricts that.
- **Change it however you like.** Fork it, rip parts out, build something else
  on top.
- **If you share it, share the source** — and for the AGPL specifically, that
  includes *running a modified version as a service*. Anyone using your hosted
  copy is entitled to its source. This is the clause that distinguishes the
  AGPL from the plain GPL, and the reason it is the licence here: a CRM is
  software people host, and a closed hosted fork is exactly the outcome this
  guards against.

If the AGPL does not suit your situation, ask — other arrangements are
possible.

**Mission Flow** is the name of this project. The licence covers the code, not
the name: forks are welcome and should carry a name of their own.
