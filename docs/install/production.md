[Documentation](../README.md) › [Installation](README.md)

# Going to production

What to change before real users and real data arrive.

The setup in the Quickstart is for working on the code. For a real
installation:

1. **Change the administrator's password.** Unless you set `ADMIN_PASSWORD`,
   the first password was printed in the server's log, so anyone who can read
   the log has it. It stops working after 48 hours. If you miss that, [set a new
   one from the command line](troubleshooting.md#nobody-can-sign-in).
2. **Run with `--env production`.** The Docker image already does. Without it,
   or a trusted proxy that says the browser is on HTTPS (step 4), MissionFlow
   doesn't mark session cookies `Secure`, so they can travel over plain HTTP.
3. **Use a reverse proxy to handle HTTPS.** The app speaks plain HTTP, so put
   a web server such as Caddy, nginx or Traefik in front of it to hold the
   certificate and pass requests on. See
   [Putting a reverse proxy in front](containers.md#putting-a-reverse-proxy-in-front).
4. **Keep `TRUSTED_PROXY=true`**, the compose default. The proxy passes
   requests on over plain HTTP, so the app reads the `X-Forwarded-Proto`
   header the proxy adds to know the browser is on HTTPS, and marks the session
   cookie `Secure`. If the header says a visitor came over plain HTTP, the app
   sends them to HTTPS before they can sign in. Trusting that header is only safe while nothing but the
   proxy can reach the app. **If visitors pass through more than one proxy**,
   such as Cloudflare and then nginx, set it to how many: `TRUSTED_PROXY=2`.
   Otherwise one person's wrong passwords can block everyone. See
   [Putting a reverse proxy in front](containers.md#putting-a-reverse-proxy-in-front).
5. **Back up the database.** It's the `data` folder beside the compose file,
   or Postgres. It holds every object definition, layout, view, and record.
6. **On Postgres, set a strong password** in `DATABASE_URL` and
   `POSTGRES_PASSWORD` rather than the `missionflow` default.
7. **Set `ENCRYPTION_KEY` and keep a copy off the server.** Without it, nobody
   can use [two-step sign-in](../admin/users-and-profiles.md#require-two-step-sign-in),
   reset a forgotten password by email, or
   [encrypt fields](../admin/fields.md#encrypted-fields). A backup doesn't
   include the key, and its encrypted values can't be read without it.

The API serves the web app itself, so there's no second service to set up and
nothing in front that has to know the app's addresses. See
[Running in containers](containers.md).

---

Next: [Troubleshooting](troubleshooting.md)
