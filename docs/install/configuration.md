[Documentation](../README.md) › [Installation](README.md)

# Configuration

Environment variables, ports, using your own database, and running the tests.

The server reads these environment variables. Copy `.env.example` if you want a
file to keep them in — nothing loads it automatically, so export them in your
shell or set them in your process manager.

| Variable | Default | Meaning |
| --- | --- | --- |
| `DATABASE_URL` | `sqlite://mission-flow.sqlite` | Which database to use — see below |
| `PORT` | `8080` | The port the server listens on, and the one its health check probes |
| `SESSION_TTL_DAYS` | `14` | How long a sign-in lasts before it expires |
| `ADMIN_EMAIL` | `admin@missionflow.local` | The first administrator: used when the server starts on an empty database, and by `seed` |
| `ADMIN_PASSWORD` | made up, shown once in the log | That administrator's password, the same way. At least 10 characters; `changeme123` is never allowed |
| `EVENT_RETENTION_DAYS` | `7` | How long the [event feed](../integrations/events.md) keeps events before pruning |
| `EVENT_LAG_SECONDS` | `5` | How long an event is withheld from the feed so out-of-order commits settle. Must exceed your slowest write; the server warns when one outruns it |
| `EMAIL_DELIVERY` | unset | `log` writes [email](../admin/email.md) to the server log and marks it sent, without delivering it. For trying Mission Flow out |
| `ENCRYPTION_KEY` | unset | The key for [encrypted fields](../admin/fields.md#encrypted-fields) and saved [email](../admin/email.md) passwords and sign-ins. At least 32 characters; `go run . generate-key` (in `server/`) makes one |
| `ENCRYPTION_KEY_PREVIOUS` | unset | The old key, only while [changing keys](../admin/fields.md#changing-the-key) |
| `WEB_ROOT` | unset | A folder of built web app files to serve instead of the ones built into the server. Unset, the server serves its own; with neither, it serves the API alone |

The port is a command-line flag, not a variable:

```bash
cd server && go run . serve --hostname 0.0.0.0 --port 9000
```

## Choosing a database

Mission Flow runs on **SQLite** (the default) or **Postgres**, chosen entirely
by `DATABASE_URL`. Both are supported paths, and the same test suite runs
against both on every change.

```bash
DATABASE_URL=sqlite://mission-flow.sqlite                     # the default: a file beside where the server starts
DATABASE_URL=sqlite:///var/lib/mission-flow/db.sqlite         # a file, absolute
DATABASE_URL=postgres://user:password@host:5432/missionflow   # Postgres
```

SQLite needs nothing installed — no server, no container, no credentials. The
whole system is one file you can copy or back up with `cp`.

### Which to pick

| | Postgres | SQLite |
| --- | --- | --- |
| Setup | A server to run and back up | One file |
| Concurrent writes | Many at once | One at a time; readers are never blocked |
| Filtering a multi-select field | Indexed | Scans the object |
| Everything else | Indexed | Indexed |

For a single organisation with a handful of staff editing records, SQLite is
genuinely enough, and much less to operate. Choose Postgres when several people
write at once all day, when the data runs to hundreds of thousands of records,
or when your hosting already provides it.

**You can change your mind**, but not in place: there is no built-in migration
between the two, so switching means exporting and re-importing.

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
cd server && go run . reindex
```

Creates any per-field index a saved schema expects and drops ones it no longer
does, and rebuilds the search index. Normally unnecessary — saving an object does this — but useful after
restoring a database, or if a build was interrupted. It only touches what
differs.

## Running the tests

```bash
cd server && go test ./...
```

The suite covers the formula language, the schema guardrails, and the record,
query, formula and indexing behaviour against a real database.

SQLite runs always — it needs nothing installed. To run the same tests against
Postgres as well, point `TEST_DATABASE_URL` at a database they may create and
drop tables in:

```bash
cd server && TEST_DATABASE_URL=postgres://missionflow:missionflow@localhost:5433/missionflow_test go test ./...
```

Every integration test runs once per available engine, so a change that works on
one and breaks the other fails the build.

The web app has its own copy of the formula language, so forms can show a
formula's answer before saving. `cd web && npm test` runs it against the same
cases as the server (`server/internal/formula/testdata/cases.json`), so the two
cannot drift apart. `make test` runs both suites.

---

Next: [Going to production](production.md)
