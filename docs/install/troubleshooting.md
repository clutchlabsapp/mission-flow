[Documentation](../README.md) › [Installation](README.md)

# Troubleshooting

Failures people actually hit, and what fixes each one. If yours isn't here and
you ask someone for help, send them your
[support details](../admin/support-details.md).

| Symptom | Cause | Fix |
| --- | --- | --- |
| `failed to connect to the docker API` | Docker isn't running | Start Docker Desktop, or use your own Postgres |
| `connection refused` on migrate | Postgres not up yet | Wait a few seconds after `make db`, then try again |
| `relation "object_definitions" does not exist` | Seeded before migrating | Run `make migrate`, then `make seed` |
| `address already in use` on port 5433 | Another Postgres or a leftover container (Postgres only) | `docker rm -f mission-flow-db`, or stop whatever holds 5433 |
| `address already in use` on port 8080 | Another server is running | Stop it, or use `--port` |
| Sign-in page loads but login fails with a network error | API isn't running | Check `curl http://localhost:8080/health` in another terminal |
| Login says "Invalid email or password" after seeding | Different `ADMIN_EMAIL` or `ADMIN_PASSWORD` values were exported when you seeded | [Set a new password from the command line](#nobody-can-sign-in). Running seed again doesn't change an account that's already there |
| "Too many sign-in attempts" for people who typed nothing wrong, or everyone has the same address in the audit log | Visitors pass through more than one proxy, such as Cloudflare and then nginx, so they all seem to come from one | Set `TRUSTED_PROXY` to [how many proxies there are](containers.md#putting-a-reverse-proxy-in-front) |
| The browser says the page "redirected you too many times", or a form or webhook gets "Use HTTPS. This address doesn't accept plain HTTP." | Your proxy tells the app that visitors are on plain HTTP. Either they are, or another proxy in front handles HTTPS and yours doesn't pass that on | Use the `https://` address. If you already do, [correct `X-Forwarded-Proto`](containers.md#putting-a-reverse-proxy-in-front) |
| Password must be at least 10 characters | Seed or user creation with a short password | Use a longer one |
| Password must be 72 characters or fewer | A longer password than MissionFlow can store. Accented letters and emoji count as two or more | Use a shorter one |
| First build seems slow | Go is downloading modules | Give it a minute or two. Later builds take seconds |
| Everything is empty after a restart | You removed the Docker volume or deleted the SQLite file | Nothing to run. When the server starts, it sets up an empty database with tables, the starter schema, and an administrator |
| Server stops with "These fields are encrypted" | Encrypted fields exist and `ENCRYPTION_KEY` isn't set | Set it to the key they were encrypted with. See [Encrypted fields](../admin/fields.md#the-key) |
| Server stops with "ENCRYPTION_KEY is not the key…" | A different key from the one the fields were encrypted with | Set the original key. To change keys, follow [Changing the key](../admin/fields.md#changing-the-key) |
| `rekey` stops with "can't be read" | A stored value isn't what MissionFlow saved, such as one damaged on disk or edited by hand. Nothing was changed | Leave `ENCRYPTION_KEY_PREVIOUS` set, fix or restore the row the message names, then run `rekey` again |
| Server stops with "ENCRYPTION_KEY is … characters; it must be at least 32" | The key is too short | Make one with `go run . generate-key` (in `server/`) |

### Nobody can sign in

If someone forgot their password, first try **Forgot your password?** on the
sign-in page, or ask another administrator to set a new one. If neither works,
someone with access to the server can do it:

```bash
docker compose run --rm mission-flow reset-password --email someone@example.org
```

Without Docker, run `go run . reset-password --email someone@example.org` in
`server/`. On the desktop app, see
[If you forget your password](desktop.md#if-you-forget-your-password).

It makes a new password, shows it once, and signs them out everywhere. They
have 48 hours to sign in and change it on **My account**. Their two-step sign-in
stays on. If they've lost their phone too, run `reset-mfa` the same way.

### Starting over

To erase everything and start again from nothing:

```bash
docker rm -f mission-flow-db && docker volume rm mission-flow-pgdata   # if you use Postgres
rm -f server/mission-flow.sqlite*   # the default SQLite database
make server                         # sets the empty database up as it starts
```

---

Back to [Installation](README.md)
