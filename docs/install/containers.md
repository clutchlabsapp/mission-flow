[Documentation](../README.md) › [Installation](README.md)

# Running in containers

This is the path to use for a server; the [Quickstart](quickstart.md) is for
working on the code. There are two compose files:

| File | For |
| --- | --- |
| `docker-compose.yml` | Building the image from this repository (`docker compose build`, then `docker compose push` to publish it). It runs the app alone, with no port published |
| `docs/docker-compose.example.yml` | A server: the published image behind Caddy, with Postgres optional |

## Start everything

From the root of a checkout of this repository, since Caddy is built from its
`caddy/` folder:

```bash
docker compose -f docs/docker-compose.example.yml --project-directory . up -d
```

`--project-directory .` makes the file's relative paths — `caddy/` and the
`./mission-flow` data folder — mean the repository root rather than `docs/`.

This brings up the app behind Caddy. On its first start the app sets up a SQLite
database in the `mission-flow` folder: the tables, the starter schema and the
first administrator. Later starts apply any new migrations and
nothing else — the starter data only goes into a database with no users yet, so
a restart never brings back an admin you renamed or removed.

**Check:**

```bash
docker compose ps
```

`mission-flow` and `caddy` show `running`, with `mission-flow` `(healthy)`.
Then open <http://localhost> and sign in.

## The services

| Service | Image | What it does |
| --- | --- | --- |
| `mission-flow` | built from this repository | The API **and** the web app, in one process |
| `caddy` | `caddy:2-alpine` | Terminates TLS and forwards everything to `mission-flow` |
| `db` | `postgres:16-alpine` | Only with the `postgres` profile — see below. Data lives in the `pgdata` volume |

`caddy` does not start until `mission-flow` reports healthy, and `mission-flow` only reports
healthy once its database is set up, so `docker compose up` either comes up in
a working order or stops with the reason in `docker compose logs mission-flow`.

## One-off commands

Anything other than serving is a command run in a throwaway copy of the app
container — same image, same settings, same data:

```bash
docker compose run --rm mission-flow seed      # add back starter objects you deleted
docker compose run --rm mission-flow reindex   # rebuild the search and field indexes
docker compose run --rm mission-flow migrate   # apply migrations without starting the server
docker compose run --rm mission-flow --help    # every command the binary has
```

`seed` only adds what is missing, and `--email` / `--password` choose the
administrator it creates if there is none:
`docker compose run --rm mission-flow seed --email you@example.org --password "a-long-passphrase"`.

Without Compose, the image works the same way with `docker run`, given the
volume that holds its data:

```bash
docker run -d --name mission-flow -p 8080:8080 -v missionflow:/data yourname/mission-flow:1.0
docker run --rm -v missionflow:/data yourname/mission-flow:1.0 seed
```

With no proxy in front, the app assumes HTTPS and marks its sign-in cookie
`Secure`, which browsers accept over plain HTTP only on `localhost`. To reach it
as `http://some-server:8080` from another machine, add
`-e SESSION_COOKIE_SECURE=false` — or put it behind HTTPS.

## One process serves both halves

The app serves its own front end. A request for `/api/…` is the API, a request
for a built asset is a file, and anything else is the single-page app — all
decided in one place, in the server, next to the routes it describes.

That leaves Caddy with one job: TLS. Its whole configuration is

```
{$DOMAIN} {
	encode zstd gzip
	reverse_proxy mission-flow:8080
}
```

There is nothing in it that can drift out of step with the application, which is
the reason for the arrangement. `mission-flow` publishes no port of its own, so Caddy is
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

## Where the data lives

By default everything is in one SQLite file, `/data/mission-flow.sqlite`, in
the `appdata` volume. Back it up by copying that file out while the app is
stopped:

```bash
docker compose stop mission-flow
docker compose cp mission-flow:/data/mission-flow.sqlite ./backup.sqlite
docker compose start mission-flow
```

## Running on Postgres

Put these two lines in `.env`, then `docker compose up -d --build`:

```bash
COMPOSE_PROFILES=postgres
DATABASE_URL=postgres://missionflow:missionflow@db:5432/missionflow
```

**Upgrading an install that already runs on Postgres:** add these lines to
`.env` *before* the next `up`. Without them the app starts on a new, empty
SQLite database; your Postgres data is untouched in the `pgdata` volume, just
not used.

