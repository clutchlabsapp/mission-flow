[Documentation](../README.md) › [Installation](README.md)

# What gets installed

The pieces that end up running, and the tables behind them.

| Piece | Where | Notes |
| --- | --- | --- |
| Postgres 16 | localhost:5433, Docker volume `pgdata` | user/password/database are all `missionflow` |
| API | localhost:8080 | Swift + Vapor |
| Web app | localhost:5173 | Vite dev server, proxies `/api` to port 8080 |

Twelve tables get created, and adding fields and objects later never adds more.

| Table | Holds |
| --- | --- |
| `users`, `user_sessions`, `profiles` | Accounts, sign-ins, permission sets |
| `api_tokens` | Bearer credentials for [integrations](../integrations/api-tokens.md) |
| `object_definitions`, `page_layouts`, `reports` | The metadata that defines every object, screen and report |
| `records` | Every CRM record of every object, as JSONB |
| `events` | The [change feed](../integrations/events.md) integrations poll — pruned on a retention window |
| `field_history` | Permanent [record change history](../admin/field-history.md) |
| `audit_log` | Permanent [administrative and security events](../admin/audit-log.md) |
| `_fluent_migrations` | Bookkeeping for the migration runner |

`events` is the only one that is ever pruned. The two history tables are kept
for ever, which is why they are separate from it.

---

Next: [Configuration](configuration.md)
