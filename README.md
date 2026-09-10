# Mission Flow

A metadata-driven CRM built for mission-focused organizations — nonprofits, foundations, and social enterprises that need a flexible system without paying for Salesforce.

Every object type, field, relationship, and validation rule is defined as data, not code. Your team can extend the schema at runtime through the admin UI without touching a database or writing a migration.

## Stack

- **Server** — Swift 6 / Vapor 4, Fluent + raw SQLKit over Postgres 16
- **Web** — Vue 3, Vite, TypeScript
- **Storage** — system tables for users and metadata; every CRM record lives in one `records` table as JSONB

## Running it

```bash
make db        # Postgres 16 on :5433 via docker compose
make migrate   # create the system tables
make seed      # admin user, two profiles, starter schema
make server    # API on :8080
make web       # UI on :5173
```

Then sign in at http://localhost:5173 as `admin@missionflow.local` / `changeme123`
(override with `ADMIN_EMAIL` / `ADMIN_PASSWORD` before seeding).

## What ships

**For users** — list views with search, sort and paging; record detail pages with
related lists; create and edit forms generated from the layout; saved reports
with filters, filter logic and CSV export.

**For admins** — an object manager for creating objects, fields (16 types
including lookups, picklists and formulas), and validation rules; a page layout
builder; profiles with per-object, per-field and ownership-based permissions;
user management.

## How it works

Objects, layouts, reports and permissions are rows in Postgres, not code. Saving
a field in the admin UI updates one JSONB document and the next request sees it —
no migration, no restart, no deploy. See [docs/architecture.md](docs/architecture.md).

## Tests

```bash
cd server && swift test
```
