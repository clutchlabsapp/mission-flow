# How it came to be built this way

The choices behind MissionFlow's design, roughly in the order we made them,
drawn from the commit messages. Each links to the commits that say more.
[Architecture](architecture.md) describes the result, and
[Reading the code](reading-the-code.md) shows where to find it.

## Objects are data

Every nonprofit tracks different things, so the first decision was that an
object's definition is a row in the database, not a table of its own. Adding a
field changes one JSON document: no migration and no restart.

That moves work from the database to us. We cast each value to its field's
type, and we build the indexes. At first a unique check read every record, 11
seconds a save at 50,000 records; now it is one indexed lookup ([aeab08c](https://github.com/clutchlabsapp/mission-flow/commit/aeab08c)). An
administrator can index a field, and MissionFlow builds an index that matches
the query exactly, because otherwise the database won't use it ([3bc8b13](https://github.com/clutchlabsapp/mission-flow/commit/3bc8b13)).

Formulas follow lookups, up to three deep, and check access at each step, so
they can't reveal what a person may not see ([c7cb67a](https://github.com/clutchlabsapp/mission-flow/commit/c7cb67a)). They are never stored.
That was simple until people wanted to filter by one. So the database now
narrows the list first, and the server works out the rest, for up to 20,000
records ([7ac266c](https://github.com/clutchlabsapp/mission-flow/commit/7ac266c)). Roll-ups made the opposite choice: they are stored, and
recounted in the same save as the record they count ([e3e1c9c](https://github.com/clutchlabsapp/mission-flow/commit/e3e1c9c)).

## One way in

Every record change goes through one service, in one transaction. That is what
makes three separate logs trustworthy: an event feed for other systems, a
history of each record, and an audit log of what administrators do. They are
separate because the feed must be pruned, and the other two never can be
([adc56b4](https://github.com/clutchlabsapp/mission-flow/commit/adc56b4), [03316c7](https://github.com/clutchlabsapp/mission-flow/commit/03316c7)).

Other systems ask the feed what is new instead of being sent webhooks
([310b8ff](https://github.com/clutchlabsapp/mission-flow/commit/310b8ff)). It stays a few seconds behind, since a slow save could otherwise
appear after a reader had passed it.

An API token acts as a user, with that user's profile, so there is no second
set of permissions to keep in step ([a69ba37](https://github.com/clutchlabsapp/mission-flow/commit/a69ba37)). The same idea returns
throughout: search, dashboards and plugin screens all see only what the person
looking may see.

## One question, one view

Lists and reports began as separate features, then turned out to be the same
question asked twice. They became a single saved view ([7573937](https://github.com/clutchlabsapp/mission-flow/commit/7573937)). Dashboards
draw views ([c3e928b](https://github.com/clutchlabsapp/mission-flow/commit/c3e928b)), and so do reports on form entries ([8dd1d0e](https://github.com/clutchlabsapp/mission-flow/commit/8dd1d0e)).

Forms went the other way. A form is its own JSON document and its entries stay
apart from records, so changing a form never changes an object. The browser
works out a form as someone fills it in, but the server works it out again and
keeps its own answer.

## One program, one file

MissionFlow has to run where nobody is paid to look after it. We already
supported two databases, with everything they disagree about in one place
([5c26507](https://github.com/clutchlabsapp/mission-flow/commit/5c26507)). SQLite then became the default, since it is one file with nothing
to set up, and Postgres stayed as the choice for larger installs ([48dab5c](https://github.com/clutchlabsapp/mission-flow/commit/48dab5c)).

Setup took several containers, then one that prepares its own database
([42e9519](https://github.com/clutchlabsapp/mission-flow/commit/42e9519)). Files live in the database too, stored once however many records
use them ([4bfca38](https://github.com/clutchlabsapp/mission-flow/commit/4bfca38)), so one backup holds everything except the encryption key.

That paid off later. The desktop app is the same server, shown in its own
window ([368c9f3](https://github.com/clutchlabsapp/mission-flow/commit/368c9f3), [f4c8184](https://github.com/clutchlabsapp/mission-flow/commit/f4c8184)).

Encrypted fields are sealed just before they are stored. The cost is real:
they can't be searched, sorted or filtered. The server won't start with the
wrong key, because saving under it would be worse ([9ad6891](https://github.com/clutchlabsapp/mission-flow/commit/9ad6891)).

## Plugins get a locked box

Plugins let one organization add what others don't need. They run someone
else's code, so they start with nothing: a fresh sandbox for each call, with no
files and no network. All they can use is the functions we hand them, so a
missing permission is a missing function ([9f42632](https://github.com/clutchlabsapp/mission-flow/commit/9f42632)).

The rest follows from that:

- A plugin's screen is drawn on the server and acts only as the person using
  it ([45edaf6](https://github.com/clutchlabsapp/mission-flow/commit/45edaf6), [5aaab96](https://github.com/clutchlabsapp/mission-flow/commit/5aaab96)).
- Web requests reach only public addresses ([82b696c](https://github.com/clutchlabsapp/mission-flow/commit/82b696c)). The server adds the keys
  itself, so plugin code never sees them ([e8f65bc](https://github.com/clutchlabsapp/mission-flow/commit/e8f65bc)).
- Payments are plugins too. A notice from the payment service is only a hint to
  go and ask, never proof that someone paid ([2e7030e](https://github.com/clutchlabsapp/mission-flow/commit/2e7030e), [385d007](https://github.com/clutchlabsapp/mission-flow/commit/385d007)).
- What a plugin defines is locked, so its screens keep working and it can be
  updated in place ([010b9c0](https://github.com/clutchlabsapp/mission-flow/commit/010b9c0)).

## Access grew in layers

Access began with profiles: what someone can do with each object and field.
Two gaps appeared. Private records sometimes need sharing, so user groups and
access rules came next ([39b0617](https://github.com/clutchlabsapp/mission-flow/commit/39b0617), [f71ec21](https://github.com/clutchlabsapp/mission-flow/commit/f71ec21)). And small teams share the setup
work, so Setup was split into nine permissions a profile can hold ([9be5861](https://github.com/clutchlabsapp/mission-flow/commit/9be5861)).
Holding one gives no access to records.

## Any language, without code

Words on screen come from a catalog, and administrators can add a language or
change any word. A browser downloads a language once, and again only when it
changes; an English-only install downloads nothing ([a93a9c1](https://github.com/clutchlabsapp/mission-flow/commit/a93a9c1)).

The server still writes its messages in English, and the browser recognizes
and translates them ([07c2280](https://github.com/clutchlabsapp/mission-flow/commit/07c2280)). The server's code stays readable, but the
list of messages is found by searching that code. A new way of refusing a
request has to be taught to the search, or its messages are missed
([89f8851](https://github.com/clutchlabsapp/mission-flow/commit/89f8851)).

## Tested by breaking it

Late on, we began replaying requests and background jobs with each database
call failing in turn ([455e164](https://github.com/clutchlabsapp/mission-flow/commit/455e164)). Every run must report the failure and change
nothing. This found real faults, such as telling a payment service we had its
notice when it wasn't saved. It is also why handlers that save more than once share a
transaction.

The browser tests use the app only through its screens, as three made-up
organizations, and check accessibility and a second language as they go.

## What we changed our minds about

| We had | Now | Why |
| --- | --- | --- |
| A full chart library in the browser | Only the parts that draw ([b380b70](https://github.com/clutchlabsapp/mission-flow/commit/b380b70)) | It halved a 300 KB download |
| An "administrator" checkbox | A built-in Admin profile ([fb11b53](https://github.com/clutchlabsapp/mission-flow/commit/fb11b53)) | Two answers to one question could disagree |
| A table for each small feature | Shared tables for pages and settings ([8d5e303](https://github.com/clutchlabsapp/mission-flow/commit/8d5e303)) | 35 tables became 30 |
| Form entries shared with profiles | Access rules, as on records ([6d72979](https://github.com/clutchlabsapp/mission-flow/commit/6d72979)) | One way to share, and it can depend on the answers |
| "Today" in UTC | The organization's time zone ([5e7f81c](https://github.com/clutchlabsapp/mission-flow/commit/5e7f81c)) | The day changed at the wrong hour |
| Deleted fields kept their values | The values go too ([88c3949](https://github.com/clutchlabsapp/mission-flow/commit/88c3949)) | They stayed in the database, out of sight |
| One saved row for each language | One for each word ([a93a9c1](https://github.com/clutchlabsapp/mission-flow/commit/a93a9c1)) | Two people saving at once could lose work |

Most of these are the same lesson: when two things answer one question, keep
one. Before adding a table, a permission or a setting, look for the one that
already does the job.
