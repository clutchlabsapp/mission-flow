# Installing Mission Flow

This is the supported path: Postgres in Docker, the API and web app running
locally. Follow it top to bottom. Each step ends with a check — if the check
fails, stop there rather than continuing, and see [Troubleshooting](#troubleshooting).

Total time: about ten minutes, most of it waiting for the first Swift build.

## 1. Install the prerequisites

| Tool | Version | Check |
| --- | --- | --- |
| Swift | 5.9 or later (tested on 6.1) | `swift --version` |
| Node.js | 20 or later | `node --version` |
| Docker | any current version | `docker compose version` |
| Make | any | `make --version` |

On macOS, Swift comes with Xcode 16 or later. On Linux, install a toolchain
from [swift.org/install](https://www.swift.org/install/) — the release builds
for Ubuntu untar into `/opt/swift`, and you add `/opt/swift/usr/bin` to `PATH`.

If you already run Postgres 16 locally and would rather not use Docker, skip
step 3 and see [Using your own Postgres](#using-your-own-postgres).

**Check:** all four commands above print a version.

## 2. Get the code

```bash
git clone https://github.com/clutchlabsapp/mission-flow.git
cd mission-flow
```

**Check:** `ls` shows `server/`, `web/`, `docs/`, and `Makefile`.

## 3. Start the database

```bash
make db
```

This runs Postgres 16 in Docker, listening on **port 5433** so it cannot
collide with a Postgres you already run on 5432. Data lives in a Docker volume
called `pgdata` and survives restarts.

**Check:**

```bash
docker compose ps
```

The `db` service shows state `running` and `(healthy)`. If it says `starting`,
wait ten seconds and run it again.

## 4. Create the tables

```bash
make migrate
```

The first run downloads and builds the Swift dependencies. Expect **five to
fifteen minutes** and a lot of scrolling output — this happens once. Later
builds take seconds.

**Check:** the last lines read:

```
[ INFO ] [Migrator] Finished prepare [database-id: psql, migration: App.CreateSchema]
Migration successful
```

## 5. Load the starter schema

```bash
make seed
```

This creates the eight starter objects (Person, Group, Membership, Initiative,
Participation, Transaction, Interaction, Task), their page layouts, two
profiles (Standard User and Read Only), and one administrator.

**Check:** you see eleven `seeded ...` lines, ending with:

```
[ INFO ] seeded admin admin@missionflow.local (password: changeme123)
```

To choose your own credentials instead, run it with arguments — do this before
anyone else can reach the server:

```bash
cd server && swift run App seed --email you@example.org --password "a-long-passphrase"
```

Passwords must be at least 10 characters. `make seed` is safe to re-run: it
skips anything that already exists.

## 6. Start the API

```bash
make server
```

Leave it running and open a second terminal.

**Check:**

```bash
curl http://localhost:8080/health
```

Returns `{"status":"ok"}`.

## 7. Start the web app

```bash
make web
```

**Check:** open <http://localhost:5173>, sign in with the credentials from step
5, and you land on a home page listing six objects — People, Groups,
Initiatives, Transactions, Interactions, Tasks.

That's a working install. Read the [User Guide](user-guide.md) next, or the
[Administrator Guide](admin-guide.md) if you're the one setting it up for others.

## What just got installed

| Piece | Where | Notes |
| --- | --- | --- |
| Postgres 16 | localhost:5433, Docker volume `pgdata` | user/password/database are all `missionflow` |
| API | localhost:8080 | Swift + Vapor |
| Web app | localhost:5173 | Vite dev server, proxies `/api` to port 8080 |

Eight tables get created. Six hold system data (`users`, `user_sessions`,
`profiles`, `object_definitions`, `page_layouts`, `reports`), one — `records` —
holds every CRM record of every object as JSONB, and `_fluent_migrations` is
bookkeeping for the migration runner. Adding fields and objects later never
adds tables.

## Configuration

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

## Running the tests

```bash
cd server && swift test
```

Eighteen tests covering the formula language and the schema guardrails. They
don't need a database.

## Before you put this in front of real users

This is a development setup. For a real deployment:

1. **Change the admin password.** The seeded one is published in this file.
2. **Run with `--env production`.** Session cookies are only marked `Secure` in
   production, so without this they can travel over plain HTTP.
3. **Terminate TLS in front of the app.** The server speaks HTTP; put a reverse
   proxy (nginx, Caddy) in front of it.
4. **Build the web app for production** with `cd web && npm run build`, and
   serve the resulting `dist/` from that same proxy so the browser sees one
   origin.
5. **Back up Postgres.** Every object definition, layout, report and record
   lives there; there is no other state.
6. **Set a strong `DATABASE_URL` password** rather than the `missionflow`
   default from the compose file.

## Troubleshooting

| Symptom | Cause | Fix |
| --- | --- | --- |
| `failed to connect to the docker API` | Docker isn't running | Start Docker Desktop, or use your own Postgres |
| `connection refused` on migrate | Database not up yet | `docker compose ps`, wait for `(healthy)`, retry |
| `relation "object_definitions" does not exist` | Seeded before migrating | Run `make migrate`, then `make seed` |
| `address already in use` on port 5433 | Another Postgres or a leftover container | `docker compose down`, or change the host port in `docker-compose.yml` |
| `address already in use` on port 8080 | Another server is running | Stop it, or use `--port` |
| Sign-in page loads but login fails with a network error | API isn't running | Check `curl http://localhost:8080/health` in another terminal |
| Login says "Invalid email or password" after seeding | Different `ADMIN_EMAIL`/`ADMIN_PASSWORD` were exported when you seeded | Re-run seed with explicit `--email` and `--password` |
| `Password must be at least 10 characters` | Seed or user creation with a short password | Use a longer one |
| First build seems frozen | It's cloning and compiling Vapor | Give it fifteen minutes; watch for `Compiling` lines |
| Everything is empty after a restart | You dropped the Docker volume | `make migrate && make seed` to rebuild the starter schema |

### Starting over

To wipe everything and rebuild from scratch:

```bash
docker compose down -v   # -v deletes the data volume
make db && make migrate && make seed
```
