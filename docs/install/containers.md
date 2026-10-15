[Documentation](../README.md) › [Installation](README.md)

# Running in containers

The whole system runs from one compose file. This is the path to use for a
server; the [Quickstart](quickstart.md) is for working on the code.

## Start everything

```bash
docker compose up -d --build
```

This builds the image, starts Postgres, runs the migrations, loads the starter
schema and the first administrator, and brings up the app behind Caddy. Seeding
only happens on a database with no users yet, so a restart never repeats it or
brings back an admin you renamed or removed.

**Check:**

```bash
docker compose ps
```

`db`, `app` and `caddy` all show `running`, with `db` and `app` `(healthy)`.
Then open <http://localhost> and sign in.

## The services

| Service | Image | What it does |
| --- | --- | --- |
| `db` | `postgres:16-alpine` | Stores everything; data lives in the `pgdata` volume |
| `app` | built from this repository | The API **and** the web app, in one process |
| `caddy` | `caddy:2-alpine` | Terminates TLS and forwards everything to `app` |

Two more run and exit rather than staying up:

| Service | When it runs | What it does |
| --- | --- | --- |
| `migrate` | Automatically, before `app` starts | Creates or updates the system tables |
| `seed` | Automatically, after `migrate`, on a database with no users | Loads the starter schema and the first administrator |

To seed again anyway — say, to add starter objects you deleted — run
`docker compose run --rm seed seed`. It only adds what's missing.

`app` will not start until `migrate` and `seed` have finished successfully, and `caddy` will
not start until `app` reports healthy, so `docker compose up` either comes up in
a working order or stops at the step that failed.

## One process serves both halves

The app serves its own front end. A request for `/api/…` is the API, a request
for a built asset is a file, and anything else is the single-page app — all
decided in one place, in the server, next to the routes it describes.

That leaves Caddy with one job: TLS. Its whole configuration is

```
{$DOMAIN} {
	encode zstd gzip
	reverse_proxy app:8080
}
```

There is nothing in it that can drift out of step with the application, which is
the reason for the arrangement. `app` publishes no port of its own, so Caddy is
the only way in.

## HTTPS, without an ACME client

Set `DOMAIN` to a public hostname that resolves to the machine:

```bash
DOMAIN=crm.example.org
```

Caddy then obtains a certificate from Let's Encrypt on first start and renews it
before expiry, with nothing to install and no renewal to schedule. Ports 80 and
443 have to be reachable from the internet for the challenge to succeed.

Leave `DOMAIN` unset and Caddy serves plain HTTP on port 80, which is what a
local trial or a LAN install wants — you cannot get a public certificate for a
hostname with no public DNS record anyway.

> Keep the `caddy_data` volume. It holds the certificates and the ACME account
> key; losing it means asking Let's Encrypt for everything again, against their
> rate limits.

Session cookies follow along on their own. Caddy terminates TLS and forwards
plain HTTP, so the app cannot tell from the connection whether the browser is
on HTTPS — it reads Caddy's `X-Forwarded-Proto` instead. Set `DOMAIN` and the
cookie is marked `Secure`; leave it unset and it isn't, which is what a
plain-HTTP trial needs, because browsers refuse `Secure` cookies over HTTP
except on localhost. `SESSION_COOKIE_SECURE` overrides this, for a proxy that
forwards no such header.

## Running without Postgres

The compose file runs Postgres because that is the right default for a shared
server. For a small installation you can drop it and give the app a SQLite file
on a volume instead:

```yaml
services:
  app:
    environment:
      DATABASE_URL: sqlite:///data/mission-flow.sqlite
    volumes:
      - missionflow-data:/data
```

Then `db` and `migrate` are no longer needed as separate services — run
`docker compose run --rm app migrate --yes` once, and `seed` the same way.
Back up by copying the file out of the volume.

## Configuration

Compose reads a `.env` file in the project root. Copy `.env.example` and edit
it; every value has a working default, so an empty file is fine to start with.

