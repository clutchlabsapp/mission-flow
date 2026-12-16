---
layout: "doc"
title: "Going to production"
source: "docs/install/production.md"
---

[Documentation](../) › [Installation](./)

# Going to production

What to change before real users and real data arrive.

The setup in the Quickstart is for working on the code. For a real
installation:

1. **Change the administrator's password.** Unless you set `ADMIN_PASSWORD`,
   the first password was printed in the server's log, so anyone who can read
   the log has it.
2. **Run with `--env production`.** Mission Flow only marks session cookies
   `Secure` in production, so without this they can travel over plain HTTP.
3. **Set `DOMAIN`** to the hostname people will use. The compose file runs
   Caddy in front, which gets and renews a Let's Encrypt certificate (what
   makes HTTPS work) on its own. There's no certificate client to install and
   no renewal to schedule. Ports 80 and 443 must be reachable from the internet
   for Let's Encrypt to check the domain.
4. **Keep `TRUSTED_PROXY=true`**, the compose default. Caddy handles HTTPS and
   passes requests on over plain HTTP, so the app reads the `X-Forwarded-Proto`
   header Caddy adds to know the browser is on HTTPS, and marks the session
   cookie `Secure`. Trusting that header is only safe because Caddy sets it and
   nothing else can reach the app.
5. **Back up the database and the `caddy_data` volume.** The database is the
   `data` folder beside the compose file, or Postgres. It holds every object
   definition, layout, view, and record. `caddy_data` holds the certificates
   and the Let's Encrypt account key.
6. **On Postgres, set a strong password** in `DATABASE_URL` and
   `POSTGRES_PASSWORD` rather than the `missionflow` default.
7. **If you plan to encrypt fields, set `ENCRYPTION_KEY` and keep a copy off
   the server.** Without the key, a backup is useless for encrypted fields, and
   the key isn't in the backup. See
   [Encrypted fields](../admin/fields.html#encrypted-fields).

The API serves the web app itself, so there's no second service to set up and
nothing in front that has to know the app's addresses. See
[Running in containers](containers.html).

---

Next: [Troubleshooting](troubleshooting.html)
