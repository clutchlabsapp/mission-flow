[Documentation](../README.md) › [Installation](README.md)

# Running in containers

MissionFlow is published as one image on Docker Hub,
[`clutchlabsapp/mission-flow`](https://hub.docker.com/r/clutchlabsapp/mission-flow).
Running it needs Docker and one compose file, not a copy of this repository.
This is the way to run a server. The [Quickstart](quickstart.md) is for working
on the code, and [Building the image](#building-the-image) is for publishing it.

## Start everything

```bash
mkdir mission-flow && cd mission-flow
curl -o docker-compose.yml https://raw.githubusercontent.com/clutchlabsapp/mission-flow/main/docs/docker-compose.example.yml
docker compose up -d
```

This installs `latest`. Until the first full release, that's 0.8.0, an older
build for Intel and AMD computers only. For the version these guides describe,
or on a Raspberry Pi or a Mac with an M-series chip, change `:latest` to
`:prerelease` in `docker-compose.yml` before the last command. See
[Choosing a version](#choosing-a-version).

The last command pulls the app and starts it. On its first start the app sets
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
[two-step sign-in](../admin/users-and-profiles.md#require-two-step-sign-in),
so administrators sign in with their password alone. To make a key, run
`docker compose run --rm mission-flow generate-key`. The key is the last line
it prints. Keep a copy somewhere off the server: without the key, a backup's
encrypted values can't be read.

**Check:**

```bash
docker compose ps
```

`mission-flow` shows `running (healthy)`. Then open <http://localhost:8080> on
the same machine and sign in. If it isn't healthy, the reason is in
`docker compose logs mission-flow`.

The app only answers on that machine, over plain HTTP. To let other people
reach it, [turn on HTTPS](#turning-on-https-without-a-proxy) or
[put a reverse proxy in front](#putting-a-reverse-proxy-in-front).

| Service | Image | What it does |
| --- | --- | --- |
| `mission-flow` | `clutchlabsapp/mission-flow` | The API **and** the web app, in one program |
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
docker compose run --rm mission-flow reset-password --email someone@example.org  # give someone a new password, shown once
docker compose run --rm mission-flow version   # show which release this is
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

That leaves a reverse proxy with one job: HTTPS. Nothing in its setup has to
know the app's addresses, so nothing there can drift out of step with the app.

## Turning on HTTPS without a proxy

The app can get its own HTTPS certificate from
[Let's Encrypt](https://letsencrypt.org), a free service, and renew it before it
runs out. Use this when MissionFlow is the only website on the server.

It works only if:

- you have a domain name, such as `crm.example.org`, whose DNS record points at
  this server;
- the internet can reach the server on ports 80 and 443, because Let's Encrypt
  connects to it to check the domain is yours;
- nothing else on the server uses those two ports.

If the server is only on your office network, or already runs another website,
[put a reverse proxy in front](#putting-a-reverse-proxy-in-front) instead.

1. Add the domain to `.env`, with no `https://`:

   ```bash
   HTTPS_DOMAIN=crm.example.org
   ```

2. In the compose file, replace the line under `ports:` with these two:

   ```yaml
       ports:
         - "80:80"
         - "443:443"
   ```

   If your compose file is from before this setting existed, also add
   `HTTPS_DOMAIN: ${HTTPS_DOMAIN:-}` under `environment:`.

3. Run `docker compose up -d`.

**Check:** `docker compose logs mission-flow` says `HTTPS certificate ready`,
usually within a minute. Then open `https://crm.example.org`. Anyone who types
the address without `https://` is sent to it.

If the log says `could not get an HTTPS certificate`, the end of that line says
why. Fix the cause, then run `docker compose restart mission-flow`. Let's Encrypt
refuses for a while after about 5 failed tries in an hour, so check the DNS
record and your firewall before trying again.

The certificate and its private key are in `data/certificates`. Keep that
folder: without it, every restart asks for a new certificate, and Let's Encrypt
limits how many it gives a domain each week. Using `HTTPS_DOMAIN` means you agree
to [Let's Encrypt's terms](https://letsencrypt.org/repository/). The domain also
appears in public lists of certificates, as with any certificate they give.

Browsers reach the app directly this way, so it ignores `TRUSTED_PROXY`, `PORT`,
and `HTTP_PORT`.

## Putting a reverse proxy in front

Unless you set [`HTTPS_DOMAIN`](#turning-on-https-without-a-proxy), the app
speaks plain HTTP. To serve it over HTTPS, run a reverse proxy in front of it: a web server that holds the certificate, talks HTTPS with browsers, and
passes each request on to the app. Caddy, nginx and Traefik all work. Use the
one you already have.

The compose file publishes the app on `127.0.0.1:8080`, so only a proxy on the
same machine can reach it. A proxy running in Docker can reach it as
`mission-flow:8080` on the same Docker network instead.

Whichever proxy you use, it must:

- pass the original `Host` header on, so links in emails point at your address;
- set `X-Forwarded-Proto` and `X-Forwarded-For`, so the app knows the browser is
  on HTTPS and records the real client address;
- accept request bodies a little bigger than the
  [largest file you allow](../admin/overview.md#files): 11 MB for the usual 10 MB,
  or 26 MB for the most, 25 MB. If a plugin receives files through a webhook,
  allow twice your largest file and 1 MB more.

Caddy and Traefik do all three without being told. nginx needs the lines below.

**Caddy.** Caddy gets and renews a Let's Encrypt certificate on its own:

```
crm.example.org {
  encode zstd gzip
  reverse_proxy 127.0.0.1:8080
}
```

**nginx.** Get a certificate with a tool such as certbot, then:

```nginx
server {
    listen 443 ssl;
    server_name crm.example.org;
    ssl_certificate     /etc/letsencrypt/live/crm.example.org/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/crm.example.org/privkey.pem;

    client_max_body_size 11m;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

**Traefik.** With Traefik already running in Docker, add labels to the
`mission-flow` service and put it on Traefik's network. The names `traefik`,
`websecure` and `letsencrypt` are whatever your Traefik setup calls its
network, HTTPS entry point and certificate resolver:

```yaml
    labels:
      - traefik.enable=true
      - traefik.http.routers.missionflow.rule=Host(`crm.example.org`)
      - traefik.http.routers.missionflow.entrypoints=websecure
      - traefik.http.routers.missionflow.tls.certresolver=letsencrypt
      - traefik.http.services.missionflow.loadbalancer.server.port=8080
    networks: [default, traefik]
```

and at the bottom of the compose file:

```yaml
networks:
  traefik:
    external: true
```

Session cookies follow along on their own. The app can't tell from the
connection whether the browser is on HTTPS, so it reads the proxy's
`X-Forwarded-Proto` header and marks the cookie `Secure` when it says `https`.
`SESSION_COOKIE_SECURE` overrides this, for a proxy that doesn't send that
header.

The app believes those headers because `TRUSTED_PROXY` is `true`. That's safe
while only your proxy can reach the app. If you publish the port to other
machines without a proxy, set `TRUSTED_PROXY=false`, because anyone can send
those headers.

**With more than one proxy, say how many.** If visitors reach Cloudflare first
and then your nginx, set `TRUSTED_PROXY=2`. Each proxy adds the address it was
called from to the end of `X-Forwarded-For`, and a visitor can put anything
before that. So the app counts back from the end and ignores the rest. Too low
a number records a proxy's address for everyone, and then one person's wrong
passwords can block the others. Too high a number lets visitors make up their
address.

## Running on Postgres

Put these two lines in `.env`, then `docker compose up -d`:

```bash
COMPOSE_PROFILES=postgres
DATABASE_URL=postgres://missionflow:missionflow@db:5432/missionflow
```

The profile starts the `db` service, and the app waits for it to be healthy.
Keep the user, password, and database name in that URL in step with
`POSTGRES_USER`, `POSTGRES_PASSWORD`, and `POSTGRES_DB`, and change the
password from the default. See [Which to pick](configuration.md#which-to-pick).
You can't switch an existing install in place. Export the data and import it
again.

## Configuration

Compose reads a `.env` file beside the compose file. Every value has a working
default, so an empty file, or none, is fine to start with.

| Variable | Default | What it controls |
| --- | --- | --- |
| `ADMIN_EMAIL`, `ADMIN_PASSWORD` | `admin@missionflow.local`, and a password made up and shown once in the log | The first administrator, created on the first start |
| `HTTPS_DOMAIN` | unset | The domain to [get an HTTPS certificate for](#turning-on-https-without-a-proxy), so you don't need a reverse proxy |
| `HTTP_PORT` | `8080` | The port on `127.0.0.1` the app is published on, for your reverse proxy |
| `TRUSTED_PROXY` | `true` | Believe the forwarding headers your reverse proxy sets. Set `false` if people can reach the app without the proxy, or the number of proxies if there's more than one |
| `PUID`, `PGID` | unset (`10001`) | Who the app runs as, and who owns the `data` folder |
| `DATABASE_URL` | `sqlite:///data/mission-flow.sqlite` | Which database the app uses |
| `COMPOSE_PROFILES` | unset | `postgres` to run the `db` service |
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | `missionflow` | Postgres profile only: the `db` service's user name, password, and database |
| `SESSION_TTL_DAYS` | `14` | How long a sign-in lasts |
| `EVENT_RETENTION_DAYS`, `EVENT_LAG_SECONDS` | `7`, `5` | The [event feed](../integrations/events.md) |
| `PLUGIN_CATALOG_URL` | MissionFlow's own list | Where the list under [Browse plugins](../admin/plugins.md#browsing-plugins) comes from. `off` turns it off |
| `ENCRYPTION_KEY` | unset | The key for [encrypted fields](../admin/fields.md#encrypted-fields), saved email passwords, and [two-step sign-in](../admin/users-and-profiles.md#require-two-step-sign-in), at least 32 characters. Keep a copy off the server |
| `ENCRYPTION_KEY_PREVIOUS` | unset | The old key, only while [changing keys](../admin/fields.md#changing-the-key) |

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

Each version is numbered by its date, such as `v2026.12.24`. A pre-release adds
`-rc` and a number, such as `v2026.12.24-rc10`. The image has these tags:

| Tag | What you get |
| --- | --- |
| `latest` | The newest full release. Pre-releases never change it |
| `prerelease` | The newest pre-release |
| A version, such as `v2026.12.24-rc10` | That version, and nothing newer |

The running
release shows at the bottom of the navigation, and in the answer at `/health`
for people signed in.

The date doesn't say how much changed, so read the changelog before you
upgrade. To upgrade only when you choose, put a
version in the compose file instead of `latest`:

```yaml
    image: clutchlabsapp/mission-flow:v2026.12.24-rc10
```

Then read what changed in the
[changelog](https://github.com/clutchlabsapp/mission-flow/blob/main/CHANGELOG.md)
before changing the number.

**Upgrading from v2026.12.24-rc9 or earlier with more than one proxy in front?**
Set `TRUSTED_PROXY` to [how many](#putting-a-reverse-proxy-in-front) first.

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
as for a quick look with `docker compose run --rm mission-flow version`.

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
| `mission-flow` exits saying fields are encrypted | `ENCRYPTION_KEY` is missing, too short, or not the key they were encrypted with | Set the original key in `.env`. See [Encrypted fields](../admin/fields.md#the-key) |
| `mission-flow` exits as it starts and never turns healthy | Setting up the database failed | Run `docker compose logs mission-flow`. The error names the table or rule that failed |
| The log says the web app has no `index.html`, and only the API answers | An image from before 17 October 2026, run as a user other than its own | `docker compose pull`; newer images are readable by any user |
| Sign-in appears to succeed but the app returns to the login page | A `Secure` cookie over plain HTTP | Unset `SESSION_COOKIE_SECURE` and let the app decide, or serve the app over HTTPS, [on its own](#turning-on-https-without-a-proxy) or through a [reverse proxy](#putting-a-reverse-proxy-in-front) |
| `mission-flow` exits with "Cannot use port 443" or "Cannot use port 80" | `HTTPS_DOMAIN` is set, and the app isn't allowed to open that port or something else has it | Stop the other program, or unset `HTTPS_DOMAIN` and use a [reverse proxy](#putting-a-reverse-proxy-in-front) |
| `502` or `504` from your reverse proxy | The app isn't up, or the proxy can't reach it | Run `docker compose ps`. A proxy on the same machine uses `127.0.0.1:8080`; one in Docker needs to share a network with `mission-flow` |
| File uploads fail through the proxy, but work at `localhost:8080` | The proxy limits request size (nginx allows 1 MB by default) | Allow 1 MB more than your [largest file](../admin/overview.md#files), such as `client_max_body_size 11m;` for 10 MB |
| Port already allocated | Something else uses 8080 | Change `HTTP_PORT` in `.env` |
| The first build takes a long time | npm and Go are downloading dependencies | This happens once. Later builds reuse the cached dependencies |

---

Back to [Installation](README.md)