| Variable | Default | What it controls |
| --- | --- | --- |
| `DOMAIN` | unset (`:80`) | Public hostname. Set it for automatic HTTPS |
| `HTTP_PORT` / `HTTPS_PORT` | `80` / `443` | Host ports Caddy listens on |
| `POSTGRES_USER` / `POSTGRES_PASSWORD` / `POSTGRES_DB` | `missionflow` | Database credentials, used by both `db` and `app` |
| `DB_PORT` | `5433` | Host port for Postgres |
| `SESSION_TTL_DAYS` | `14` | How long a sign-in lasts |
| `TRUSTED_PROXY` | `true` | Believe Caddy's forwarding headers. True because Caddy sets them |
| `SESSION_COOKIE_SECURE` | worked out per request | Only to override, for a proxy forwarding no `X-Forwarded-Proto` |
| `EVENT_RETENTION_DAYS` / `EVENT_LAG_SECONDS` | `7` / `5` | The [event feed](../integrations/events.md) |
| `ADMIN_EMAIL` / `ADMIN_PASSWORD` | `admin@missionflow.local` / `changeme123` | Used by the `seed` service |

**Set `ADMIN_EMAIL` and `ADMIN_PASSWORD` before seeding.** The defaults are
published in this repository.

**Leave `TRUSTED_PROXY` alone unless you remove Caddy.** Anyone can send
forwarding headers, so a server reachable directly must not believe them — the
[audit log](../admin/audit-log.md) would record whatever address a caller chose
to claim, and the cookie flag would follow whatever they asserted. Behind Caddy
they are set for you and can be trusted.

## Everyday commands

| Command | What it does |
| --- | --- |
| `make up` | Build and start everything |
| `make down` | Stop everything, keeping the data |
| `make logs` | Follow the app and Caddy logs |
| `make ps` | Show service status |
| `make seed-docker` | Run the seed service |
| `docker compose down -v` | Stop everything **and delete the database and certificates** |

To apply code changes, rebuild: `docker compose up -d --build`. Migrations run
again automatically on the way up, and re-running them is safe — the migration
runner tracks what it has already applied.

## What's in the image

One image, built in three stages:

1. **Node** builds the web app — type-check included — and writes a `.br` and a
   `.gz` beside every compressible file.
2. **Swift** compiles a release binary with a statically linked standard
   library, then strips it — the symbols are more than half its size and
   nothing in production reads them.
3. The runtime stage is plain `ubuntu:noble` carrying the binary, the built web
   app and a CA bundle. No HTTP client: the container's health check is
   `App health`, a subcommand of the binary, so the image carries neither
   `curl` nor the TLS and Kerberos libraries that come with it.

No toolchain of either kind ships in the final image, and it runs as a non-root
`missionflow` user.

Because one image carries both halves, a change to either rebuilds it. The
dependency layers are cached separately, so a source-only change does not
re-fetch Vapor or re-run `npm ci`.

## Troubleshooting

| Symptom | Cause | Fix |
| --- | --- | --- |
| `app` restarts repeatedly | Database not reachable, or a bad `DATABASE_URL` | `docker compose logs app`; check the Postgres variables match between `db` and `app` |
| `migrate` exits non-zero and `app` never starts | Migration failed | `docker compose logs migrate` — the error names the table or constraint |
| Sign-in appears to succeed but the app returns to the login page | A `Secure` cookie over plain HTTP | Unset `SESSION_COOKIE_SECURE` and let the app decide, or set `DOMAIN` so Caddy serves HTTPS |
| Caddy logs an ACME failure | Ports 80/443 not reachable, or `DOMAIN` doesn't resolve here | Check DNS and the firewall; Caddy retries on its own once they are right |
| A browser warns about the certificate | `DOMAIN` unset, so Caddy is serving plain HTTP | Set `DOMAIN` to a real hostname |
| `502` from Caddy | The app isn't up yet | `docker compose ps`; `caddy` waits for a healthy `app`, so this means the app became unhealthy after starting |
| Port already allocated | Something else uses 80, 443 or 5433 | Change `HTTP_PORT`, `HTTPS_PORT` or `DB_PORT` in `.env` |
| `pull access denied for mission-flow` | An older checkout, where Compose looked for the app image in a registry before building it | Pull the latest `docker-compose.yml`, which marks that image build-only; the message is otherwise harmless — the build follows it |
| The first build takes a long time | Swift is compiling Vapor from source | Expect five to fifteen minutes once; later builds reuse the cached dependency layer |

---

Back to [Installation](README.md)
