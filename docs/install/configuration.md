[Documentation](../README.md) › [Installation](README.md)

# Configuration

Environment variables, ports, using your own database, and running the tests.

The server reads these environment variables. Copy `.env.example` if you want a
file to keep them in. Nothing loads it automatically, so export them in your
shell or set them wherever you start the server.

| Variable | Default | Meaning |
| --- | --- | --- |
| `DATABASE_URL` | `sqlite://mission-flow.sqlite` | Which database to use. See below |
| `PORT` | `8080` | The port the server listens on, and the one its health check tries |
| `HTTPS_DOMAIN` | unset | The domain people visit, such as `crm.example.org`. The server [gets its own HTTPS certificate](containers.md#turning-on-https-without-a-proxy) for it and listens on ports 443 and 80 instead of `PORT` |
| `CERTIFICATES_DIR` | `certificates` | The folder `HTTPS_DOMAIN` keeps its certificates and their private keys in. The container uses `/data/certificates` |
| `SESSION_TTL_DAYS` | `14` | How long a sign-in lasts before it expires |
| `ADMIN_EMAIL` | `admin@missionflow.local` | The first administrator: used when the server starts on an empty database, and by `seed` |
| `ADMIN_PASSWORD` | made up, shown once in the log | That administrator's password, used the same way. At least 10 characters. `changeme123` is never allowed |
| `TRUSTED_PROXY` | `false` | `true` when a [reverse proxy](containers.md#putting-a-reverse-proxy-in-front) sits in front, so the app believes the headers it sends about who is calling and whether they're on HTTPS. With more than one proxy, how many, such as `2`. The example compose file sets it to `true`. Ignored with `HTTPS_DOMAIN` |
| `SESSION_COOKIE_SECURE` | worked out | Whether browsers send the sign-in cookie over HTTPS only. The app decides from the proxy's headers, or, with no proxy, assumes HTTPS when it runs with `--env production`, as the container does. Set `true` or `false` only to override that |
| `EVENT_RETENTION_DAYS` | `7` | How long the [event feed](../integrations/events.md) keeps events before deleting them |
| `EVENT_LAG_SECONDS` | `5` | How long the feed holds back an event, so saves that finish out of order settle first. Must be longer than your slowest save. The server warns when a save takes longer |
| `ENCRYPTION_KEY` | unset | The key for [encrypted fields](../admin/fields.md#encrypted-fields), saved [email](../admin/email.md) passwords and sign-ins, and [two-step sign-in](../admin/users-and-profiles.md#require-two-step-sign-in), which can't be used without it. At least 32 characters. `go run . generate-key` (in `server/`) makes one |
| `ENCRYPTION_KEY_PREVIOUS` | unset | The old key, only while [changing keys](../admin/fields.md#changing-the-key) |
| `FORMS_NEED_SIGN_IN` | `false` | `true` makes every [form](../admin/forms.md) open only to signed-in people. The [desktop app](desktop.md) always sets it |
| `PLUGIN_CATALOG_URL` | MissionFlow's own list | Where the list under [Browse plugins](../admin/plugins.md#browsing-plugins) comes from. `off` turns it off |
| `WEB_ROOT` | unset | A folder of built web app files to serve instead of the ones built into the server. Unset, the server serves its own; with neither, it serves the API alone |

Command-line flags can also set the port, and the address the server listens
on. A flag wins over `PORT`:

```bash
cd server && go run . serve --hostname 0.0.0.0 --port 9000
```

With `HTTPS_DOMAIN`, pass `--hostname 0.0.0.0` too. Without it the server
answers only its own computer, so Let's Encrypt can't check the domain. On Linux
the server also needs permission to open ports below 1024. The container has both.

## Choosing a database

MissionFlow runs on **SQLite** (the default) or **Postgres**, and
`DATABASE_URL` alone decides which. We support both, and the same tests run
against both when a pull request is opened and when it's merged.

```bash
DATABASE_URL=sqlite://mission-flow.sqlite                     # the default: a file beside where the server starts
DATABASE_URL=sqlite:///var/lib/mission-flow/db.sqlite         # a file, absolute
DATABASE_URL=postgres://user:password@host:5432/missionflow   # Postgres
```

SQLite needs nothing installed: no server, no container, and no passwords. The
whole system is one file you can copy or back up with `cp`.

### Which to pick

| | Postgres | SQLite |
| --- | --- | --- |
| Setup | A server to run and back up | One file |
| Saves at the same time | Many at once | One at a time. Reading is never blocked |
| Filtering a multi-select field | Indexed | Reads every record of the object |
| Everything else | Indexed | Indexed |

For a single organization with a handful of staff editing records, SQLite is
enough, and much less to look after. Choose Postgres when several people save
records at once all day, when the data runs to hundreds of thousands of
records, or when your hosting already provides it.

**You can change your mind**, but not in place. There's no built-in way to move
data between the two, so switching means exporting and importing again.

### Using your own Postgres

Create the database and role, then point `DATABASE_URL` at it:

```bash
createdb missionflow
psql missionflow -c "CREATE USER missionflow WITH PASSWORD 'missionflow';"
psql missionflow -c "GRANT ALL ON SCHEMA public TO missionflow;"
export DATABASE_URL=postgres://missionflow:missionflow@localhost:5432/missionflow
make migrate && make seed
```

You need Postgres 16 or later, because the `records` table uses JSONB path
operators and a GIN index.

## Rebuilding indexes

```bash
cd server && go run . reindex
```

Creates any field index a saved object expects, removes ones it no longer
needs, and rebuilds the search index. You don't normally need it, because
saving an object does this. It's useful after restoring a database, or if an
index build was interrupted. It only touches what differs.

## Running the tests

```bash
cd server && go test ./...
```

The tests cover the formula language, the checks on schema changes, and how
records, queries, formulas, and indexes behave against a real database.

The SQLite tests always run, because SQLite needs nothing installed. To run the
same tests against Postgres as well, point `TEST_DATABASE_URL` at a database
where they may create and drop tables:

```bash
cd server && TEST_DATABASE_URL=postgres://missionflow:missionflow@localhost:5433/missionflow_test go test ./...
```

Every database test runs once for each database available, so a change that
works on one and breaks the other fails the build.

The web app has its own copy of the formula language, so forms can show a
formula's answer before saving. `cd web && npm test` runs it against the same
cases as the server (`server/internal/formula/testdata/cases.json`), so the two
can't drift apart. `make test` runs both sets of tests.

---

Next: [Going to production](production.md)
