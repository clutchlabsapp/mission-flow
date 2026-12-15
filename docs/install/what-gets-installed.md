[Documentation](../README.md) › [Installation](README.md)

# What gets installed

The pieces that end up running, and the tables behind them.

| Piece | Where | Notes |
| --- | --- | --- |
| SQLite (default) or Postgres 16 | SQLite: `server/mission-flow.sqlite`, or the `data` folder beside the compose file in containers. Postgres: localhost:5433, volume `pgdata` | Chosen by `DATABASE_URL` |
| App | localhost:8080 | One Go binary, serving the API and the built web app |
| Caddy | localhost:80 and :443 | Containers only; terminates TLS and forwards to the app |

While working on the front end the Vite dev server runs on localhost:5173
instead, proxying `/api` to port 8080 — see the [Quickstart](quickstart.md).

Twenty-eight tables get created, and adding fields and objects later never adds more.

| Table | Holds |
| --- | --- |
| `users`, `user_sessions`, `profiles` | Accounts, sign-ins, permission sets |
| `api_tokens` | Bearer credentials for [integrations](../integrations/api-tokens.md) |
| `object_definitions`, `page_layouts` | The metadata that defines every object and screen |
| `views`, `dashboards` | Saved [views](../admin/views.md) and the dashboards drawn from them |
| `forms`, `form_entries` | [Forms](../admin/forms.md) anyone can fill in, and the entries they collect |
| `pages` | [Home pages](../admin/home-pages.md) and [sidebars](../admin/sidebars.md); each profile points at its own |
| `settings` | App-wide settings by name: the branding (name and palettes), the logo, and one value sealed with `ENCRYPTION_KEY` so startup can tell the right key from a wrong one — see [Encrypted fields](../admin/fields.md#encrypted-fields) |
| `help_pages` | The in-app [help pages](../admin/help-pages.md) |
| `email_accounts`, `email_messages` | [Email](../admin/email.md) sending accounts, and the outbox and send log |
| `plugins`, `plugin_state`, `plugin_logs` | Installed [plugins](../admin/plugins.md) and their code, the data they keep, and their logs |
| `records` | Every CRM record of every object, as JSON |
| `record_counters` | Per-object record counts, kept current rather than counted on demand |
| `record_comments`, `comment_mentions` | [Comments](../guide/activity.md#comment-on-a-record) on records, and the records each one mentions |
| `files`, `file_links` | Uploaded [files](../guide/files.md) and help pictures, and where each is used: on which record, or under which picture name |
| `events` | The [change feed](../integrations/events.md) integrations poll — pruned on a retention window |
| `field_history` | Permanent [record change history](../admin/field-history.md) |
| `audit_log` | Permanent [administrative and security events](../admin/audit-log.md) |
| `schema_migrations` | Bookkeeping for the migration runner |

On Postgres a search index is added per object; on SQLite there is one FTS5
table for search. Neither is something you manage by hand.

`events` is the only table that is ever pruned. The two history tables are kept
for ever, which is why they are separate from it.

---

Next: [Configuration](configuration.md)
