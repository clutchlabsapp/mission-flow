# Mission Flow

A metadata-driven CRM built for mission-focused organizations — nonprofits, foundations, and social enterprises that need a flexible system without paying for Salesforce.

Every object type, field, relationship, and validation rule is defined as data, not code. Your team can extend the schema at runtime through the admin UI without touching a database or writing a migration.

## Stack

- **Server** — Swift 6 / Vapor 4, Fluent + raw SQLKit over Postgres 16
- **Web** — Vue 3, Vite, TypeScript
- **Storage** — Postgres or SQLite, chosen by `DATABASE_URL`; system tables for users and metadata, and every CRM record in one `records` table as JSON

## Running it

Containers, all three services:

```bash
cp .env.example .env          # optional; every value has a default
docker compose up -d --build  # db + api + web
docker compose --profile seed run --rm seed
```

Then open <http://localhost:3000>.

Or run it locally for development:

```bash
make db        # Postgres 16 on :5433 via docker compose
make migrate   # create the system tables
make seed      # admin user, two profiles, starter schema
make server    # API on :8080
make web       # UI on :5173
```

Then sign in at http://localhost:5173 as `admin@missionflow.local` / `changeme123`
(override with `ADMIN_EMAIL` / `ADMIN_PASSWORD` before seeding).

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
related lists; create and edit forms generated from the layout; saved reports
with filters, filter logic and CSV export.

**For admins** — an object manager for creating objects, fields (16 types
including lookups, picklists and formulas), and validation rules; a page layout
builder; profiles with per-object, per-field and ownership-based permissions;
user management.

## Vocabulary

**Group** means one thing in this product: the record type above. It is
deliberately not reused for anything else — user access grouping is called an
**Access Group**, and the report control that buckets rows is **Summarize by**,
never "Group by".

## Documentation

| Guide | For |
| --- | --- |
| [Installation](docs/install/README.md) | Setting up a server |
| [User Guide](docs/guide/README.md) | Day-to-day work: people, money, activity, reports |
| [Administrator Guide](docs/admin/README.md) | Objects, fields, validation rules, layouts, permissions |
| [Architecture](docs/development/architecture.md) | How the metadata engine works inside |

Start at the [documentation index](docs/README.md).

## How it works

Objects, layouts, reports and permissions are rows in Postgres, not code. Saving
a field in the admin UI updates one JSONB document and the next request sees it —
no migration, no restart, no deploy. See [docs/development/architecture.md](docs/development/architecture.md).

## Tests

```bash
cd server && swift test
```
