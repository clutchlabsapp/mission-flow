---
layout: page
title: Get started
permalink: /get-started/
description: Run Mission Flow on your own computer or server with Docker.
---

Mission Flow is one program that you run on your own computer or server. The quickest way to run it is with Docker, which downloads the program and starts it for you. You don't need a copy of the source code.

## What you need

- A computer or server running Windows, Mac, or Linux, with [Docker](https://docs.docker.com/get-docker/) installed. To check, run `docker compose version`. It should print a version number.
- To put it on the internet: a domain name, such as `crm.example.org`, that points at the server. You don't need one to try it on your own computer.

## Start it

1. Make an empty folder and download the setup file into it:

   ```bash
   mkdir mission-flow && cd mission-flow
   curl -o docker-compose.yml https://raw.githubusercontent.com/clutchlabsapp/mission-flow/main/docs/docker-compose.example.yml
   ```

2. Make an encryption key. Mission Flow uses it for two-step sign-in and for any fields you choose to encrypt:

   ```bash
   docker compose run --rm mission-flow generate-key
   ```

   The key is the last line it prints. Keep a copy somewhere off the server, such as a password manager. Without it, a backup's encrypted values can't be read.

3. Make a file called `.env` in the same folder. Put in the key, and the first administrator's email and password:

   ```bash
   ENCRYPTION_KEY=the-key-from-step-2
   ADMIN_EMAIL=you@example.org
   ADMIN_PASSWORD=a-long-passphrase
   ```

   If you leave out the email and password, the administrator is `admin@missionflow.local`, and the password is printed once in the log. Run `docker compose logs mission-flow` to see it.

4. Start it:

   ```bash
   docker compose up -d
   ```

   On its first start, Mission Flow creates its database in a `data` folder next to `docker-compose.yml`. It adds the starter objects (Person, Group, Transaction, and the rest) and the administrator.

5. Check that it's running:

   ```bash
   docker compose ps
   ```

   `mission-flow` and `caddy` should both show `running`, and `mission-flow` should show `(healthy)`. If not, `docker compose logs mission-flow` says why.

6. Open <http://localhost> and sign in. Administrators must use [two-step sign-in](/docs/guide/getting-started.html#two-step-sign-in), so the app sets it up the first time you sign in. You need an authenticator app on your phone, such as Google Authenticator, Microsoft Authenticator, 1Password, or Authy.

## Put it on the internet

Add your domain name to `.env`:

```bash
DOMAIN=crm.example.org
```

Then run `docker compose up -d` again. Caddy, the web server that comes with Mission Flow, gets an HTTPS certificate from Let's Encrypt and renews it before it runs out. Ports 80 and 443 must be open to the internet so Let's Encrypt can check the domain.

Before real people use it, go through [Going to production](/docs/install/production.html). It's a short list, and it covers passwords, HTTPS, backups, and encryption keys.

## Back it up

Everything Mission Flow stores is in the `data` folder: the database and every uploaded file. Copy it while the app is stopped:

```bash
docker compose stop mission-flow
cp -a data data-backup-$(date +%F)
docker compose start mission-flow
```

The encryption key isn't in the `data` folder, so a copy of the folder doesn't include it. Keep your copy of the key somewhere else.

## Use Postgres instead

Mission Flow uses SQLite unless you tell it otherwise. SQLite keeps everything in one file and needs nothing else installed. If you'd rather use Postgres, see [Running on Postgres](/docs/install/containers.html#running-on-postgres).

## Next

- [User guide](/docs/guide/): adding people, recording gifts, and finding things again.
- [Administrator guide](/docs/admin/): objects, fields, page layouts, and who can see what.
- [Running in containers](/docs/install/containers.html): everything in this page, in full.
- [Quickstart](/docs/install/quickstart.html): build Mission Flow from its source code, to work on it.
