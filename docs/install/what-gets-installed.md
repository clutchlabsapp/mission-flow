[Documentation](../README.md) › [Installation](README.md)

# What gets installed

The pieces that end up running, and the tables behind them.

| Piece | Where | Notes |
| --- | --- | --- |
| Postgres 16 | localhost:5433, Docker volume `pgdata` | user/password/database are all `missionflow` |
| API | localhost:8080 | Swift + Vapor |
| Web app | localhost:5173 | Vite dev server, proxies `/api` to port 8080 |

Eight tables get created. Six hold system data (`users`, `user_sessions`,
`profiles`, `object_definitions`, `page_layouts`, `reports`), one — `records` —
holds every CRM record of every object as JSONB, and `_fluent_migrations` is
bookkeeping for the migration runner. Adding fields and objects later never
adds tables.

---

Next: [Configuration](configuration.md)
