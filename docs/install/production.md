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
5. **Back up the database — the `data` folder beside the compose file, or
   Postgres — and the `caddy_data` volume.** The first holds every
   object definition, layout, view and record; the second holds the
   certificates and the ACME account key.
6. **On Postgres, set a strong password** in `DATABASE_URL` and
   `POSTGRES_PASSWORD` rather than the `missionflow` default.
7. **If you will encrypt fields, set `ENCRYPTION_KEY` and keep a copy off the
   server.** A backup of the data is useless for encrypted fields without the
   key, and the key is not in the backup. See
   [Encrypted fields](../admin/fields.md#encrypted-fields).

The web app is served by the API process itself, so there is no second service
to deploy and nothing in front that has to know the application's routes. See
[Running in containers](containers.md).

---

Next: [Troubleshooting](troubleshooting.md)
