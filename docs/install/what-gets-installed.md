---
layout: "doc"
title: "What gets installed"
source: "docs/install/what-gets-installed.md"
---

[Documentation](../) › [Installation](./)

# What gets installed

The pieces that end up running, and the tables behind them.

| Piece | Where | Notes |
| --- | --- | --- |
| SQLite (default) or Postgres 18 | SQLite: `server/mission-flow.sqlite`, or the `data` folder beside the compose file in containers. Postgres: localhost:5433 with `make db` (volume `mission-flow-pgdata`), or the `pgdata` volume in containers | Chosen by `DATABASE_URL` |
| App | localhost:8080 | One Go program, serving the API and the built web app |
| Reverse proxy (yours) | :443 | Not included. Caddy, nginx or Traefik handles HTTPS and passes requests on to the app. See [Putting a reverse proxy in front](containers.html#putting-a-reverse-proxy-in-front) |

While you work on the web app, the Vite development server runs on
localhost:5173 instead, passing `/api` requests on to port 8080. See the
[Quickstart](quickstart.html).

MissionFlow creates 38 tables, and adding fields and objects later never adds
more.

| Table | Holds |
| --- | --- |
| `users`, `user_sessions`, `profiles` | Accounts, sign-ins, permission sets |
| `user_groups` | Groups of users, and of other groups |
| `user_sign_ins` | Which outside account, such as Google or Microsoft, each person [signs in with](../admin/plugins.html#signing-in-through-a-plugin) |
| `password_resets` | Requests to reset a forgotten password. The codes themselves are never stored, only a scrambled form (a hash) to check them against |
| `api_tokens` | Bearer credentials for [integrations](../integrations/api-tokens.html) |
| `object_definitions`, `page_layouts` | The metadata that defines every object and screen |
| `views`, `dashboards` | Saved [views](../admin/views.html) and the dashboards drawn from them |
| `forms`, `form_entries` | [Forms](../admin/forms.html) anyone can fill in, and the entries they collect |
| `pages` | [Home pages](../admin/home-pages.html) and [sidebars](../admin/sidebars.html). Each profile points at its own |
| `settings` | App-wide settings by name: the branding (name and colors), the logo, a PNG copy of an SVG logo for the browser tab, and one value encrypted with `ENCRYPTION_KEY` so startup can tell the right key from a wrong one. See [Encrypted fields](../admin/fields.html#encrypted-fields) |
| `help_pages` | The in-app [help pages](../admin/help-pages.html) |
| `email_accounts`, `email_addresses`, `email_messages` | [Email](../admin/email.html) sending accounts, the From addresses people pick, and the outbox and send log |
| `plugins`, `plugin_state`, `plugin_logs` | Installed [plugins](../admin/plugins.html) and their code, the data they keep, and their logs |
| `plugin_connections` | The accounts plugins connect to, such as your PayPal, with their keys encrypted |
| `plugin_actions` | Payments plugins have started, and how far each one got |
| `site_pages` | The [plugin pages](../admin/plugins.html#turning-on-a-plugins-pages) an administrator turned on, and the address each one is at |
| `webhook_calls` | Recent [webhook](../admin/plugins.html#receiving-webhooks) calls, so one sent twice runs once |
| `scheduled_jobs` | When each background job last ran and runs next, and any schedule you changed |
| `translations` | The words administrators write for each [language](../admin/languages.html) |
| `records` | Every CRM record of every object, as JSON |
| `record_counters` | Record counts for each object, kept current rather than counted when asked |
| `record_comments`, `comment_mentions` | [Comments](../guide/activity.html#comment-on-a-record) on records, and the records each one mentions |
| `files`, `file_links` | Uploaded [files](../guide/files.html) and help pictures, and where each is used: on which record, or under which picture name |
| `events` | The [change feed](../integrations/events.html) integrations check for changes. Old events are deleted after a set time |
| `field_history` | Permanent [record change history](../admin/field-history.html) |
| `audit_log` | Permanent [administrative and security events](../admin/audit-log.html) |
| `schema_migrations` | Bookkeeping for the migration runner |

On Postgres, MissionFlow adds a search index for each object. On SQLite there's
one full-text search (FTS5) table. You don't manage either by hand.

MissionFlow deletes old rows from `events`, and from tables that are only useful
for a while: expired sign-ins, finished password resets, old webhook calls, and
plugin logs. It keeps the two history tables forever, which is why they're
separate from `events`.

---

Next: [Configuration](configuration.html)
