[Documentation](../README.md) › [Installation](README.md)

# Troubleshooting

Failures people actually hit, and what fixes each one.

| Symptom | Cause | Fix |
| --- | --- | --- |
| `failed to connect to the docker API` | Docker isn't running | Start Docker Desktop, or use your own Postgres |
| `connection refused` on migrate | Database not up yet | `docker compose ps`, wait for `(healthy)`, retry |
| `relation "object_definitions" does not exist` | Seeded before migrating | Run `make migrate`, then `make seed` |
| `address already in use` on port 5433 | Another Postgres or a leftover container | `docker compose down`, or change the host port in `docker-compose.yml` |
| `address already in use` on port 8080 | Another server is running | Stop it, or use `--port` |
| Sign-in page loads but login fails with a network error | API isn't running | Check `curl http://localhost:8080/health` in another terminal |
| Login says "Invalid email or password" after seeding | Different `ADMIN_EMAIL`/`ADMIN_PASSWORD` were exported when you seeded | Re-run seed with explicit `--email` and `--password` |
| `Password must be at least 10 characters` | Seed or user creation with a short password | Use a longer one |
| First build seems frozen | It's cloning and compiling Vapor | Give it fifteen minutes; watch for `Compiling` lines |
| Everything is empty after a restart | You dropped the Docker volume | `make migrate && make seed` to rebuild the starter schema |

### Starting over

To wipe everything and rebuild from scratch:

```bash
docker compose down -v   # -v deletes the Postgres volume, if you use one
rm -f server/mission-flow.sqlite*   # the default SQLite database
make migrate && make seed
```

---

Back to [Installation](README.md)
