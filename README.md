<picture>
  <source media="(prefers-color-scheme: dark)" srcset="logo-dark.svg">
  <img src="logo.svg" alt="MissionFlow logo" width="96">
</picture>

# MissionFlow

Keep track of the people, groups, and money your organization works with. MissionFlow is a free, open-source CRM (customer relationship management system) for nonprofits, foundations, and social enterprises.

Your admin adds objects, fields, relationships, and validation rules from the browser. The next page load uses them, with no programmer, no restart, and no deploy.

## What it's built with

- **Server:** Go, one program for Windows, Linux, and Mac, with the web app built in
- **Web:** Vue 3, Vite, TypeScript, and Bootstrap 5.3, built and then served by the API itself
- **Storage:** SQLite by default, or Postgres, chosen by `DATABASE_URL`. System tables hold users and settings, and one `records` table holds every CRM record as JSON

## Running it

With Docker. The image is on Docker Hub, so this needs no copy of the repository:

```bash
mkdir mission-flow && cd mission-flow
curl -o docker-compose.yml https://raw.githubusercontent.com/clutchlabsapp/mission-flow/main/docs/docker-compose.example.yml
docker compose up -d
```

This installs `latest`. Until the first full release, that's 0.8.0, an older
build for Intel and AMD computers only. For the newest version, or on a
Raspberry Pi or a Mac with an M-series chip, change `:latest` to `:prerelease`
in `docker-compose.yml` before the last command.

On its first start the app sets up its own database in `./data`: tables, the
starter schema, and the admin user. Later starts only apply new database changes (migrations).
Other jobs are one-off commands, such as
`docker compose run --rm mission-flow seed`. See
[Running in containers](docs/install/containers.md). This repository's own
`docker-compose.yml` is for building the image.

