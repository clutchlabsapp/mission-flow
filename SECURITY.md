# Security policy

MissionFlow holds the records an organization keeps about the people it serves:
families, donors, applicants, minors, their addresses, their gifts. So a bug that
lets someone see or change a record they shouldn't is worth reporting quietly,
and fixing before anyone is exposed.

## Supported versions

Security fixes ship in the newest release. A MissionFlow version is the date of
its release, such as 2026.12.21, and there are no older lines still being patched.
A fix isn't backported to an older build: you get it by upgrading.

| Version | Gets security fixes | What to do if you find one |
| --- | --- | --- |
| The newest release | Yes | Tell us, then upgrade once the fix ships |
| Any earlier release | No | Upgrade first, and check the bug is still there |

Testing against an older build costs you time and ours, because the code has
moved on. If the bug only reproduces on a version you're running, say so and we
still want it. We just need to know which one.

## Reporting a vulnerability

Please don't open a public issue, pull request, or discussion about one. A
public write-up is a working recipe while your users' records are still exposed.

**Email:** security@getmissionflow.org

If you prefer, GitHub's private "Report a vulnerability"
form on the Security tab works too. Either way, we answer the same.

Tell us:

- What you can do that you shouldn't be able to, in one sentence. Read a
  record, change one, sign in as someone else, make the server reach a host
  off the public internet.
- How you did it, step by step, from a fresh install if you can manage one. A
  script or proof of concept helps if you have one.
- Which version you tested, such as 2026.12.21, and whether the newest release
  still has it.
- How bad you think it is. A severity score (CVSS 3.1 or 4.0) is welcome if
  you have one. A plain sentence about what an organization would lose is just
  as useful to us.
- Anything you'd change to fix it.
- Whether you're happy to be credited by name when we publish the fix.

### What we treat as a vulnerability

Anything that breaks the boundary between one user and another's data, or lets
someone reach outside the app. Concretely:

- Access rules and profiles that let a user see, change, or export records
  they shouldn't, including through the API, the event feed, a public form, or
  a view that summarizes records they can't open.
- Sign-in, two-step sign-in, recovery codes, and session cookies: anything that
  lets someone in without their own credentials, or keeps an old session alive
  after a password change.
- Encrypted fields that come back in the clear, or that leak through a search,
  a formula, a lookup, or an error message.
- The server making its own outbound request to a host it shouldn't. Plugins
  choose the hosts they reach, so [netguard](server/internal/netguard) checks
  every connection at the moment it's made. A way around that is a bug.
- Uploads, attachments, and logos that run code, escape their folder, or are
  served with a content type the browser acts on.
- Rate limits that don't hold where they should: signing in, two-step sign-in,
  a public form, search, and a plugin's endpoints. The counts live in memory
  and reset when the server restarts, so a limit is a way to slow a script,
  not a quota. Say which one you got past.

A missing feature, a confusing message, or a slow screen is an issue, not a
vulnerability. So is a weak default in a setup you chose yourself. But tell us
anyway if the docs led you there, because that's a docs bug we can fix.

### Keep real records out of your report

This is where reporting on a CRM differs from most projects. The data in a
MissionFlow database is about real people, and a report tends to get quoted
later in an advisory.

- Use the sample organization the docs already use: the Chen family, Bright
  Futures Foundation, and the Spring Gala. Everyone recognizes it as made up.
- Don't paste a value from a production database, a screenshot with real names,
  or an export. Redact it before you write.
- Don't paste `ENCRYPTION_KEY`, an API token from Setup › API tokens, a session
  cookie, or a recovery code. A key you paste opens every encrypted value in
  your database, so treat it like a password. The app runs without a key and
  asks for one when a field, a two-step sign-in secret, or an email credential
  needs it, so you can report without one.
- Say which settings you had on, since they change what's reachable: `--env
  production`, `TRUSTED_PROXY`, SQLite or Postgres, and whether anything but
  your reverse proxy can reach the app.

## What we do with a report

Please bear in mind this project has very few contributors so please be patient as
we try to follow these procedures.

1. We try to reply within 72 hours, so you know we're on it.
2. We reproduce it and judge how bad it is.
3. We fix it on `main`.
4. We ship a release, and note the fix in [CHANGELOG.md](CHANGELOG.md) under
   Fixed, in words a staff member can act on.
5. We publish a GitHub Security Advisory, crediting you if you're okay with it.

We aim to ship a patch within 14 days of replying for something high or critical,
and 60 days for something medium. Please hold off on publishing your findings
until then. The whole point of reporting privately is to give organizations
time to upgrade before the recipe is public.

## Where fixed vulnerabilities are announced

Fixed vulnerabilities appear as [GitHub Security Advisories](https://github.com/clutchlabsapp/mission-flow/security/advisories)
and in the release notes of the release that fixes them. No advisory has been
published yet, so there's no table to keep up here. When the first one ships,
add it below with the version it was fixed in.

| Advisory | What it let someone do | Fixed in |
| --- | --- | --- |
| None yet | | |

## Writing to us in English

Reports in English are quickest for us to triage. A report in Spanish, French,
or Chinese is fine. We'll translate it.

Note that the app's own words in those three languages were written by machine
and haven't been read by a fluent speaker yet. A wrong or odd word there is a
normal issue against [Languages](docs/admin/languages.md), not a vulnerability.

## Thank you

We're grateful for the time you take to report privately, and we'll do our best
to credit you when the fix ships.
