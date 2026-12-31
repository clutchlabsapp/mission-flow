# Contributing to MissionFlow

MissionFlow is free under the GNU Affero General Public License, version 3, and
you can change it however you like. This page is about getting a change back
into the project, so it helps everyone else too.

Start by reading [the README](README.md) for what the app does, and
[the docs](docs/README.md) for how it's used. For a question rather than a
change, open an issue or read
[Going to production](docs/install/production.md) first. Most support questions
are answered there.

## What counts as a contribution

Docs, translations, bug reports, and design ideas are all welcome, and they're
often more useful than code. A page that explains something the app makes
confusing is a real contribution. So is a typo in a field's help text.

Before you build something, check whether it belongs in a plugin. Plugins are
separate repositories that add objects, fields, and screens, and they install
without a fork. If your change is a new object for your own organization, or a
screen only you need, write a plugin instead. See
[Plugins](docs/admin/plugins.md) and the three sample plugins in
`examples/plugins`.

## Getting a copy running

You need Go 1.26 or later, Node.js 22 or later, and Make. Docker only for
containers and Postgres. See [Prerequisites](docs/install/prerequisites.md).

```bash
git clone https://github.com/<you>/mission-flow.git
cd mission-flow
git submodule update --init   # optional: the three sample plugins
(cd web && npm ci)            # the web app's packages; make doesn't install them
make serve-all               # builds the web app, serves everything on :8080
```

The first start makes `server/mission-flow.sqlite` with the starter schema and
an admin, `admin@missionflow.local`, whose password is printed once in the log.

While you work on the web app, run `make server` and `make web` in separate
terminals, so Vite reloads the page on :5173 as you edit.

## Running the tests

```bash
make test   # the server's words, go vet, the Go tests, then the web app's tests
```

That runs on SQLite. To run the same tests against Postgres, point
`TEST_DATABASE_URL` at a database the tests may create and drop tables in:

```bash
export TEST_DATABASE_URL=postgres://missionflow:missionflow@localhost:5433/missionflow_test
make test
```

Never point it at a database holding real records. See
[Configuration](docs/install/configuration.md) for the Postgres setup.

Every database test runs once for each database available, so a change that
works on one and breaks the other fails. Run it both ways before you open a
pull request.

If a test fails, read the message: the tests are written to say what went wrong
in plain words, and that's usually the fix.

## Writing anything people read

Everything you write for people to read, including docs, help text, screen text,
and release notes, follows [STYLE.md](STYLE.md). It's the project's own writing
guide, and it says to follow it even when its sources disagree.

The parts people hit most:

- **Plain words, active voice, present tense.** "The app shows an error", not
  "An error will be displayed".
- **Explain why.** A rule with no reason gets ignored. Give the reason, then
  what happens if it's ignored.
- **Use the app's words.** Object, field, record, profile, user group. The
  table in STYLE.md lists the ones people get wrong.
- **Don't invent features.** Check the claim in the running app before you
  write it.
- **Headings say what's under them,** in sentence case.

Docs pages start with a breadcrumb line, and links name the page they go to:

```markdown
[Documentation](../README.md) › [Administrator guide](README.md)
```

If your change alters a screen a docs page shows, retake the image:

```bash
make docs-screenshots SHOTS="home view-builder"
```

## Translations

Spanish, French, and Chinese ship with the app, but their words were written by
machine and haven't been read by a fluent speaker. Reviewing them is one of the
most useful contributions you can make. Read
[Languages](docs/admin/languages.md) for how an admin adds and edits a language,
and how you'd hand words back.

## Before you open a pull request

- **Name your branch for what changes,** such as `fix-export-permission`.
- **Add a line to [CHANGELOG.md](CHANGELOG.md)** under Unreleased. Write it as
  what someone can now do, or what no longer goes wrong, not as what you
  changed in the code. Put `Fixed:`, `Changed:`, or nothing at the front, the
  way the entries around you do.
- **Run `make test`,** on both databases if your change touches a query.
- **GitHub runs the quick tests once,** when you open the pull request or mark
  it ready: the Go tests on both databases, the web app's tests and a build.
  Later pushes don't run them again until it's merged, so run them yourself.
  The [browser tests](user-testing/README.md) run before each release.
- **Keep one idea per pull request.** A pull request that renames a field and
  fixes a bug can't be reviewed or reverted as one thing.

Say in the pull request how you checked it, and show a screenshot or the steps
if it changes what people see.

## Your license

Your contribution is licensed under the AGPL, the same as everything else here.
You don't sign anything, and there's no contributor agreement to agree to.

One consequence worth knowing: the AGPL means anyone running a changed copy of
MissionFlow as a service owes its source to their users. That's deliberate.
See the [License](README.md#license) section in the README. If the AGPL doesn't
suit your situation, ask us; other arrangements are possible, and we'd rather
hear from you than lose your work.

You keep the copyright to what you write. We don't ask you to assign it to
Clutch Labs, because the AGPL already lets us share your work with everyone else.

## What happens to your pull request

We read it, and we'll say what we think. Some changes need a reason we can
check against the app, and some need a decision about the project's shape, which
takes longer. A pull request that sits open isn't a snub: say what you need
from us in it, and we'll answer.

If you'd like to talk about direction rather than code, open an issue and say
what you're trying to do with the app. That's the question we can actually
answer.
