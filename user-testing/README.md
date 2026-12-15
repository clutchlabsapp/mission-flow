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
(cd ../web && npm ci && npm run build)
(cd ../server && go build -o ../bin/mission-flow .)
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

## Layout

| Path | What it holds |
| --- | --- |
| `lib/server.ts` | Starts the built app on its own database |
| `lib/random.ts` | The seeded random source and fake-data library |
| `lib/fixtures.ts` | The running app and random stream each test gets |
| `lib/ui/` | Steps people take in the app: signing in, filling record pages |
| `lib/admin/` | Setup screens an admin uses: objects, profiles, forms… |
| `models/<model>/` | One organization: its spec, setup, processes, generator |
| `.runs/`, `.snapshots/` | Databases made by runs (not committed) |