The profile starts the `db` service, and `mission-flow` waits for it to be healthy. Keep the user, password and database name in that URL in step
with `POSTGRES_USER`, `POSTGRES_PASSWORD` and `POSTGRES_DB`. See
[Which to pick](configuration.md#which-to-pick). Switching an existing install
is not in place: export and re-import the data.

## Configuration

Compose reads a `.env` file in the project root. Copy `.env.example` and edit
it; every value has a working default, so an empty file is fine to start with.

| Variable | Default | What it controls |
| --- | --- | --- |
| `DOMAIN` | unset (`:80`) | Public hostname. Set it for automatic HTTPS |
| `HTTP_PORT` / `HTTPS_PORT` | `80` / `443` | Host ports Caddy listens on |
| `DATABASE_URL` | `sqlite:///data/mission-flow.sqlite` | Which database the app uses |
| `COMPOSE_PROFILES` | unset | `postgres` to run the `db` service |
| `POSTGRES_USER` / `POSTGRES_PASSWORD` / `POSTGRES_DB` | `missionflow` | Postgres profile only: the `db` service's credentials |
| `DB_PORT` | `5433` | Postgres profile only: its port on the host's loopback |
| `SESSION_TTL_DAYS` | `14` | How long a sign-in lasts |
| `TRUSTED_PROXY` | `true` | Believe Caddy's forwarding headers. True because Caddy sets them |
| `SESSION_COOKIE_SECURE` | worked out per request | Only to override, for a proxy forwarding no `X-Forwarded-Proto` |
| `EVENT_RETENTION_DAYS` / `EVENT_LAG_SECONDS` | `7` / `5` | The [event feed](../integrations/events.md) |
| `ADMIN_EMAIL` / `ADMIN_PASSWORD` | `admin@missionflow.local` / `changeme123` | The first administrator, created on the first start |

**Set `ADMIN_EMAIL` and `ADMIN_PASSWORD` before the first `up`.** The defaults
are published in this repository, and changing them later does not change the
administrator already created — change the password in the app instead.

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
| `make seed-docker` | `docker compose run --rm mission-flow seed` |
| `docker compose down -v` | Stop everything **and delete the database and certificates** |

To apply code changes, rebuild: `docker compose up -d --build`. The app applies
new migrations as it starts, and only new ones — the migration runner tracks
what it has already applied.

## Running a published image

The app image is built from the `Dockerfile` at the repository root. It holds
the app and nothing else: Caddy, credentials and the other settings come from
`docker-compose.yml` and `.env` (or `docker run -e`). That way one published
image works for every install.

**Publish it** to Docker Hub, or any registry:

```bash
docker login
make push APP_IMAGE=yourname/mission-flow:1.0
```

For servers on both Intel and ARM, build both platforms in one push:

```bash
docker buildx build --platform linux/amd64,linux/arm64 -t yourname/mission-flow:1.0 --push .
```

The ARM half is emulated on an Intel machine, so expect that build to be slow.

**Run it** with `docs/docker-compose.example.yml`, as in
[Start everything](#start-everything): it pulls `clutchlabsapp/mission-flow:latest`
rather than building. To run your own, change its `image:` line. Caddy is still
built from `caddy/` in this repository.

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
| `mission-flow` restarts repeatedly | Database not reachable, or a bad `DATABASE_URL` | `docker compose logs mission-flow`; on Postgres, check `COMPOSE_PROFILES=postgres` is set and the credentials in `DATABASE_URL` match the `POSTGRES_*` variables |
| `mission-flow` exits as it starts and never turns healthy | Setting up the database failed | `docker compose logs mission-flow` — the error names the table or constraint |
| Sign-in appears to succeed but the app returns to the login page | A `Secure` cookie over plain HTTP | Unset `SESSION_COOKIE_SECURE` and let the app decide, or set `DOMAIN` so Caddy serves HTTPS |
| Caddy logs an ACME failure | Ports 80/443 not reachable, or `DOMAIN` doesn't resolve here | Check DNS and the firewall; Caddy retries on its own once they are right |
| A browser warns about the certificate | `DOMAIN` unset, so Caddy is serving plain HTTP | Set `DOMAIN` to a real hostname |
| `502` from Caddy | The app isn't up yet | `docker compose ps`; `caddy` waits for a healthy `mission-flow`, so this means the app became unhealthy after starting |
| Port already allocated | Something else uses 80, 443 or 5433 | Change `HTTP_PORT`, `HTTPS_PORT` or `DB_PORT` in `.env` |
| `pull access denied for mission-flow` | An older checkout, where Compose looked for the app image in a registry before building it | Pull the latest `docker-compose.yml`, which marks that image build-only; the message is otherwise harmless — the build follows it |
| The first build takes a long time | Swift is compiling Vapor from source | Expect five to fifteen minutes once; later builds reuse the cached dependency layer |

---

Back to [Installation](README.md)
