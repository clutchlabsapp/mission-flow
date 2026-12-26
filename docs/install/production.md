[Documentation](../README.md) › [Installation](README.md)

# Going to production

What to change before real users and real data arrive.

The setup in the Quickstart is for working on the code. For a real
installation:

1. **Change the administrator's password.** Unless you set `ADMIN_PASSWORD`,
   the first password was printed in the server's log, so anyone who can read
   the log has it.
2. **Run with `--env production`.** The Docker image already does. Without it,
   or a trusted proxy that says the browser is on HTTPS (step 4), MissionFlow
   doesn't mark session cookies `Secure`, so they can travel over plain HTTP.
3. **Turn on HTTPS.** Without it, passwords cross the network where others can
   read them. If MissionFlow is the only website on a server the internet can
   reach, turn it on in **Setup › Overview** and MissionFlow gets its own
   certificate. See
   [Turning on HTTPS without a proxy](containers.md#turning-on-https-without-a-proxy).
   Otherwise put a web server such as Caddy, nginx or Traefik in front of it to
   hold the certificate and pass requests on. See
   [Putting a reverse proxy in front](containers.md#putting-a-reverse-proxy-in-front).
4. **With a reverse proxy, keep `TRUSTED_PROXY=true`**, the compose
   default. The proxy passes requests on over plain HTTP, so the app reads the
   `X-Forwarded-Proto` header the proxy adds to know the browser is on HTTPS, and marks the session
   cookie `Secure`. Trusting that header is only safe while nothing but the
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
