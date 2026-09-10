[Documentation](../README.md) › [Installation](README.md)

# Going to production

What to change before real users and real data arrive.

This is a development setup. For a real deployment:

1. **Change the admin password.** The seeded one is published in this file.
2. **Run with `--env production`.** Session cookies are only marked `Secure` in
   production, so without this they can travel over plain HTTP.
3. **Terminate TLS in front of the app.** The server speaks HTTP; put a reverse
   proxy (nginx, Caddy) in front of it.
4. **Build the web app for production** with `cd web && npm run build`, and
   serve the resulting `dist/` from that same proxy so the browser sees one
   origin.
5. **Back up Postgres.** Every object definition, layout, report and record
   lives there; there is no other state.
6. **Set a strong `DATABASE_URL` password** rather than the `missionflow`
   default from the compose file.

---

Next: [Troubleshooting](troubleshooting.md)
