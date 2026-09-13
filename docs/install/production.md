[Documentation](../README.md) › [Installation](README.md)

# Going to production

What to change before real users and real data arrive.

This is a development setup. For a real deployment:

1. **Change the admin password.** The seeded one is published in this file.
2. **Run with `--env production`.** Session cookies are only marked `Secure` in
   production, so without this they can travel over plain HTTP.
3. **Set `DOMAIN`** to the public hostname. The compose file runs Caddy in
   front, which obtains and renews a Let's Encrypt certificate on its own —
   there is no ACME client to install and no renewal to schedule. Ports 80 and
   443 have to be reachable for the challenge to succeed.
4. **Keep `TRUSTED_PROXY=true`**, the compose default. Caddy terminates TLS and
   forwards plain HTTP, so the app reads its `X-Forwarded-Proto` to know the
   browser is on HTTPS and mark the session cookie `Secure`. Trusting that
   header is only safe because Caddy sets it and nothing else can reach the
   app.
5. **Back up Postgres, and the `caddy_data` volume.** The first holds every
   object definition, layout, view and record; the second holds the
   certificates and the ACME account key.
6. **Set a strong `DATABASE_URL` password** rather than the `missionflow`
   default from the compose file.

The web app is served by the API process itself, so there is no second service
to deploy and nothing in front that has to know the application's routes. See
[Running in containers](containers.md).

One `app` container is enough for most installations. When it isn't — when a
restart must not be an outage — [Running more than one server](high-availability.md)
covers replicas and, more importantly, the database underneath them.

---

Next: [Troubleshooting](troubleshooting.md)
