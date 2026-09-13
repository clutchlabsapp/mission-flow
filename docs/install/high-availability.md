[Documentation](../README.md) › [Installation](README.md)

# Running more than one server

The compose file runs a single `app` container. That is the right default — it
is simple, and it is enough for most installations. This page is for when it
isn't: when a restart must not be an outage, or when one process can no longer
keep up.

## Why more than one is possible at all

Adding servers only works if a request can be answered by any of them. That
means nothing important may live in one process's memory, and here nothing
does:

| | Where it lives instead |
| --- | --- |
| Sign-ins | Rows in `user_sessions`. The cookie is an opaque token; any server can look it up. |
| Objects, fields, layouts, views | Read from the database per request. There is no in-process metadata cache to go stale. |
| Record numbers | `UPDATE record_counters SET issued = issued + 1 … RETURNING` — one statement, so two servers cannot issue the same number. |
| Migrations | Never run on boot. `migrate` is its own one-shot service. Ten servers starting at once run no migrations between them. |

The practical consequence is that **you do not need sticky sessions.** A user
can land on a different server on every request and never notice.

The one thing that genuinely has to be shared is the clock, because the
[event feed](../integrations/events.md) withholds an event until it is a few
seconds old and that only means something if the timestamp written and the
cutoff read agree. Machine clocks drift, so neither side uses one: both ask the
database for the time. Nothing for you to configure — it is worth knowing only
because it is the reason the feed stays correct when you add servers.

## Running replicas

Two changes. First, ask for more copies of the app:

```yaml
services:
  app:
    deploy:
      replicas: 3
```

`app` publishes no port of its own, which is what makes this work — several
containers cannot share a host port, and nothing outside the compose network
needs to reach them directly.

Second, tell Caddy to spread requests across them. Compose's internal DNS
resolves `app` to every replica's address, but Caddy looks the name up once at
startup and would stay pinned to whichever replica answered. Asking it to
re-resolve is what picks up replicas that restart or scale:

```
{$DOMAIN} {
	encode zstd gzip

	reverse_proxy {
		dynamic a {
			name app
			port 8080
			refresh 10s
		}
		lb_policy least_conn
	}
}
```

Caddy retries another replica when one refuses a connection, so a container
going down is a moment of slower requests rather than errors.

## The database is the part that isn't redundant

Three app containers in front of one Postgres container is not high
availability — it is a faster single point of failure. The app is the easy half;
the database is the half that needs real thought.

The straightforward answer is to not run it yourself. Drop the `db` service and
point `DATABASE_URL` at a managed Postgres that fails over on its own — every
cloud provider sells one, and the app needs no change, because a failover just
looks like a connection dropping and being reopened.

If it has to stay in-house, a primary with a synchronous standby and an
automatic failover controller (Patroni is the usual one) gives the same
property, and is a real system to operate rather than a compose stanza. Either
way the requirement is a **single endpoint that survives the primary being
replaced**, because `DATABASE_URL` is one address.

Mission Flow sends every query to that one endpoint. Read replicas are not
usable as read replicas here: the app does not separate reads from writes, and
a replica is seconds behind, which is exactly long enough to save a record and
then not find it.

## Connections

Each app process opens its own pool, and the default is one connection per
CPU core. Three replicas on eight-core machines is roughly twenty-four
connections; Postgres allows a hundred by default, so ordinary replica counts
fit without tuning. Multiply it out before you scale much past that, and either
raise `max_connections` or put PgBouncer in front.

If you reach for PgBouncer, test it rather than assuming: the driver uses
prepared statements, which transaction-mode pooling has historically broken.
Session mode always works and pools less.

## Rolling deploys

Replacing replicas one at a time keeps the site up, but there is a gap worth
knowing about. The web app's file names contain a hash of their contents, so a
browser that loaded the page from an old replica asks for file names that a new
replica doesn't have, and gets a 404 until the page is reloaded. The window is
as long as the deploy.

There is no setting for this today. If it matters, deploy at a quiet hour, or
put a cache in front of Caddy that holds the previous build's assets for a few
minutes.

## What still happens on exactly one server

Old events are pruned on a schedule that every process runs. Rather than have
them all delete the same rows, each prune takes a Postgres advisory lock and
the ones that don't get it do nothing. It is transaction-scoped, so committing
releases it and the next prune is free to run. Nothing to configure, and it
behaves the same whether you run one server or ten.

---

Back to [Installation](README.md)
