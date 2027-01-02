# User testing

Browser tests and seed data that use MissionFlow only through its screens,
the way real people do. Nothing here imports the server or web code or writes
to the database: each run starts the built `mission-flow` program on a new,
empty database and signs in like a person. There are five exceptions. The API
token test calls the API, since that is all a token is for. The [second
language](#a-second-language) reads the app's own word lists, and sets the
language before the app starts. And four tests use a small program of their
own, `server/cmd/usertesting`, which is never shipped:

- **First sign-in** runs the desktop app without its window, because the
  welcome and *This computer* screens exist only there.
- **The plugin screen** starts with the small test plugin in
  `plugins/grant-tracking` already installed, because people install plugins from public git addresses,
  which a test shouldn't depend on.
- **The plugin update** runs the server with every plugin address leading to a
  folder of releases on the same machine (`server/cmd/usertesting/releases.go`),
  so the test can publish the new release itself.
- **The refund** runs the server with plugins' web requests sent to a pretend
  Square on the same machine (`lib/square-stand-in.ts`), so it needs no token.
  The app itself won't reach a private address. Our Square plugin is the real
  one.
- **Single sign-on** runs the server with its web requests sent to a
  pretend identity provider on the same machine (`lib/idp-stand-in.ts`). It
  signs its answers and checks the PKCE verifier and client secret as a real
  one would, and shows the browser a sign-in page with one button.
- **The file stores** run the server with a fake storage plugin for each
  kind of connection installed (`lib/storage-plugins.ts`), and plugins' web
  requests sent to a pretend storage service on the same machine
  (`lib/storage-stand-in.ts`). It checks keys as a real service would, and a
  test can make it fail in each way a store can.
- **The password reset and the emails to several people** run the server
  with a mail catcher (`server/cmd/usertesting/mail.go`): each email is
  written whole to a folder the test reads (`lib/inbox.ts`), in place of
  being sent. The app's own log rightly leaves out a reset code.

The plan behind it is the *Organization Models and Seed Data* doc: three
example organizations (an arts center, a community food bank and a youth
mentoring program), each with its own objects, reports, public forms,
people and processes.

## Running it

```sh
# once: build the app (needs Go, Node and make), then install this folder's tools
npm run build:app
npm ci

npm test                  # every model: setup, processes, the small generator
npx bddgen && npx playwright test --project arts-center      # one model's processes
make -C .. demo && npx playwright test --project demo   # the browser demo
npx playwright test --project '*:language'     # every model's processes in the second language
SEED=12345 npm test       # repeat a run exactly
SECOND_LANGUAGE=fr npm test   # choose the second language
RUN_SIZE=full npm test    # a year of data instead of a month
A11Y=survey npm test      # collect accessibility findings instead of failing
```

### Running only some tests

The whole suite takes about 40 minutes. To run only the features you're
working on, name them:

```sh
npm run only -- import-households                  # one feature, on desktop
npm run only -- food-bank/recycle-bin first-visit  # a model and a file name, or two features
npm run only -- food-bank                          # all of one model's processes
npm run only -- rebrand --grep "logo"              # only scenarios whose name has "logo"
npm run only -- rebrand --phone --language         # also on a phone, and in the second language
npm run only -- rebrand --fresh                    # build the model's setup again first
npm run only -- rebrand -- --headed --workers 1    # anything after -- goes to Playwright
npm run only -- --list                             # every feature there is
```

Most of a short run's time used to go on setup, which builds the model through
the screens. `npm run only` reuses the snapshot the last setup saved instead,
as long as the app, the model's setup feature, its files in `models/`, the
setup's steps (`tests/steps/setup.ts`, `session.ts` and the model's own steps
file) and the helpers in `lib/` are all older than the snapshot. A new or
changed step for another feature leaves it current. If you change a step
file that a setup uses beyond those, add `--fresh`.
If any is newer, or there is no snapshot yet, the setup runs first and says
why. `REUSE_SETUP=1 npx playwright test …` does the same for a run you write
out yourself. `npm run test:scripts` tests the runner itself.

Every run prints its `SEED`. The same seed makes the same people, choices
and mistakes, so a failure can be repeated exactly. A failed test keeps a
Playwright trace in `test-results/`; open it with
`npx playwright show-trace <path>/trace.zip`.

GitHub runs them before each release's image and installers are built, one
machine per model. To run them any other time, go to Actions → Browser tests →
Run workflow. If a test fails, the run keeps its picture and trace for 14 days.

