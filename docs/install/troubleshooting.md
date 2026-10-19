[Documentation](../README.md) › [Installation](README.md)

# Troubleshooting

Failures people actually hit, and what fixes each one.

| Symptom | Cause | Fix |
| --- | --- | --- |
| `failed to connect to the docker API` | Docker isn't running | Start Docker Desktop, or use your own Postgres |
| `connection refused` on migrate | Postgres not up yet | Wait a few seconds after `make db`, then retry |
| `relation "object_definitions" does not exist` | Seeded before migrating | Run `make migrate`, then `make seed` |
| `address already in use` on port 5433 | Another Postgres or a leftover container (Postgres only) | `docker rm -f mission-flow-db`, or stop whatever holds 5433 |
| `address already in use` on port 8080 | Another server is running | Stop it, or use `--port` |
| Sign-in page loads but login fails with a network error | API isn't running | Check `curl http://localhost:8080/health` in another terminal |
| Login says "Invalid email or password" after seeding | Different `ADMIN_EMAIL`/`ADMIN_PASSWORD` were exported when you seeded | Re-run seed with explicit `--email` and `--password` |
| `Password must be at least 10 characters` | Seed or user creation with a short password | Use a longer one |
| First build seems frozen | It's cloning and compiling Vapor | Give it fifteen minutes; watch for `Compiling` lines |
| Everything is empty after a restart | You dropped the Docker volume or deleted the SQLite file | Nothing to run: the server sets up an empty database — tables, starter schema, administrator — when it starts |
| Server stops with "These fields are encrypted" | Encrypted fields exist and `ENCRYPTION_KEY` is not set | Set it to the key they were encrypted with — see [Encrypted fields](../admin/fields.md#the-key) |
| Server stops with "ENCRYPTION_KEY is not the key…" | A different key from the one the fields were encrypted with | Set the original key; to change keys, follow [Changing the key](../admin/fields.md#changing-the-key) |
| Server stops with "ENCRYPTION_KEY is … characters; it must be at least 32" | The key is too short | Make one with `swift run App generate-key` (in `server/`) |

### Starting over

To wipe everything and rebuild from scratch:

```bash
docker rm -f mission-flow-db && docker volume rm mission-flow-pgdata   # if you use Postgres
rm -f server/mission-flow.sqlite*   # the default SQLite database
make server                         # sets the empty database up as it starts
```

---

Back to [Installation](README.md)
