---
layout: "doc"
title: "Running in containers"
source: "docs/install/containers.md"
---

[Documentation](../) › [Installation](./)

# Running in containers

Mission Flow is published as one image on Docker Hub,
[`clutchlabsapp/mission-flow`](https://hub.docker.com/r/clutchlabsapp/mission-flow).
Running it needs Docker and one compose file, not a copy of this repository.
This is the way to run a server. The [Quickstart](quickstart.html) is for working
on the code, and [Building the image](#building-the-image) is for publishing it.

## Start everything

```bash
mkdir mission-flow && cd mission-flow
curl -o docker-compose.yml https://raw.githubusercontent.com/clutchlabsapp/mission-flow/main/docs/docker-compose.example.yml
docker compose up -d
```

That pulls the app and Caddy and starts them. On its first start the app sets
up a SQLite database in the `data` folder beside the compose file: the tables,
the starter schema, and the first administrator. Later starts apply any new
database changes (migrations) and nothing else. The starter data only goes into
a database with no users yet, so a restart never brings back an admin you
renamed or removed.

**Set `ADMIN_EMAIL` and `ADMIN_PASSWORD` in `.env` before that first start.**
Otherwise the administrator is `admin@missionflow.local`, with a password
printed once in the log. Changing these values later doesn't change the
administrator already created. Change the password in the app instead.

**Set `ENCRYPTION_KEY` in `.env` too.** Without it, nobody can use
[two-step sign-in](../admin/users-and-profiles.html#require-two-step-sign-in),
so administrators sign in with their password alone. To make a key, run
`docker compose run --rm mission-flow generate-key`. The key is the last line
it prints. Keep a copy somewhere off the server: without the key, a backup's
encrypted values can't be read.

**Check:**

```bash
docker compose ps
```

`mission-flow` and `caddy` show `running`, with `mission-flow` `(healthy)`. Then
open <http://localhost> and sign in. `caddy` doesn't start until `mission-flow`
reports healthy, so `docker compose up` either comes up working or stops with
the reason in `docker compose logs mission-flow`.

| Service | Image | What it does |
| --- | --- | --- |
| `mission-flow` | `clutchlabsapp/mission-flow` | The API **and** the web app, in one program |
| `caddy` | `caddy:2-alpine` | Handles HTTPS and passes everything on to `mission-flow` |
| `db` | `postgres:16-alpine` | Only with the `postgres` profile. See [Running on Postgres](#running-on-postgres) |

## One-off commands

Anything other than serving is a command run in a throwaway copy of the app
container, with the same image, settings, and data:

```bash
docker compose run --rm mission-flow seed      # add back starter objects you deleted
docker compose run --rm mission-flow reindex   # rebuild the search and field indexes
docker compose run --rm mission-flow migrate   # apply migrations without starting the server
docker compose run --rm mission-flow generate-key  # print a new ENCRYPTION_KEY
docker compose run --rm mission-flow rekey     # re-encrypt with a new ENCRYPTION_KEY
docker compose run --rm mission-flow reset-mfa --email someone@example.org  # turn off someone's two-step sign-in
docker compose run --rm mission-flow --help    # every command the binary has
```

`seed` only adds what's missing, and `--email` and `--password` choose the
administrator it creates if there's none:
`docker compose run --rm mission-flow seed --email you@example.org --password "a-long-passphrase"`.

## The data folder

Everything the app stores, the database and uploaded files, lives in `data`,
next to the compose file. Back that folder up. Copy it while the app is
stopped:

```bash
docker compose stop mission-flow
cp -a data data-backup-$(date +%F)
docker compose start mission-flow
```

The app never runs as root, so it needs a folder it may write to. The container
starts as root only long enough to arrange that, then runs the app as an
ordinary user:

- **`PUID` and `PGID` set** (in `.env`): the app runs as that user, and a folder
  that user can't write to is handed over to them. Set them to your own IDs
  (`id -u`, `id -g`) and the files stay yours.
- **Left unset**: the app runs as the image's own user, `missionflow`, ID
  10001, and takes over a folder it can't write to as that user. The ID is
  fixed, so it's the same on every host and every build. To build with
  another, see [Building the image](#building-the-image).
- **`PUID` or `PGID` set to 0, or to something other than a number**: the
  container stops with a message saying so. The app doesn't run as root.

Every start says which of these happened, at the top of the log:

```text
$ docker compose logs mission-flow | head -3
[ STARTUP ] Running as user 1000:1000 (from PUID and PGID).
[ STARTUP ] /data belongs to 0:0, which user 1000 cannot write to; handing it over (chown -R 1000:1000 /data).
```

The container leaves a folder that's already writable exactly as it is. Don't
also set `user:` in the compose file. The container then can't arrange
anything, and if that user can't write to the folder, the app stops with a
message saying which folder and what to do.

## Why one program serves both the API and the web app

The app serves its own web pages. A request for `/api/…` goes to the API, a
request for a built file gets that file, and anything else gets the web app.
The server decides all of that in one place, next to the routes it describes.

That leaves Caddy with one job: HTTPS. Its whole configuration sits at the
bottom of the compose file:

```
${DOMAIN:-:80} {
  encode zstd gzip
  reverse_proxy mission-flow:8080
}
```

Nothing in it can drift out of step with the app, which is why we set it up
this way. `mission-flow` publishes no port of its own, so Caddy is the only way
in.

## Getting HTTPS without installing anything

Set `DOMAIN` in `.env` to a public hostname that resolves to the machine:

```bash
DOMAIN=crm.example.org
```

Caddy then gets a certificate from Let's Encrypt on first start and renews it
before it expires, with nothing to install and no renewal to schedule. Ports 80
and 443 must be reachable from the internet for Let's Encrypt to check the
domain.

Leave `DOMAIN` unset and Caddy serves plain HTTP on port 80, which is what a
trial on your own computer or an install on your office network wants. You
can't get a public certificate for a hostname with no public DNS record anyway.

> Keep the `caddy_data` volume. It holds the certificates and the Let's Encrypt
> account key. Losing it means asking Let's Encrypt for everything again, and
> they limit how often you can ask.

Session cookies follow along on their own. Caddy handles HTTPS and passes
requests on over plain HTTP, so the app can't tell from the connection whether
the browser is on HTTPS. It reads Caddy's `X-Forwarded-Proto` header instead.
Set `DOMAIN` and the cookie is marked `Secure`. Leave it unset and it isn't,
which is what a plain-HTTP trial needs, because browsers refuse `Secure`
cookies over HTTP except on localhost. `SESSION_COOKIE_SECURE` overrides this,
for a proxy that doesn't send that header.

To get a certificate through your DNS provider instead, for a server that isn't
reachable from the internet, you need a Caddy built with that provider's plugin.
[`caddy/Dockerfile`](https://github.com/clutchlabsapp/mission-flow/blob/main/caddy/Dockerfile) in this repository builds one;
publish it and put its name in the compose file's `caddy` service.

## Running on Postgres

Put these two lines in `.env`, then `docker compose up -d`:

```bash
COMPOSE_PROFILES=postgres
DATABASE_URL=postgres://missionflow:missionflow@db:5432/missionflow
```

The profile starts the `db` service, and the app waits for it to be healthy.
Keep the user, password, and database name in that URL in step with
`POSTGRES_USER`, `POSTGRES_PASSWORD`, and `POSTGRES_DB`, and change the
password from the default. See [Which to pick](configuration.html#which-to-pick).
You can't switch an existing install in place. Export the data and import it
again.

## Configuration

Compose reads a `.env` file beside the compose file. Every value has a working
default, so an empty file, or none, is fine to start with.

| Variable | Default | What it controls |
| --- | --- | --- |
| `ADMIN_EMAIL`, `ADMIN_PASSWORD` | `admin@missionflow.local`, and a password made up and shown once in the log | The first administrator, created on the first start |
| `DOMAIN` | unset (`:80`) | The hostname people use. Set it for automatic HTTPS |
| `HTTP_PORT`, `HTTPS_PORT` | `80`, `443` | Ports on the host that Caddy listens on |
| `PUID`, `PGID` | unset (`10001`) | Who the app runs as, and who owns the `data` folder |
| `DATABASE_URL` | `sqlite:///data/mission-flow.sqlite` | Which database the app uses |
| `COMPOSE_PROFILES` | unset | `postgres` to run the `db` service |
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | `missionflow` | Postgres profile only: the `db` service's user name, password, and database |
| `SESSION_TTL_DAYS` | `14` | How long a sign-in lasts |
| `EVENT_RETENTION_DAYS`, `EVENT_LAG_SECONDS` | `7`, `5` | The [event feed](../integrations/events.html) |
| `EMAIL_DELIVERY` | unset | `log` to log [email](../admin/email.html) instead of sending it |
| `ENCRYPTION_KEY` | unset | The key for [encrypted fields](../admin/fields.html#encrypted-fields), saved email passwords, and [two-step sign-in](../admin/users-and-profiles.html#require-two-step-sign-in), at least 32 characters. Keep a copy off the server |
| `ENCRYPTION_KEY_PREVIOUS` | unset | The old key, only while [changing keys](../admin/fields.html#changing-the-key) |

`TRUSTED_PROXY` is set to `true` in the compose file itself, because Caddy sets
the forwarding headers. Anyone can send those headers, so a server people can
reach directly must not believe them. Leave it alone unless you remove Caddy.

## Everyday commands

From the folder holding the compose file:

| Command | What it does |
| --- | --- |
| `docker compose ps` | Show service status |
| `docker compose logs -f mission-flow` | Follow the app's log |
| `docker compose pull && docker compose up -d` | Upgrade to the latest image. New migrations apply as it starts |
| `docker compose down` | Stop everything, keeping the data |
| `docker compose run --rm mission-flow …` | A [one-off command](#one-off-commands) |
| `docker compose run --rm mission-flow version` | Show which release is installed |

## Choosing a version

Each release has a number, major.minor.patch, such as `0.1.0`. We publish the
image as `clutchlabsapp/mission-flow:0.1.0` and as `latest`. The running
release shows at the bottom of the navigation, and in the answer at `/health`
for people signed in.

Until 1.0.0, a minor release (`0.2.0`) may change how things work, and a patch
release (`0.1.1`) only fixes them. To upgrade only when you choose, put a
release in the compose file instead of `latest`:

```yaml
    image: clutchlabsapp/mission-flow:0.1.0
```

Then read what changed in the
[changelog](https://github.com/clutchlabsapp/mission-flow/blob/main/CHANGELOG.md)
before changing the number.

## Running without Compose

The image runs on its own too:

```bash
docker run -d --name mission-flow -p 8080:8080 \
  -e PUID=$(id -u) -e PGID=$(id -g) -v ./data:/data clutchlabsapp/mission-flow
docker run --rm -v ./data:/data clutchlabsapp/mission-flow seed
```

With no proxy in front, the app assumes HTTPS and marks its sign-in cookie
`Secure`, which browsers accept over plain HTTP only on `localhost`. To reach it
as `http://some-server:8080` from another machine, add
`-e SESSION_COOKIE_SECURE=false`, or put it behind HTTPS.

## Building the image

This repository builds the image. The `docker-compose.yml` at its root exists
for that:

```bash
docker compose build     # build clutchlabsapp/mission-flow:latest from this checkout
docker compose push      # publish it
```

`make image` and `make push` do the same with plain `docker build`, and
`make push APP_IMAGE=yourname/mission-flow:1.0` publishes under another name.
For servers on both Intel and ARM processors, build both in one push:

```bash
docker buildx build --platform linux/amd64,linux/arm64 -t clutchlabsapp/mission-flow:latest --push .
```

On an Intel machine, Docker imitates ARM to build that half, so that build is
slow.

The image's own user is ID 10001, group 10001. If that matches an account on
your host that it shouldn't, build with other IDs:

```bash
docker build --build-arg APP_UID=20001 --build-arg APP_GID=20001 -t mission-flow .
```

The root compose file can also run what it built, with no port published, such
as for a quick look with `docker compose run --rm mission-flow --help`.

## What's in the image

One image, built in three stages:

1. **Node** builds the web app, checking its types, and writes compressed `.br`
   and `.gz` copies beside every file that compresses.
2. **Go** compiles one self-contained program with the built web app inside it,
   without the debugging information nothing in production reads.
3. The final stage is plain `ubuntu:noble` carrying the program, the
   certificates it needs to trust HTTPS sites, and `entrypoint.sh`. There's no
   web client: the container's health check is `./App health`, a command built
   into the program, so the image carries neither `curl` nor the TLS and
   Kerberos libraries that come with it.

The final image holds neither the Node nor the Go build tools. `entrypoint.sh`
starts as root to make the data folder writable, then runs the app as
`PUID:PGID` or the image's `missionflow` user.

Because one image carries both the API and the web app, a change to either
rebuilds it. Docker caches the downloaded dependencies separately, so a change
to the source alone doesn't download Go modules or run `npm ci` again.

## Troubleshooting

| Symptom | Cause | Fix |
| --- | --- | --- |
| `mission-flow` exits with "Cannot write to /data" | The compose file sets `user:` (or `docker run --user`), and that user can't write to the folder | Remove `user:` and set `PUID` and `PGID` instead. The container then fixes the folder itself |
| `mission-flow` restarts again and again | Database not reachable, or a bad `DATABASE_URL` | Run `docker compose logs mission-flow`. On Postgres, check `COMPOSE_PROFILES=postgres` is set and the user name and password in `DATABASE_URL` match the `POSTGRES_*` variables |
| `mission-flow` exits saying fields are encrypted | `ENCRYPTION_KEY` is missing, too short, or not the key they were encrypted with | Set the original key in `.env`. See [Encrypted fields](../admin/fields.html#the-key) |
| `mission-flow` exits as it starts and never turns healthy | Setting up the database failed | Run `docker compose logs mission-flow`. The error names the table or rule that failed |
| The log says the web app has no `index.html`, and only the API answers | An image from before 17 October 2026, run as a user other than its own | `docker compose pull`; newer images are readable by any user |
| Sign-in appears to succeed but the app returns to the login page | A `Secure` cookie over plain HTTP | Unset `SESSION_COOKIE_SECURE` and let the app decide, or set `DOMAIN` so Caddy serves HTTPS |
| Caddy logs an ACME failure (it couldn't get a certificate) | Ports 80 and 443 not reachable, or `DOMAIN` doesn't point at this machine | Check DNS and the firewall. Caddy tries again on its own once they're right |
| A browser warns about the certificate | `DOMAIN` unset, so Caddy is serving plain HTTP | Set `DOMAIN` to a real hostname |
| `502` from Caddy | The app isn't up | Run `docker compose ps`. `caddy` waits for a healthy `mission-flow`, so this means the app became unhealthy after starting |
| Port already allocated | Something else uses 80 or 443 | Change `HTTP_PORT` or `HTTPS_PORT` in `.env` |
| The first build takes a long time | npm and Go are downloading dependencies | This happens once. Later builds reuse the cached dependencies |

---

Back to [Installation](./)
