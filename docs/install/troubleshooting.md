---
layout: "doc"
title: "Troubleshooting"
source: "docs/install/troubleshooting.md"
---

[Documentation](../) › [Installation](./)

# Troubleshooting

Failures people actually hit, and what fixes each one.

| Symptom | Cause | Fix |
| --- | --- | --- |
| `failed to connect to the docker API` | Docker isn't running | Start Docker Desktop, or use your own Postgres |
| `connection refused` on migrate | Postgres not up yet | Wait a few seconds after `make db`, then try again |
| `relation "object_definitions" does not exist` | Seeded before migrating | Run `make migrate`, then `make seed` |
| `address already in use` on port 5433 | Another Postgres or a leftover container (Postgres only) | `docker rm -f mission-flow-db`, or stop whatever holds 5433 |
| `address already in use` on port 8080 | Another server is running | Stop it, or use `--port` |
| Sign-in page loads but login fails with a network error | API isn't running | Check `curl http://localhost:8080/health` in another terminal |
| Login says "Invalid email or password" after seeding | Different `ADMIN_EMAIL` or `ADMIN_PASSWORD` values were exported when you seeded | Run seed again with `--email` and `--password` |
| Password must be at least 10 characters | Seed or user creation with a short password | Use a longer one |
| Password must be 72 characters or fewer | A longer password than MissionFlow can store. Accented letters and emoji count as two or more | Use a shorter one |
| First build seems slow | Go is downloading modules | Give it a minute or two. Later builds take seconds |
| Everything is empty after a restart | You removed the Docker volume or deleted the SQLite file | Nothing to run. When the server starts, it sets up an empty database with tables, the starter schema, and an administrator |
| Server stops with "These fields are encrypted" | Encrypted fields exist and `ENCRYPTION_KEY` isn't set | Set it to the key they were encrypted with. See [Encrypted fields](../admin/fields.html#the-key) |
| Server stops with "ENCRYPTION_KEY is not the key…" | A different key from the one the fields were encrypted with | Set the original key. To change keys, follow [Changing the key](../admin/fields.html#changing-the-key) |
| `rekey` stops with "can't be read" | A stored value isn't what MissionFlow saved, such as one damaged on disk or edited by hand. Nothing was changed | Leave `ENCRYPTION_KEY_PREVIOUS` set, fix or restore the row the message names, then run `rekey` again |
| `go test` can't find `examples/plugins/events` or `mcp` | Those sample plugins are in their own repositories | Run `git submodule update --init` |
| Server stops with "ENCRYPTION_KEY is … characters; it must be at least 32" | The key is too short | Make one with `go run . generate-key` (in `server/`) |

### Starting over

To erase everything and start again from nothing:

```bash
docker rm -f mission-flow-db && docker volume rm mission-flow-pgdata   # if you use Postgres
rm -f server/mission-flow.sqlite*   # the default SQLite database
make server                         # sets the empty database up as it starts
```

---

Back to [Installation](./)
