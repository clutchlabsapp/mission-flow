# User testing

Browser tests and seed data that use Mission Flow only through its screens,
the way real people do. Nothing here imports the server or web code, calls
the API directly or writes to the database: each run starts the built
`mission-flow` program on a new, empty database and signs in like a person.

The plan behind it is the *Organization Models and Seed Data* doc: three
example organizations (an arts center, a community food bank and a youth
mentoring program), each with its own objects, reports, public forms,
people and processes.

## Running it

```sh
# once: build the app, then install this folder's tools
npm run build:app
npm ci

npm test                  # every model: setup, processes, the small generator
npx playwright test --project arts-center      # one model's processes
SEED=12345 npm test       # repeat a run exactly
RUN_SIZE=full npm test    # a year of data instead of a month
```

Every run prints its `SEED`. The same seed makes the same people, choices
and mistakes, so a failure can be repeated exactly. A failed test keeps a
Playwright trace in `test-results/`; open it with
`npx playwright show-trace <path>/trace.zip`.

## In GitHub Actions

`.github/workflows/user-testing.yml` runs each model in its own job, at
the same time:

- **Nightly** at the small size.
- **By hand** from the Actions tab (*User testing › Run workflow*), at
  either size, with an optional seed to repeat an earlier run.

Each job keeps its Playwright report and traces for 14 days, and the
database its generator made for 30 days, under the run's *Artifacts*. It
doesn't run on pull requests while some tests fail on the known app bugs
below.

## How a run works

For each model, in order:

1. **Setup** (`models/<model>/setup.spec.ts`): an admin signs in to an empty
   database and builds the model through Setup: objects, fields, layouts,
   profiles, users, views, dashboards, forms, home pages and sidebars. The
   database is then saved to `.snapshots/` so later tests skip this part.
2. **Processes** (`models/<model>/processes/`): each acts out one piece of
   work as the people who do it, signed in with their own profiles, on
   desktop and on a phone. Each worker starts from a copy of the snapshot.
3. **Generator** (`models/<model>/generate.spec.ts`): several browsers at
   once play out a month (or a year) of the organization's work, then check
   that every report has rows and that its totals match what was entered.

## The models

| Model | Folder | Processes |
| --- | --- | --- |
| Arts center | `models/arts-center/` | A class at a member discount; building and filling a term; a grant to its final report |
| Food bank | `models/food-bank/` | A new household's first visit; a volunteer shift from signup to hours; a holiday food drive |
| Youth mentoring | `models/youth-mentoring/` | A mentor from application to approved; making a match; a month of check-ins with a safety flag |

## The generator

`models/<model>/generate.spec.ts` plays out the organization's weeks. Each
staff member works in their own signed-in browser, and public visitors each
get a fresh device with an address of their own, all at the same time. Each
week is planned first from the seed (who joins, who signs up, who pays), and
a ledger keeps count of what should come of it. Then:

1. *Morning:* visitors fill in public forms while staff do their own work
   (door sales, gifts and grants at the arts center; returning households'
   visits and incoming food at the food bank; interviews, background
   checks and check-in calls at the mentoring program).
2. *Afternoon:* staff work through the new form entries.
3. *Evening:* at the food bank, new households get their first food, and
   the volunteer desk marks who came and puts up next week's shifts. At the
   mentoring program, the admin hands new matches to their specialists,
   and the program manager follows up safety concerns and closes matches
   that end.

At the end an admin opens every report and checks it has rows, and that its
counts and totals match the ledger. The database is saved as
`.snapshots/<model>-small.sqlite` (or `-full`) for demos and screenshots.

| Size | Weeks | Browsers | Records | Time |
| --- | --- | --- | --- | --- |
| `small` (default) | 4 | 4 | 150 to 300 per model | 5 to 12 minutes per model |
| `full` | 52 | 8 | 2,000 to 3,000 per model | a few hours |

## Known failures

Some tests fail because of bugs in Mission Flow that they found. Each is
logged in the *Bugs found by user testing* doc with how to see it and
which test catches it. A failing test is fixed by fixing the app, not by
changing the test.

## Layout

| Path | What it holds |
| --- | --- |
| `lib/server.ts` | Starts the built app on its own database |
| `lib/random.ts` | The seeded random source and fake-data library |
| `lib/fixtures.ts` | The running app and random stream each test gets |
| `lib/generate.ts` | Run sizes, browsers working side by side, the ledger |
| `lib/people.ts` | Made-up people with messy real-world details |
| `lib/ui/` | Steps people take in the app: signing in, filling record pages |
| `lib/admin/` | Setup screens an admin uses: objects, profiles, forms… |
| `models/<model>/` | One organization: its spec, setup, processes, generator |
| `.runs/`, `.snapshots/` | Databases made by runs (not committed) |
