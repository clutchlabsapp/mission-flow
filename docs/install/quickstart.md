---
layout: "doc"
title: "Quickstart"
source: "docs/install/quickstart.md"
---

[Documentation](../) › [Installation](./)

# Quickstart

6 steps from a clean checkout to a working system. Each one ends with a check.
If a check fails, stop there and see [Troubleshooting](troubleshooting.html).

## 1. Get the code

```bash
git clone https://github.com/clutchlabsapp/mission-flow.git
cd mission-flow
```

**Check:** `ls` shows `server/`, `web/`, `docs/`, and `Makefile`.

## 2. Pick a database

**SQLite, the default: nothing to do.** The database is one file,
`server/mission-flow.sqlite`, created by the next step.

**Postgres instead:** start it in Docker and point the server at it, in every
terminal you use below:

```bash
make db
export DATABASE_URL=postgres://missionflow:missionflow@localhost:5433/missionflow
```

That Postgres listens on **port 5433** so it can't clash with one you already
run on 5432. See [Choosing a database](configuration.html#choosing-a-database).

**Check:** for SQLite, nothing. For Postgres, `docker ps` lists
`mission-flow-db` as `Up`. Give it a few seconds to accept connections.

## 3. Create the tables

Steps 3 and 4 are what the server does by itself the first time it starts on an
empty database, so you can skip to step 5. Running them yourself shows each
part working, and step 4 lets you pick the administrator's credentials.

```bash
make migrate
```

The first run downloads the Go modules and compiles the server, which takes
under a minute. Later runs take seconds.

**Check:** the first line below appears (with `postgres` instead of `sqlite` on
Postgres), then one line for each migration, ending with the second:

```
level=INFO msg="database open" engine=sqlite
level=INFO msg=migrated migration=0031_pinned_sidebar
```

## 4. Load the starter schema

```bash
make seed
```

This creates the 9 starter objects (Person, Group, Membership, Relationship,
Initiative, Participation, Transaction, Interaction, and Task), their page layouts, 2
profiles (Standard User and Read Only), and 1 administrator.

**Check:** you see 12 `seeded ...` lines, with an `indexes synced` line before each object, ending with:

```
level=INFO msg="seeded administrator" email=admin@missionflow.local
level=WARN msg="ADMIN_PASSWORD was not set, so the administrator was given this password. It is shown only now, and works for 48 hours: sign in and change it" email=admin@missionflow.local password=...
```

Copy that password: it isn't shown again.

To choose your own email and password instead, run it with arguments. Do this
before anyone else can reach the server:

```bash
cd server && go run . seed --email you@example.org --password "a-long-passphrase"
```

Passwords must be 10 to 72 characters. `make seed` is safe to run again,
because it skips anything that already exists.

## 5. Start the API

```bash
make server
```

Leave it running and open a second terminal.

**Check:**

```bash
curl http://localhost:8080/health
```

Returns `{"status":"ok"}`.

## 6. Start the web app

Install the web app's packages once, then start it:

```bash
(cd web && npm ci)
make web
```

**Check:** open <http://localhost:5173>, sign in with the email and password
from step 4, and you land on a home page listing 6 objects: People, Groups,
Initiatives, Transactions, Interactions, and Tasks.

That's a working install. Read the [User guide](../guide/) next, or the
[Administrator guide](../admin/) if you're the one setting it up for
others.

## Steps 5 and 6 in one

The two servers above are the setup for working on the code. Vite (the web
app's development server) reloads the browser as you edit, and passes `/api`
requests on to the Go server behind it.

For anything other than work on the web app, one command does both, once
`npm ci` has installed the packages as in step 6:

```bash
make serve-all
```

That builds the web app and hands it to the API to serve, which is exactly
what the container does: one port, no proxy. Open <http://localhost:8080>. It's
the quicker way to try MissionFlow, and the true way to check something works
as it will in production. The cost is that changes to the web app need the
build run again, which is why `make web` exists.

![The MissionFlow sign-in page](../images/signin.png)

*Step 6: the sign-in page, served by the Vite dev server on port 5173.*

![The home page after signing in, listing People, Groups, Initiatives, Transactions, Interactions and Tasks](../images/home.png)

*A working install: 6 objects in the left nav, and Setup below them because you signed in as an administrator.*

---

Next: [What gets installed](what-gets-installed.html)
