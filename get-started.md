---
layout: page
title: Get started
permalink: /get-started/
description: Run MissionFlow as a desktop app on one computer, or on a server with Docker.
---

There are two ways to run MissionFlow:

- **The desktop app**, for one office on one computer. It installs like any other program and opens in its own window. Nobody can reach it from another computer, so it's the simplest way to start.
- **A server**, for several computers, or for people outside your office filling in forms. You run it with Docker.

Both have the same objects, views, dashboards, languages, and email. Most plugins work on both. Ones that need other services to reach them work only on a server.

**MissionFlow is in prerelease.** This site describes the newest prerelease. The steps below say where to get it.

## The desktop app

It runs on Windows 10 and 11, and on Macs with macOS 13 Ventura or later. The [desktop app guide](/docs/install/desktop.html) has everything on this page in full, plus moving to a new computer and restoring a backup.

The desktop app differs from a server in a few ways:

- Only people signed in on that computer can use it. Each person who uses the computer can have their own account.
- Forms work only for people signed in there. Public form links, forms on other websites, and taking payments from the public need a server.
- Plugins that need webhooks (calls from other services), or that let people sign in with another service, can't be installed, because other services can't reach your computer. The app says **Not supported on desktop** on those. See [Plugins on the desktop app](/docs/admin/plugins.html#plugins-on-the-desktop-app).
- Scheduled jobs, such as sending email, run only while the app is open.
- It makes its own encryption key at the first start, and keeps it in a hidden file in your home folder.
- It backs itself up every day, to a folder you choose, and keeps the newest 30 copies.
- It checks for new versions once a day, and an admin can update it from **Setup › This computer**.

### Install it

Download the installer for your computer from the newest release on the [releases page](https://github.com/clutchlabsapp/mission-flow/releases), under **Assets**. The Windows installer isn't signed by Microsoft yet, so Windows warns you the first time. The Mac app is signed and checked by Apple.

**Windows:**

1. Open `MissionFlow-<version>-windows-x64-setup.exe`.
2. Windows shows **Windows protected your PC**. Click **More info**, then **Run anyway**.
3. Click through the installer. It installs for you only, so it doesn't ask for an administrator's password.

**Mac:**

1. Open `MissionFlow-<version>-mac.dmg` and drag **MissionFlow** onto **Applications**.
2. Open MissionFlow from Applications. The first time, the Mac asks if you're sure, because it came from the internet. Click **Open**.

### The first start

The first time it opens, MissionFlow makes the encryption key and the database, then asks you to make your account. You're the administrator.

It then asks you to save a copy of the key and choose where backups go. Do both straight away. Backups don't contain the key, and without the key a backup's encrypted values can't be read. A USB drive, or a OneDrive, Dropbox, or iCloud Drive folder, keeps the backups safe if the computer fails.

Two-step sign-in starts off in the desktop app. You can [require it for a profile](/docs/admin/users-and-profiles.html#require-two-step-sign-in) in **Setup › Profiles**.

If you forget your password, see [If you forget your password](/docs/install/desktop.html#if-you-forget-your-password). You can reset it by email if you've set up an email account, or with a small command that comes with the app.

## A server, with Docker

On a server, MissionFlow is one program that runs in Docker. Docker downloads the program and starts it for you, so you don't need a copy of the source code.

### What you need

- A computer or server running Windows, Mac, or Linux, with [Docker](https://docs.docker.com/get-docker/) installed. To check, run `docker compose version`. It should print a version number.
- To put it on the internet: a domain name, such as `crm.example.org`, that points at the server, and a web server such as Caddy or nginx to handle HTTPS. You don't need either to try it on your own computer.

### Start it

1. Make an empty folder and download the setup file into it:

   ```bash
   mkdir mission-flow && cd mission-flow
   curl -o docker-compose.yml https://raw.githubusercontent.com/clutchlabsapp/mission-flow/main/docs/docker-compose.example.yml
   ```

   This file installs `latest`, an older build than this site describes. It's for Intel and AMD computers only. For the prerelease, which also runs on a Raspberry Pi or a Mac with an M-series chip, open `docker-compose.yml` and change `clutchlabsapp/mission-flow:latest` to `clutchlabsapp/mission-flow:prerelease`.

2. Make an encryption key. MissionFlow uses it for two-step sign-in and for any fields you choose to encrypt:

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

   On its first start, MissionFlow creates its database in a `data` folder next to `docker-compose.yml`. It adds the starter objects (Person, Group, Transaction, and the rest) and the administrator.

5. Check that it's running:

   ```bash
   docker compose ps
   ```

   `mission-flow` should show `running` and `(healthy)`. If not, `docker compose logs mission-flow` says why.

6. On the same machine, open <http://localhost:8080> and sign in. Administrators must use [two-step sign-in](/docs/guide/getting-started.html#two-step-sign-in), so the app sets it up the first time you sign in. You need an authenticator app on your phone, such as Google Authenticator, Microsoft Authenticator, 1Password, or Authy.

### Let people reset their own passwords

Connect an [email account](/docs/admin/email.html) in **Setup › Email**. **Forgot your password?** on the sign-in page then emails people a code. Until you do, the page tells them to ask an administrator. If no administrator can sign in, [set a new password from the command line](/docs/admin/users-and-profiles.html#forgotten-passwords).

### Put it on the internet

MissionFlow answers only on port 8080 of its own machine, over plain HTTP. To reach it from other computers over HTTPS, put a web server such as Caddy, nginx, or Traefik in front of it, on the same machine. That web server holds the HTTPS certificate and passes each request on to MissionFlow.

With Caddy, which gets and renews a certificate from Let's Encrypt by itself, this is the whole setup:

```
crm.example.org {
  encode zstd gzip
  reverse_proxy 127.0.0.1:8080
}
```

For nginx and Traefik, see [Putting a reverse proxy in front](/docs/install/containers.html#putting-a-reverse-proxy-in-front).

Before real people use it, go through [Going to production](/docs/install/production.html). It's a short list, and it covers passwords, HTTPS, backups, and encryption keys.

### Back it up

Everything MissionFlow stores is in the `data` folder: the database and every uploaded file. Copy it while the app is stopped:

```bash
docker compose stop mission-flow
cp -a data data-backup-$(date +%F)
docker compose start mission-flow
```

The encryption key isn't in the `data` folder, so a copy of the folder doesn't include it. Keep your copy of the key somewhere else.

### Use Postgres instead

MissionFlow uses SQLite unless you tell it otherwise. SQLite keeps everything in one file and needs nothing else installed. If you'd rather use Postgres, see [Running on Postgres](/docs/install/containers.html#running-on-postgres).

## Next

- [User guide](/docs/guide/): adding people, recording gifts, and finding things again.
- [Administrator guide](/docs/admin/): objects, fields, page layouts, and who can see what.
- [Running in containers](/docs/install/containers.html): everything in this page, in full.
- [Quickstart](/docs/install/quickstart.html): build MissionFlow from its source code, to work on it.
- [Contributing](https://github.com/clutchlabsapp/mission-flow/blob/main/CONTRIBUTING.md): send us a fix, a translation, or a better explanation.
- [Support details](/docs/admin/support-details.html): what to copy into your message when you ask for help.
