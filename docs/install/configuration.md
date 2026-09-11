[Documentation](../README.md) › [Installation](README.md)

# Configuration

Environment variables, ports, using your own database, and running the tests.

The server reads these environment variables. Copy `.env.example` if you want a
file to keep them in — nothing loads it automatically, so export them in your
shell or set them in your process manager.

| Variable | Default | Meaning |
| --- | --- | --- |
| `DATABASE_URL` | `postgres://missionflow:missionflow@localhost:5433/missionflow` | Postgres connection string |
| `SESSION_TTL_DAYS` | `14` | How long a sign-in lasts before it expires |
| `ADMIN_EMAIL` | `admin@missionflow.local` | Used by `make seed` only |
| `ADMIN_PASSWORD` | `changeme123` | Used by `make seed` only |

The port is a command-line flag, not a variable:

```bash
cd server && swift run App serve --hostname 0.0.0.0 --port 9000
```

### Using your own Postgres

Create the database and role, then point `DATABASE_URL` at it:

```bash
createdb missionflow
psql missionflow -c "CREATE USER missionflow WITH PASSWORD 'missionflow';"
psql missionflow -c "GRANT ALL ON SCHEMA public TO missionflow;"
export DATABASE_URL=postgres://missionflow:missionflow@localhost:5432/missionflow
make migrate && make seed
```

Postgres 16 or later is required — the `records` table uses JSONB path
operators and a GIN index.

## Rebuilding indexes

```bash
cd server && swift run App reindex
```

Creates any per-field index a saved schema expects and drops ones it no longer
does. Normally unnecessary — saving an object does this — but useful after
restoring a database, or if a build was interrupted. It only touches what
differs.

## Running the tests

```bash
cd server && swift test
```

Eighteen tests covering the formula language and the schema guardrails. They
don't need a database.

---

Next: [Going to production](production.md)
