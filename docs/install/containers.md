[Documentation](../README.md) › [Installation](README.md)

# Running in containers

The whole system — database, API and web app — runs from one compose file. This
is the path to use for a server; the [Quickstart](quickstart.md) is for working
on the code.

## Start everything

```bash
docker compose up -d --build
docker compose --profile seed run --rm seed
```

The first command builds both images, starts Postgres, runs the migrations and
brings up the API and web app. The second loads the starter schema and creates
the first administrator. It's a separate step because seeding is a one-time
decision, not something a restart should repeat.

**Check:**

```bash
docker compose ps
```

`db`, `api` and `web` all show `running`, and `db` and `api` show `(healthy)`.
Then open <http://localhost:3000> and sign in.

## The services

| Service | Image | Port | What it does |
| --- | --- | --- | --- |
| `db` | `postgres:16-alpine` | 5433 → 5432 | Stores everything; data lives in the `pgdata` volume |
| `api` | built from `server/` | 8080 → 8080 | The Vapor API |
| `web` | built from `web/` | 3000 → 80 | nginx serving the built Vue app, proxying `/api` to the API |

Two more run and exit rather than staying up:

| Service | When it runs | What it does |
| --- | --- | --- |
| `migrate` | Automatically, before `api` starts | Creates or updates the system tables |
| `seed` | Only with `--profile seed` | Loads the starter schema and the first administrator |

`api` will not start until `migrate` has finished successfully, and `web` will
not start until `api` reports healthy, so `docker compose up` either comes up in
a working order or stops at the step that failed.

## Why the web container proxies the API

The browser talks only to the web container, which forwards `/api` to the API
container over the compose network. Everything is therefore same-origin, so the
session cookie is sent without any CORS configuration, and the API doesn't have
to be exposed publicly at all — you can drop the `api` port mapping in
production and nothing in the browser notices.

## Running without Postgres

The compose file runs Postgres because that is the right default for a shared
server. For a small installation you can drop it and give the API a SQLite file
on a volume instead:

```yaml
services:
  api:
    environment:
      DATABASE_URL: sqlite:///data/mission-flow.sqlite
    volumes:
      - missionflow-data:/data
```

Then `db` and `migrate` are no longer needed as separate services — run
`docker compose run --rm api migrate --yes` once, and `seed` the same way.
Back up by copying the file out of the volume.

## Configuration

Compose reads a `.env` file in the project root. Copy `.env.example` and edit
it; every value has a working default, so an empty file is fine to start with.

| Variable | Default | What it controls |
| --- | --- | --- |
| `POSTGRES_USER` / `POSTGRES_PASSWORD` / `POSTGRES_DB` | `missionflow` | Database credentials, used by both `db` and `api` |
| `DB_PORT` | `5433` | Host port for Postgres |
| `API_PORT` | `8080` | Host port for the API |
| `WEB_PORT` | `3000` | Host port for the web app |
| `SESSION_TTL_DAYS` | `14` | How long a sign-in lasts |
| `SESSION_COOKIE_SECURE` | `false` | Set to `true` once HTTPS reaches the browser |
| `ADMIN_EMAIL` / `ADMIN_PASSWORD` | `admin@missionflow.local` / `changeme123` | Used by the `seed` service |

**Set `ADMIN_EMAIL` and `ADMIN_PASSWORD` before seeding.** The defaults are
published in this repository.

**`SESSION_COOKIE_SECURE` matters.** Browsers refuse `Secure` cookies over plain
HTTP, except on localhost. Leave it `false` for local use; set it to `true` the
moment you put a TLS-terminating proxy in front of the web container, so the
cookie can't travel unencrypted.

## Everyday commands

| Command | What it does |
| --- | --- |
| `make up` | Build and start everything |
| `make down` | Stop everything, keeping the data |
| `make logs` | Follow the API and web logs |
| `make ps` | Show service status |
| `make seed-docker` | Run the seed service |
| `docker compose down -v` | Stop everything **and delete the database** |

To apply code changes, rebuild: `docker compose up -d --build`. Migrations run
again automatically on the way up, and re-running them is safe — the migration
runner tracks what it has already applied.

## What's in the images

**API** — a two-stage build. Swift compiles a release binary with a statically
linked standard library, and the runtime stage is plain `ubuntu:noble` with the
binary, a CA bundle and `curl` for the health check. No toolchain ships in the
final image, and it runs as a non-root `missionflow` user.

**Web** — Node builds the app (type-check included), then the bundle is copied
into `nginx:alpine`. No Node runtime in the final image. nginx serves the
content-hashed assets with a one-year cache, the HTML with none, and falls back
to `index.html` so client-side routes survive a refresh.

## Putting it behind TLS

The web container speaks plain HTTP on port 80, which is what you want behind a
reverse proxy that terminates TLS (nginx, Caddy, a cloud load balancer). Point
the proxy at the `web` service, set `SESSION_COOKIE_SECURE=true`, and remove the
`api` port mapping so only the web app is reachable from outside. The rest of
[Going to production](production.md) still applies — especially changing the
seeded administrator password and backing up the `pgdata` volume.

## Troubleshooting

| Symptom | Cause | Fix |
| --- | --- | --- |
| `api` restarts repeatedly | Database not reachable, or a bad `DATABASE_URL` | `docker compose logs api`; check the Postgres variables match between `db` and `api` |
| `migrate` exits non-zero and `api` never starts | Migration failed | `docker compose logs migrate` — the error names the table or constraint |
| Sign-in appears to succeed but the app returns to the login page | `SESSION_COOKIE_SECURE=true` without HTTPS | Set it to `false`, or put TLS in front |
| `502` from the web container | The API isn't up yet | `docker compose ps`; the `web` service waits for a healthy `api`, so this means the API became unhealthy after starting |
| Port already allocated | Something else uses 3000, 8080 or 5433 | Change `WEB_PORT`, `API_PORT` or `DB_PORT` in `.env` |
| The first API build takes a long time | Swift is compiling Vapor from source | Expect five to fifteen minutes once; later builds reuse the cached dependency layer |

---

Back to [Installation](README.md)