Then open <http://localhost:8080> on that machine. For HTTPS, the app can get
its own certificate; see
[Turning on HTTPS without a proxy](docs/install/containers.md#turning-on-https-without-a-proxy).
Or use a reverse proxy such as Caddy, nginx or Traefik in front of the app; see
[Putting a reverse proxy in front](docs/install/containers.md#putting-a-reverse-proxy-in-front).

For one office on one computer, install [the desktop app](docs/install/desktop.md)
instead: it opens in its own window and backs itself up.

Or run it from the code, which needs [Go, Node.js, and
Make](docs/install/prerequisites.md):

```bash
(cd web && npm ci)  # the web app's packages, once
make serve-all  # build the web app and serve everything on :8080
```

The first start creates `server/mission-flow.sqlite` with the tables, the
starter schema, and an admin, `admin@missionflow.local`. Its password is made
up and shown once in the server's log. Sign in at <http://localhost:8080> and
change it. To choose the email and password yourself, set `ADMIN_EMAIL` and
`ADMIN_PASSWORD` before that first start.

SQLite is the default and needs nothing installed. For Postgres, see
[Choosing a database](docs/install/configuration.md#choosing-a-database).

While working on the web app, run `make server` and `make web` instead, so Vite
reloads the page on :5173 as you edit.

One server answers both the browser and the API. The app itself decides which
addresses are the API, which are files, and which go to the web app, so nothing
in front of it has to be told. A reverse proxy's whole setup is a hostname and
the app's address.

## What's installed by default

8 objects, meant to be extended rather than replaced:

| Object | What it holds |
| --- | --- |
| **Person** | An individual |
| **Group** | Families, households, companies, foundations, and agencies: anything people belong to |
| **Membership** | How a person is connected to a group: role, dates, and whether it's their main group |
| **Initiative** | An effort with a start and end that you credit results to: an appeal, event, drive, or grant cycle |
| **Participation** | A person's part in an initiative: invited, registered, attended, or declined |
| **Transaction** | Money in or out, moving from pledged through committed to received |
| **Interaction** | Something that already happened: a call, email, meeting, or note |
| **Task** | Something that still needs doing. The record owner is the person it's assigned to |

Membership and Participation connect two records. They exist because a role or
an attendance status is a fact about a *pair* of records, not about either one.
They're hidden from the nav bar, and people reach them through related lists.

## What comes with it

**For the people you serve:** forms anyone can fill in with no account, such as
volunteer sign-ups, event registrations, and applications. A form can sit on
its own page or on another website, such as your own or a partner's. It can
take a payment, such as for a ticket, through PayPal or Square. Each person who fills one in can get a confirmation email. There are no newsletters
or bulk email.

**For staff:** lists with search, sort, and pages; record pages with related
lists; create and edit forms laid out by your admin; saved views with filters,
filter logic, Summarize by, totals, and CSV export; date filters that count
from today, such as "in the next 60 days", so a view keeps up by itself;
dashboards; and emails written from a record, each saved as an Interaction so
the next person sees what was said. Each person sets their own name, pronouns,
and how to say their name on **My account**, and can turn on two-step sign-in
with an authenticator app.

**For admins:** an object manager for creating objects, fields, and validation
rules. There are 18 field types, including lookups, picklists, formulas and roll-ups,
and any text field can be encrypted in the database. Also a page layout
builder; profiles with permissions for each object, each field, and each
record's owner, and the choice to require two-step sign-in for a profile;
user management; and a permanent audit log of schema changes, permission
changes, sign-ins, and CSV exports. Administrators are the people on the
built-in Admin profile, which requires two-step sign-in once the server has
an `ENCRYPTION_KEY`. Admin permission types share parts of Setup, such as
Forms, with someone who isn't an administrator. The app comes in English,
Spanish, French and Chinese, and an admin can add other left-to-right
languages. The last three were translated by machine.

**For integrations:** a change feed that every save adds to, read by cursor, so
an automation platform watches MissionFlow with one connection instead of a
webhook for each automation. You issue API tokens in Setup. Plugins can add
web addresses of their own for other systems to call.

## Words we keep for one thing

**Group** means the record type above. The one other use is **user group**, a
set of users that access rules share records with, and we say "user group" in
full wherever it could be mistaken for the record type. Users who share the
same access share a **profile**, and the view setting that gathers rows under
headings is **Summarize by**, never "Group by".

## Documentation

| Guide | For |
| --- | --- |
| [Installation](docs/install/README.md) | Setting up a server |
| [User guide](docs/guide/README.md) | Day-to-day work: people, money, activity, reports |
| [Administrator guide](docs/admin/README.md) | Objects, fields, validation rules, layouts, permissions, history |
| [Integrations](docs/integrations/README.md) | The event feed, API tokens, connecting Windmill, n8n or Power Automate |
| [Architecture](docs/development/architecture.md) | How the metadata engine works inside |
| [Reading the code](docs/development/reading-the-code.md) | A map of the code for developers |
| [Why MissionFlow is built this way](docs/development/history.md) | The main design choices and the reasons for them |

Start at the [documentation index](docs/README.md).

## How it works

Objects, layouts, views, and permissions are rows in the database, not code.
Saving a field in Setup updates one JSON document and the next request sees
it, with no migration, no restart, and no deploy. See
[Architecture](docs/development/architecture.md).

## Watching for changes

Every save adds an entry to the end of an event log, in the same database step
as the record itself. Integrations read it with a cursor:

```bash
curl -H "Authorization: Bearer mf_..." \
  "http://localhost:8080/api/events?after=0&object=Transaction"
```

Store the `cursor` that comes back, and pass it as `after` next time. Windmill,
n8n, Power Automate, and a cron script all read it the same way, and adding an
automation on their side needs no setup here. See
[The event feed](docs/integrations/events.md).

MissionFlow also keeps record changes forever as
[field history](docs/admin/field-history.md), and administrative actions in an
[audit log](docs/admin/audit-log.md). Those are separate from the feed on
purpose, because the feed deletes old events and they don't.

## Tests

```bash
cd server && go test ./...
```

That runs on SQLite. Set `TEST_DATABASE_URL` to a Postgres database to run
the same tests there too.

## License

MissionFlow is free software under the **GNU Affero General Public License,
version 3** (AGPL). See [LICENSE](LICENSE).

Copyright © 2026 Clutch Labs.

In practice, for the people this is built for:

- **Use it for anything, including commercially.** Run it for your
  organization, deploy it for a client, charge for your time. Nothing here
  restricts that.
- **Change it however you like.** Fork it, rip parts out, build something else
  on top.
- **If you share it, share the source.** For the AGPL, that includes *running a
  changed version as a service*. Anyone using your hosted copy is entitled to
  its source. This is what sets the AGPL apart from the plain GPL (General
  Public License), and it's why we chose it. A CRM is software people host, and
  this stops someone from hosting a changed copy and keeping their changes
  closed.

If the AGPL doesn't suit your situation, ask. Other arrangements are possible.

**MissionFlow** is the name of this project. The license covers the code, not
the name. Forks are welcome and should carry a name of their own.