The gift shop test takes a payment through Square's sandbox, which takes
pretend payments. Set `SQUARE_SANDBOX_TOKEN` to a sandbox access token from
developer.squareup.com (and `SQUARE_SANDBOX_LOCATION` for a location other
than the account's main one). The machine running the app must be able to
reach Square. Without a token, the test stops once the stock is in and is
marked skipped.

The catalog test downloads the real plugin catalog and installs one of its
plugins, picked at random, so it needs the internet. It fails if the catalog
offers a plugin that can't be installed. Where `HTTPS_PROXY` is set, it runs
the tests' own server, which goes through that proxy; the app never does.

## How the tests are written

The tests are plain English sentences in `tests/<model>/*.feature`, run with
[playwright-bdd](https://github.com/vitalets/playwright-bdd). `npm test` turns
them into Playwright tests in `.features-gen/` first. After changing one, run
`npx bddgen` before calling `npx playwright test` yourself; it also lists any
sentence that no step matches.

```gherkin
Given a new person, {member}
And I am logged in as the front desk
When I create a new Supporter, {member}
And I edit the Person "{member}":
  | City | Riverside |
Then the record shows:
  | City | Riverside |
```

- **Given** and **When** do something, **Then** checks something.
- `{member}` is a made-up person, new for every scenario. `{member.first}`,
  `{member.email}` and so on are parts of them. `{n}` is a number that keeps
  names apart.
- Dates read as people say them: `today`, `in 7 days`, `10 days ago`.
- People are named by role ("the front desk"), or by name where two share one.
- Names, amounts and other details change with the seed. The path a scenario
  takes doesn't: a different path is a different scenario.

The steps behind the sentences are in `tests/steps/`, one file per kind of
work. Look there before writing a new one: most work on records, forms and
views already has a sentence. `lib/` does the clicking.

### Diagrams

`npm run diagrams` draws every scenario as a flowchart in
[`test-diagrams.md`](test-diagrams.md). `scripts/diagrams.cjs` picks each
step's color from how its sentence starts, so start new sentences like the ones
there: "I open the", "I fill in", "I edit the".

## How a run works

For each model, in order:

1. **Setup** (`tests/<model>/setup.feature`): an admin signs in to an empty
   database and builds the model through Setup: objects, fields, layouts,
   profiles, users, user groups, access rules on the private objects, views,
   dashboards, forms, home pages and sidebars. The database is then saved to
   `.snapshots/` so later tests skip this part.
2. **Processes** (the other features in `tests/<model>/`): each acts out one piece of
   work as the people who do it, signed in with their own profiles, on
   desktop and on a phone, in English, then on desktop in the run's [second
   language](#a-second-language). Each worker starts from a copy of the snapshot.
3. **Generator** (`tests/<model>/generate.feature`): several browsers at
   once play out a month (or a year) of the organization's work, then check
   that every report has rows and that its totals match what was entered.

## The models

| Model | Folder | Processes |
| --- | --- | --- |
| Arts center | `models/arts-center/` | A class at a member discount; building and filling a term; a grant to its final report; a course fills and the waitlist moves up; a new member's paperwork; the front desk reads the dashboards; a course keeps its first and last enrollment; the exhibition team reads the season records; a gift shop order is paid for online; the front desk starts the day; the education director reworks a view and a dashboard; an admin rebrands the center; the admin shares out Setup one part at a time; a form goes on a partner’s website; a ticket is refunded; records that update each other can't go round for ever; every screen opens in English and in a second language, its tab naming it; the front desk records how a person likes to be known; staff email several people from the right address; a forgotten password is reset with an emailed code; Setup's front page and support details |
| Food bank | `models/food-bank/` | A new household's first visit; a volunteer shift from signup to hours; a holiday food drive; a household's year of visits; a deleted food load comes back from the recycle bin; a household keeps its first site and last pounds; user groups share the heavy loads; last year's households are imported; an admin tidies the warehouse's sidebar; an admin checks the nightly jobs; “today” follows the organization’s time zone; a partner's address uses its country's regions; views filter on choices picked from a list, and summarize by owner |
| Youth mentoring | `models/youth-mentoring/` | A mentor from application to approved; making a match; a month of check-ins with a safety flag; a match's numbers keep themselves; a mentor's application file; a match keeps its own history; the recruitment checkers read the match file; an admin changes the referral form; an integration gets an API token; an admin turns on a plugin and staff use its screen; first sign-in on a fresh install; a password that is too long is refused; staff comment on a person and attach files; an admin installs a plugin from the catalog; an administrator adds a language of their own; an admin updates a plugin whose new release clashes with their field; text typed in a lookup box isn't mistaken for a record; staff record who a young person's family and contacts are |

The browser demo (`demo/`) has one feature of its own, in `tests/demo/`: a
visitor attaches a file and gets it back, and Setup offers only the database
for files. It needs no setup, but `npm test` runs it too, so run `make demo`
from the top of the repository first.

## The generator

`models/<model>/play.ts` plays out the organization's weeks. Each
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

## A second language

Each run picks one of the languages the app comes with, besides English, from
its seed, and prints it. The `<model>:language` projects run the same processes
with the app in that language. The tests stay written in English: `lib/language.ts`
has every step look for the app's own words in the second language as well.
The English stays in the search because an organization's own names, such as
its fields and forms, aren't translated. So these runs show that the work can
be done in the language, not that every word is translated.

Leftover English is `every-screen.feature`'s job. It opens every screen in the
app's router in both languages, at desktop and phone size, and fails if any of
the app's own words are still in English. A new screen fails it until the test
has an address for it.

Four features set up their own language or start on a new install, so they are
tagged `@english-only`: the new language, the form on a partner's website, every
screen, and first sign-in.

## Accessibility

Every screen a test opens is checked with axe: whether controls have names,
whether text stands far enough apart from its background, whether the page
has landmarks, whether hidden things can still be reached by keyboard. A
violation is a soft failure: the test carries on to its last step, so
everything after the screen still gets tested, and then fails, listing each
screen's violations with the rule, the screen, what axe pointed at, why axe
says it breaks, and the element itself.

Each screen is read in the light theme, then its text contrast again in the
dark one. Contrast covers text only: axe doesn't measure icons, borders or focus
outlines, and skips text whose background it can't work out.

To collect the whole list instead of stopping at the first failure, run a
survey. The survey appends, so start a fresh list:

```sh
rm -f .runs/a11y.tsv
A11Y=survey npx playwright test --project arts-center
grep -v '^#' .runs/a11y.tsv | cut -f1,3 | sort | uniq -c | sort -rn   # which rules, on which screens
```

Every finding is appended to `.runs/a11y.tsv`, one line per rule, screen and
element, so the same problem on several screens can be fixed once. The last
two columns are axe's own reason — the colours and ratio behind a contrast
complaint, the name a control is missing — and the element as the browser
sent it, which is what turns a pointer into something to fix. The report
also records, as `# checked` comment lines, every screen the run read, so a
file with those lines and no findings means the screens passed rather than
that axe never ran:

```sh
grep '^# checked' .runs/a11y.tsv | cut -f2 | sort -u | wc -l   # screens axe read
grep -cv '^#' .runs/a11y.tsv                                     # findings, header not counted
```

A clean run is a floor, not a pass: whether a name is the useful one, or
whether a screen reads well aloud, still takes a person to judge.

## Known failures

Some tests fail because of bugs in MissionFlow that they found. Each is
logged in the *Bugs found by user testing* doc with how to see it and
which test catches it. A failing test is fixed by fixing the app, not by
changing the test.

## Layout

| Path | What it holds |
| --- | --- |
| `tests/<model>/` | The features: what is tested, in plain English |
| `tests/steps/` | The steps behind their sentences |
| `scripts/diagrams.cjs` | Draws the features as flowcharts |
| `lib/server.ts` | Starts the built app on its own database |
| `lib/demo-site.ts` | Serves the built browser demo |
| `lib/random.ts` | The seeded random source and fake-data library |
| `lib/fixtures.ts` | The running app and random stream each test gets |
| `lib/inbox.ts` | The email a server with a mail catcher kept, whole, for a test to read |
| `lib/language.ts` | The run's second language, and finding its words on screen |
| `lib/generate.ts` | Run sizes, browsers working side by side, the ledger |
| `lib/bdd.ts`, `lib/notes.ts` | The kinds of word a sentence can hold, and what a scenario remembers |
| `lib/models.ts` | Finds a model's people, objects and forms by the names features use |
| `lib/records.ts` | Records opened, made and read by name |
| `lib/people.ts` | Made-up people with messy real-world details |
| `lib/ui/` | Steps people take in the app: signing in, filling record pages |
| `lib/admin/` | Setup screens an admin uses: objects, profiles, forms… |
| `plugins/grant-tracking/` | The plugin the plugin tests install |
| `models/<model>/` | One organization: its spec, starter data, everyday work and generator |
| `.runs/`, `.snapshots/` | Databases made by runs (not committed) |
