---
layout: "doc"
title: "Plugins"
source: "docs/admin/plugins.md"
---

{% raw %}
[Documentation](../) › [Administrator guide](./)

# Plugins

A plugin is something someone else has built and published, such as Grant
Tracking, which adds Funders and Grants for tracking grant money. You pick one from a
[list in the app](#browsing-plugins), or paste the address of its git
repository. Anyone can publish a plugin on GitHub, GitLab, Codeberg, or their
own git server, and you choose whose to trust.

A plugin can add five things:

- **Objects**, like Funders and Grants.
- **Logic**: code that checks records before they're saved, reacts when
  records change, or runs every minute, hour or day. Other services can call it
  through a [webhook](#receiving-webhooks).
- **Screens**: pages of its own, listed under **Plugins** in the side menu.
- **Endpoints**: web addresses other systems can call, such as your website or
  an AI assistant. Each stays off until you turn it on.
- **A way to sign in** to MissionFlow, with an account people already have, such
  as Google or Microsoft. See
  [Signing in through a plugin](#signing-in-through-a-plugin).

Its code runs on the server in a locked box and can only do what you approved
when installing it. None of it runs in anyone's browser.

There are three sample plugins, each in its own repository.
[`grants`](https://github.com/clutchlabsapp/mf-plugins-grants) has objects,
logic, and a screen, and is the best place to start writing one. The other two
have endpoints: [`events`](https://github.com/clutchlabsapp/mf-plugins-events)
lists upcoming events for your website, and
[`mcp`](https://github.com/clutchlabsapp/mf-plugins-mcp) gives AI assistants
tools. In MissionFlow's own repository, the folder `examples/plugins` links to
all three, and `git submodule update --init` fills in their folders.

**Setup › Plugins** installs, [updates](#updating-a-plugin) and removes them,
and turns them on and off.

## Plugins that come with MissionFlow

MissionFlow comes with two plugins, installed but turned off: **PayPal** and
**Square**, which take payments on forms. Nothing they do runs until you turn
one on. See [Taking payments](payments.html).

A new MissionFlow release can bring a newer copy of either. It replaces the
installed one when the server starts, and stays on or off as you left it.
Built-in plugins can be turned off, but not removed.

![Checking what a plugin adds before installing it](../images/plugins-preview.png)

## Browsing plugins

**Browse plugins** under **Setup › Plugins** lists plugins whose code we've
read. Click **Check what it adds** on one to see everything it
would add and do. Then click **Install**, as in step 5 below.

![Browse plugins, listing three plugins with a button to check what each adds](../images/plugin-catalog.png)

The list names one release of each plugin and its exact commit. If the
release's code has changed since it was listed, MissionFlow refuses it. A
plugin you've installed isn't on this list. It's in the list of installed
plugins above it, which also shows any update. A plugin that needs a newer
MissionFlow says **Needs MissionFlow** and the release it needs.

A plugin's `id` is its namespace: `grants` starts the name of everything Grant
Tracking adds, such as `grants__grant`. No two plugins on the list share one.
If a plugin you installed from somewhere else already uses an `id`, the list
says so before you try.

MissionFlow downloads the list from
[GitHub](https://github.com/clutchlabsapp/mission-flow-plugins) once a day, in
the background, and shows the copy it kept. **Download again** gets it now. To
use another list, or none, set
[`PLUGIN_CATALOG_URL`](../install/configuration.html).

A plugin on the list still runs its own code, so read what it asks to do. To
add yours, follow the steps in that repository.

On the desktop app, some plugins say **Not supported on desktop** instead of
offering to install. See [Plugins on the desktop app](#plugins-on-the-desktop-app).

## Plugins on the desktop app

The [desktop app](../install/desktop.html) keeps everything on one computer, and
nothing on the internet can reach it. Most plugins don't mind. These parts do:

| What a plugin does | On the desktop app |
| --- | --- |
| Lets people [sign in with another service](#signing-in-through-a-plugin) | **Not supported.** The service has no web address to send people back to |
| [Receives webhooks](#receiving-webhooks) from other services | **Not supported.** Services can't call this computer |
| Takes [payments](payments.html) | Works for someone signed in at that computer, since [forms aren't public there](payments.html#on-the-desktop-app). There's no webhook address, so MissionFlow asks the service about each payment instead |
| Answers calls at [endpoints](#turning-on-a-plugins-endpoints) | Only for programs on the same computer, while MissionFlow is open |
| Runs on a schedule | Only while MissionFlow is open. A job missed while it was closed runs once when you open it |
| Objects, screens, checks before saving, email, files, and web requests | Works as on a server |

MissionFlow works this out from what the plugin asks for, so its makers don't mark
it. One that asks for something **Not supported** can't be installed. After
**Check what it adds**, you see **Not supported on desktop** where the
**Install** button would be, and why. An update that newly needs one can't be
installed either, and the release you have keeps working.

If you need such a plugin, run MissionFlow on a
[server](../install/containers.html).

## Installing a plugin

To install a plugin that isn't on the list:

1. Paste the repository address, such as `github.com/owner/repository`. Only
   `https` addresses work.
2. For a private repository, add an **access token** that can read it.
   MissionFlow uses the token for this install and doesn't save it.
3. Click **Find releases** and pick a release. A release is a tag such as
   `v1.2.0`. The newest is selected for you.
4. Click **Check what it adds**. You see the plugin's name, author, the exact
   commit (the saved version of its code), every object it would add, when its
   code runs, what it asks to do, and the code itself.
5. Click **Install**.

Nothing changes until step 5. MissionFlow checks the whole release first. If
any object is wrong, or its name is already taken, nothing is installed.

The new objects appear in the navigation and the **Object Manager**, like your
own. See [what you can change on them](#what-you-can-change).

### Why an install sticks to one commit

Someone can move a tag to different code after you looked at it. So MissionFlow
records the exact commit you were shown, and installs only that commit. If
the tag moved in between, the install stops and asks you to check again.

Later changes in the repository never reach you on their own. MissionFlow tells
you about a new release, and you decide when to update.

### How plugin objects are named

Every object a plugin adds starts with the plugin's ID and two underscores, such
as `grants__grant`. So two plugins, or a plugin and your own objects, can never
claim the same name. For the same reason, your own objects can't have two
underscores together in their API names.

### What you can change

A plugin's screens and code count on its fields being there. So the names of
its objects, and the fields and validation rules that came with it, are locked.
Only an update to the plugin changes them. The Object Manager marks each one
**Part of** the plugin.

The rest is yours: add your own fields and rules, arrange the page layout,
and choose who can see and edit the records.

If you installed a plugin with an older MissionFlow, all the fields on its
objects may be locked at first, your own included. Click **Check for updates**
to have MissionFlow find out which came with it. If the release has changed
since you installed it, they stay locked until you next update the plugin.

## Updating a plugin

MissionFlow looks for new releases once a day. **Check for updates** looks now.
A plugin with a new release says so on its row, such as **v2.0.0 is
available**. MissionFlow never installs one by itself.

1. Click **Update**. You see everything that would change: fields and objects
   added or deleted, new permissions it asks for, and new keys to enter. You
   can read its code too.
2. Click **Update to** the new release.

Your records, saved keys, settings, and the fields you added are kept. Either
the whole update happens or none of it does.

**A field the new release drops is deleted, with its values in every record.**
The list says so first. A change like that rewrites every record, and could
lock the database until it finishes, so nobody can save meanwhile. If you have
many records, pick a quiet time and [back up the database](../install/production.html)
first.

A plugin installed from a private repository can't be checked, because
MissionFlow doesn't save the access token. Install its new release from its
address, with the token, and you get the same list of changes.

### When an update can't go ahead

A warning under the plugin says what is in the way:

![A plugin with an update that adds a field whose name is already taken, with buttons to rename or delete your field](../images/plugin-update.png)

| What it says | What to do |
| --- | --- |
| The update adds a field with the same name as one of yours | **Rename your field**, which keeps its values, or **Delete your field**, which asks you to confirm |
| The update removes or changes something you use, such as in a formula, view, form, or lookup | Change each one listed, then update |
| Some records hold values that don't fit a field's new type | Open each record listed and correct the value. Deleted records count too: restore one from the recycle bin to correct it |
| The update changes a type in a way MissionFlow can't convert | Tell the plugin's author. You can stay on the release you have |
| The release needs a newer MissionFlow | Upgrade MissionFlow first |

## Turning a plugin on and off

Each installed plugin is **On** or **Off**. A plugin you install from a
repository starts on. **Turn off** stops everything it does: its checks before
saving, its reactions to changes, its scheduled work, its screens and its
payments. Its objects, their records and its saved keys stay as they are.
**Turn on** starts it again. It hears only of changes made from then, not
those made while it was off.

While a plugin is off you can still save keys under its **Connections** and
choose who may open its screens, so it's ready the moment you turn it on.

## Giving a plugin access to your objects

A plugin can always use its own objects, and the others its permissions name.
You can give it more, whatever it asks for: click **Access** on its row in
**Setup › Plugins**. A table lists every object that isn't the plugin's own,
with three boxes:

- **Read**: find and read the object's records.
- **Change**: read, create, and change them. Selecting it selects **Read**.
- **Delete**: read, change, and delete them. Selecting it selects the other
  two. The [deleting limits](#letting-a-plugin-delete-records) below apply.

A box you can't change is one the plugin asks for itself. Click **Save**.

Some plugins check records before they're saved, or are told when they change,
in every object they can use. Their row's **Code** list says so, and so does a
note above the table. For those, **Change** on an object also has the plugin
check each save there, and a check that fails stops the save. **Read** also
tells the plugin about each change there. The change takes effect right
away. If you run several copies of the MissionFlow
server, the others follow within 10 seconds. The plugin's code can see what it
has, with `schema.access()`.

Your choices stay when you update the plugin, and end when you remove it.
Only people who can manage plugins can change them. Each save goes in the
[audit log](audit-log.html).

## Letting a plugin delete records

Some plugins ask to delete records, such as one that merges duplicates. A red
box above the **Install** button says so, and lists your objects. Nothing is
selected at first.

![A plugin about to be installed, with a red box that says it can delete records, Person selected, and a button that says Install and allow deleting](../images/plugin-delete.png)

1. Select each object the plugin may delete records in.
2. Click **Install and allow deleting**. If you selected nothing, the button
   says **Install**, and the plugin can delete only the records in its own
   objects.

In the objects you select, the plugin can read, change, and delete any record,
without asking you first. These limits always hold:

- Deleted records go to the [recycle bin](recycle-bin.html), under the plugin's
  name. A plugin can't delete a record for good.
- Your objects' delete rules apply. If a lookup stops a person with donations
  from being deleted, it stops the plugin too. If a lookup deletes linked
  records along with the person, those go to the recycle bin as well, even in
  objects you didn't select.
- On a plugin's screen, people can delete only what they could delete
  themselves.

To change the list later, click **Access** on the plugin's row, and select or
deselect **Delete** (see
[Giving a plugin access to your objects](#giving-a-plugin-access-to-your-objects)).
That's also where you add a custom object you've just made. You can let any
plugin delete records there, even one that doesn't ask to.

Your choices stay when you update the plugin, even to a release that no longer
asks. They end when you remove it. If an update asks to delete records for the
first time, you see the same red box, and the button says **Update and allow
deleting**.

## Turning on a plugin's endpoints

An endpoint is a web address that another system can call to get an answer from
the plugin. A plugin that has some shows an **Endpoints** button on its row in
**Setup › Plugins**. It lists each one with its address, who can call it, and
the latest calls. Every endpoint starts off.

There are two kinds:

- **With an API token.** The caller sends an
  [API token](../integrations/api-tokens.html), and the plugin does only what
  both it and the token's user can do. Most only read. The list says so when
  one can also change records and send email.
- **Public.** Anyone on the internet can call it, with no token. It can read
  whatever the plugin has permission to read, so look at the plugin's
  permissions and code before you turn one on. It can never change records.

Turning off an endpoint, or the whole plugin, stops calls at once.
If you install a release that makes an endpoint public, or lets it
change records, that endpoint goes back to off until you turn it on again.
Removing the plugin turns them all off.

The [audit log](audit-log.html) records who turned each one on or off.

## Turning on a plugin's pages

A plugin can offer public web pages, such as an events list or a donation
page. Anyone can open them, signed in or not. A plugin that has some shows a
**Pages** button on its row in **Setup › Plugins**. Every page starts off.

For each page you choose:

- **The address.** The plugin suggests one, such as `/events`. You can change
  it. Addresses MissionFlow uses itself, such as `/login` or `/admin`, are
  refused, and two pages can't share one.
- **On or off.** Turning a page off, or the whole plugin, closes it at once.
- **The front page.** One page can be what visitors see at your MissionFlow
  address when they aren't signed in. It shows a **Sign in** link, which goes
  to `/login`. People who are signed in still get MissionFlow's home.

A page can show whatever the plugin can read, so look at its permissions and
code before you turn one on. It can never change records.

If a later version of MissionFlow starts using a page's address, MissionFlow
wins and the page is marked so you can move it. Updating a plugin to a release
without a page turns that page off. Removing the plugin turns them all off.

The [audit log](audit-log.html) records who turned each page on or off, moved it,
or made it the front page.

## Signing in through a plugin

Some plugins let people sign in to MissionFlow with an account from another
service, such as Google Workspace or Microsoft Entra. The plugin only says which
service to ask. MissionFlow checks the answer and signs the person in itself,
so the plugin's code can't let anyone in.

To set one up, open **Connections** on the plugin's row in
**Setup › Plugins**:

1. In the other service, make an app for MissionFlow. Paste in the **Return
   address** shown under **Signing in with**.
2. Copy the keys that service gives you into the connection, and click
   **Save keys**.

The sign-in page now has a **Sign in with** button. Only accounts from your own
organization are let in.

Each person then connects their account once, under **My account**. See
[Sign in with another account](../guide/getting-started.html#sign-in-with-another-account).
MissionFlow never matches people by email address, because an address can pass
from one person to another.

**Creating accounts automatically.** To let people in who have no account yet,
select **Create an account for anyone new who signs in**, select a profile for
them, and click **Save**. This needs the **Users and access**
[admin permission type](users-and-profiles.html#admin-permission-types) as well.
The profile can't be one that opens any part of Setup. If you change the
organization in the connection, this stops until you save it again.

Worth knowing:

- Passwords keep working, and so do your
  [two-step sign-in](users-and-profiles.html#require-two-step-sign-in) rules.
- When someone leaves, turn off their account in MissionFlow too. Closing their
  Google or Microsoft account doesn't sign them out of MissionFlow.
- The desktop app doesn't support this. See
  [Plugins on the desktop app](#plugins-on-the-desktop-app).

## Removing a plugin

**Remove** asks how:

- **Hide it.** MissionFlow hides the plugin's objects and keeps their records,
  just as when you [delete an object](objects.html) in the Object Manager.
  **Install again** brings the objects back with their records. Only the
  repository the plugin first came from can install it again.
- **Delete it.** MissionFlow deletes the plugin's objects and every record in
  them for good, with their files, comments, history, and the list views and
  dashboard tiles built on them. It forgets the plugin, so any repository can
  install it fresh. You type the plugin's ID to confirm. You can't undo this.

You can delete a hidden plugin later with **Delete**.

If one of your own objects looks up a plugin's object, you can't remove or
delete the plugin. Remove that lookup field first.

## Trust

Install plugins only from people you trust, and read what a plugin asks to do
before installing it.

A plugin's code runs inside MissionFlow, in a locked box:

- It has no files, no network, and no settings of its own. Each run starts
  fresh, and MissionFlow stops it if it takes too long or uses too much
  memory.
- It acts as a user of its own, named after the plugin, who can't sign in. The
  records it creates or changes show that user in their history.
- It can use its own objects fully. For anything else it needs a permission,
  which you see before installing, or access you
  [give it yourself](#giving-a-plugin-access-to-your-objects):

| Permission | What it lets the plugin do |
| --- | --- |
| `records.read:person` | Read People records (any object's API name can follow the colon) |
| `records.write:person` | Read, create, and change People records. It can't delete them |
| `records.delete` | Read, change, and delete records in the objects you select, and no others. See [Letting a plugin delete records](#letting-a-plugin-delete-records) |
| `files.read` | Open files on the records it can read |
| `files.write` | Add files to the records it can change |
| `email.send` | Send email from your [email accounts](email.html) |
| `http:api.example.com` | Make web requests to that one address, over https. `http:*.example.com` allows every subdomain of `example.com`, but not `example.com` itself. It can never reach addresses inside your own network |
| `site.scripts` | Run its own scripts on its [public pages](#turning-on-a-plugins-pages). They can call only the plugin's endpoints and the addresses above |

A plugin that checks records before they're saved can stop a save. If its code
fails or runs out of time, MissionFlow stops the save with a message naming
the plugin, so a broken check never lets bad data through. Remove the plugin to
stop it.

### Reading a plugin's code and log

For a plugin with logic, **Code** shows its files as installed, and **Log**
shows the latest lines its code logged and any failures, newest first. Each
plugin keeps its last 500 lines.

Installing, turning on and off, removing, and deleting plugins takes the
**Plugins and payments** [admin permission type](users-and-profiles.html#admin-permission-types).
**Oversight** can read their code, logs, and connection status. The
[audit log](audit-log.html) records each one, with the repository and commit.

## Writing a plugin

A plugin is a git repository with a file named `mission-flow-plugin.json` at its
top level:

```json
{
  "format": 1,
  "id": "grants",
  "name": "Grant Tracking",
  "version": "1.0.0",
  "description": "Funders and the grants they make, with amounts and deadlines.",
  "author": "Example Nonprofit Tech",
  "homepage": "https://example.org/grants-plugin",
  "setup": {
    "objects": ["objects/funder.json", "objects/grant.json"]
  }
}
```

| Key | What it is |
| --- | --- |
| `format` | Always `1` for now |
| `id` | 2 to 20 lowercase letters and numbers, starting with a letter. It starts the name of every object, and can't change later |
| `name` | What administrators see, up to 80 characters |
| `version` | Like `1.2.0`. It must match the release's tag |
| `description`, `author`, `homepage` | Optional, shown before installing |
| `minMissionFlowVersion` | Optional: the oldest MissionFlow it works with, such as `v2026.12.21`. An older MissionFlow refuses to install it |
| `permissions` | Optional: what its logic may do beyond its own objects. See [Trust](#trust) |
| `setup.objects` | The object files, as paths in the repository |
| `logic` | Optional: its code. See [Logic](#logic) |
| `endpoints` | Optional: web addresses its code answers. See [Endpoints](#endpoints) |
| `connections` | Optional: services it reaches with keys, or that call it. See [Connections](#connections) |
| `payments` | Optional: takes payments on forms. See [Payments](#payments) |
| `signIn` | Optional: a way to sign in. See [Sign-in](#sign-in) |

Each object file is an object definition, the same shape as the Object Manager
saves:

```json
{
  "apiName": "grants__grant",
  "label": "Grant",
  "labelPlural": "Grants",
  "nameField": "name",
  "fields": [
    {"apiName": "name", "label": "Name", "type": "text", "required": true},
    {"apiName": "funder", "label": "Funder", "type": "reference", "referenceTo": "grants__funder"},
    {"apiName": "amount", "label": "Amount", "type": "currency"},
    {"apiName": "deadline", "label": "Report deadline", "type": "date"}
  ]
}
```

- Every `apiName` must start with the plugin's ID and `__`.
- An object can look up the plugin's other objects, listed in any order. It can
  also look up objects most installs have, such as `person`. Where one is
  missing, the install stops and says so. It can't look up another plugin's
  objects.
- The [fields](fields.html) page lists every field type.

To publish a release, commit the files and add a tag that matches the version:

```sh
git tag v1.0.0
git push origin v1.0.0
```

#### What a new release can change

People update from one release to the next, and their records come with them:

- **Add** fields, objects and rules freely. If someone already has a field of
  their own with the new field's name, they rename or delete it first.
- **Leave out** a field or object and its values are deleted everywhere.
- **Change a field's type** only in these ways. MissionFlow converts the
  values.

| From | To | When it works |
| --- | --- | --- |
| Number or date | Text | Always |
| Text | Long text | Always |
| Text | Number, date or picklist | Only when every record's value fits |

For any other change of type, add a new field. An object or field with a new
name counts as a new one, and the old one is deleted.

### Logic

Logic is TypeScript or JavaScript, in a folder of the repository. The manifest
names the file it starts from and when it runs:

```json
"permissions": ["records.read:person"],
"logic": {
  "entry": "logic/index.ts",
  "beforeSave": ["grants__grant"],
  "events": ["grants__grant", "person"],
  "schedules": [{"name": "remindDeadlines", "every": "day"}]
}
```

| Key | What runs |
| --- | --- |
| `entry` | The file the code starts from. It can import other files in its folder and below |
| `beforeSave` | Objects whose records go to the exported `beforeSave` function before each save |
| `events` | Objects whose changes go to the exported `onEvent` function, a few seconds after they happen |
| `schedules` | Functions under the exported `schedules` that run every `minute`, `hour` or `day` |

To delete records outside the plugin's own objects, ask for `records.delete`. It
names no object, because the administrator selects them, and may select none or
change them at any time. So call `records.deletable()` to see what you can use.
A MissionFlow older than this permission refuses the plugin, so set
`minMissionFlowVersion` too.

An administrator can also give a plugin read, change, or delete access to any
object, whatever its manifest asks for. Call `schema.access()` to see what the
plugin has now, rather than assume. A plugin that only needs to be useful on
whatever it's given, such as one that finds duplicates, can ask for nothing and
let the administrator choose.

Each object in `beforeSave` must be the plugin's own, or have a
`records.write` permission. Each in `events` must be its own, or have
`records.read` or `records.write`.

Put `"*"` in either list to cover every object the plugin may use at the time:
`beforeSave: ["*"]` checks saves in every object it can change, and
`events: ["*"]` hears changes in every object it can read. That includes the
objects an administrator [gives it](#giving-a-plugin-access-to-your-objects),
and follows their choices as they change. A plugin such as one that runs
automation rules can then work on custom objects it never knew about. Its
`beforeSave` and `onEvent` get `record.object` and `event.object`, so it can
tell them apart. A MissionFlow older than this refuses `"*"`, so set
`minMissionFlowVersion` too.

MissionFlow builds the code when you check a release, so it refuses code that
can't build at that point. The code can import only its own files and the
`mission-flow` kit. MissionFlow refuses any other import, such as an npm
package.

```ts
import { records, store, ValidationError } from "mission-flow"

// Runs before each grant is saved. Return changes, errors, or nothing.
export function beforeSave(record, context) {
  if (record.data.amount <= 0) {
    throw new ValidationError([{ field: "amount", message: "A grant's amount must be more than zero" }])
  }
  if (!record.data.deadline) {
    return { changes: { deadline: "2027-03-31" } }
  }
}

// Runs after a watched record is created, changed or deleted.
export function onEvent(event) {
  console.log(`${event.object} ${event.type}: ${event.recordId}`)
}

export const schedules = {
  remindDeadlines() {
    const due = records.find("grants__grant", { filters: [{ field: "deadline", op: "lte", value: "2027-01-31" }] })
    console.log(`${due.total} reports are due soon`)
  },
}
```

**`beforeSave(record, context)`** receives:

- `record.object`, `record.id` (null for a new record), `record.isNew`
- `record.data`: the values about to be saved
- `record.previous`: the values before, or null for a new record
- `context.user`: who is saving, with `id`, `name`, and `email`

It returns `{ changes: {...} }` to change values, `{ errors: [{ field, message }] }`
to stop the save with a message on a field, or nothing. Throwing a
`ValidationError` does the same as returning errors. MissionFlow checks
changes like anything a person types. While a save is under way, the code may
read records but not create, change, delete, email, or reach the web. Do that in
`onEvent`.

**`onEvent(event)`** receives one change, as the
[event feed](../integrations/events.html) shows it: `id`, `object`, `type` (`created`,
`updated`, or `deleted`), `recordId`, `data`, and `prior` for the old values of
what changed. A plugin isn't told about the changes its own code made.

**`schedules`** functions take nothing. One that runs every minute or hour
first runs that long after the plugin is installed. A daily one
runs at 02:00 in the organization's time zone. A schedule never overlaps
itself: if a run takes longer than a minute, the next one waits. Each schedule
is listed in [Setup › Scheduled jobs](scheduled-jobs.html), where an admin can pause it,
change when it runs, or run it now.

The kit gives the code these, each one only if its permissions allow:

| Function | What it does |
| --- | --- |
| `records.find(object, query)` | A page of records: `{ records, total }`. The query can have `filters` (each `{ field, op, value }`), `search`, `sortField`, `sortDirection`, `page`, and `pageSize` (up to 200) |
| `records.get(object, id)` | One record |
| `records.create(object, data)` | Creates a record and returns it |
| `records.update(object, id, data)` | Changes the fields given and returns the record |
| `records.delete(object, id)` | Moves the record to the recycle bin, with any linked records its delete rules take along. It works in the plugin's own objects, and in those an administrator selected |
| `records.deletable()` | The API names of the objects an administrator selected. On a screen, only those the viewer may delete in too |
| `schema.access()` | Every object the plugin may read, with what else it may do there: `{ object, label, create, edit, delete }`. It covers its own objects, those its permissions name, and those an administrator gave it. On a screen, only what the viewer may do too |
| `schema.get(object)` | An object the plugin can read: `{ apiName, label, labelPlural, nameField, fields }`. Each field has `apiName`, `label`, `type`, `required`, `unique`, `encrypted`, and `editable`, which says whether the plugin may set it. No two records can share a value in a `unique` field. An `encrypted` field can't be searched or filtered, and a copy the plugin keeps isn't encrypted unless it goes in an `encrypted` field too. Lookups have `referenceTo`, picklists `picklistValues`. Custom fields are included. Fields hidden from the plugin, or on a screen from the viewer, are left out |
| `schema.linksTo(object)` | Every lookup, on any object, that points at an object the plugin can read, custom objects included. Each is `{ object, objectLabel, field, fieldLabel, deleteConstraint, read, edit }`. `read` and `edit` say whether the plugin may find and change the records it links. It lists lookups the plugin can't use too, so the plugin can tell what it would leave behind, such as before merging two people |
| `email.send({ to, subject, body, from, object, recordId, trackReplies })` | Queues a plain-text email. `from` picks the account by its address. Without it, the email goes from the first account set up to send. `object` and `recordId` list it on that record. `trackReplies: true` lets the plugin recognize a reply (see [Matching replies](#matching-replies)) |
| `email.matchReply({ text, from })` | The record a reply belongs to, or null. See [Matching replies](#matching-replies) |
| `http.fetch(url, { method, headers, body, connection })` | Makes a web request to an allowed host, or with `connection`, to that connection's hosts with its keys (see [Connections](#connections)). Returns `{ status, ok, headers, body, json() }`. `file` sends a file, and `download: true` brings one back (see [Files](#files)) |
| `files` | Reads and saves files. See [Files](#files) |
| `connections.get(id)` | Whether a connection is set up: `{ ready, settings, accountId, accountName }`, without its keys |
| `store.get(key)`, `store.set(key, value)` | Keeps small values between runs, up to 64 KB each and 1,000 keys. On a screen, these are the viewer's own values (see [Screens](#screens)) |
| `store.getShared(key)` | Reads a value the plugin's background code kept. Lets a screen read what `onEvent` or a schedule saved |
| `console.log`, `warn`, `error` | Write to the plugin's log |

Each function waits for its answer, so there's no need for `await`, though
`async` functions work too.

### Files

A plugin can work with files up to the size an administrator sets under
[Setup › Overview](overview.html#files), 10 MB to start with. MissionFlow holds
each file outside the plugin's memory and gives the code a small object for it:
`{ handle, filename, contentType, size, tooBig }`. It lasts until the run ends.

```ts
import { files, http } from "mission-flow"

const { file } = http.fetch("https://api.example.com/report.pdf", { download: true })
files.attach("grants__grant", grantId, file)
```

| Function | What it does | Needs |
| --- | --- | --- |
| `files.list(object, id)` | The files on a record, each `{ fileId, filename, contentType, size }` | `files.read` |
| `files.open(fileId)` | Opens one of them | `files.read` |
| `files.read(file, { offset, length, encoding })` | Up to 1 MB of its contents, as `text` (the default) or `base64` | |
| `files.create({ filename, contentType, content, encoding })` | Starts a new file with up to 1 MB | |
| `files.append(file, content, encoding)` | Adds up to 1 MB more to the end | |
| `files.attach(object, id, file)` | Saves the file on a record. Returns `{ attached, fileId }` | `files.write` |
| `files.close(file)` | Lets go of a file, to make room for another | |

Both permissions cover only records the plugin can already read or change.
Neither names an object. To send a file to a web address, pass
`http.fetch(url, { method: "POST", file })`.

A file over the size limit has `tooBig` set, and its contents are dropped.
Attaching it saves no file. It leaves a comment on the record with the file's
name and size instead, and returns `{ attached: false }`.

### Matching replies

A plugin that brings email into MissionFlow can put a reply on the record it
belongs to:

1. Send the first email with `trackReplies: true`, an `object`, and a
   `recordId`. MissionFlow adds a random code to the email's `Message-ID`
   header, and to its last line.
2. When a reply comes in, give its text to `email.matchReply`. Put the
   `In-Reply-To` and `References` headers first, then the body. Pass the
   sender's address as `from`.

It returns `{ object, recordId, senderKnown }`, or null when no code matches. It
finds only emails this plugin sent, and only records it can read.

Some mail services replace the `Message-ID`. The code in the last line is there
for that.

**A sender's address is easy to fake.** `senderKnown` says the reply claims to
come from the address you wrote to. It doesn't prove it, so don't send private
details because of it.

### Connections

A connection lets a plugin's code reach an outside service, such as a payment
processor, with keys an administrator saves. The plugin's code never sees the
keys: MissionFlow keeps them encrypted and adds them to each request itself.

```json
"connections": [{
  "id": "pay",
  "label": "Example Pay",
  "hosts": ["api.example-pay.com"],
  "auth": {"kind": "oauth2", "username": "clientId", "password": "secret",
           "tokenUrl": "https://api.example-pay.com/oauth/token"},
  "fields": [
    {"key": "clientId", "label": "Client ID", "secret": true},
    {"key": "secret", "label": "Secret", "secret": true},
    {"key": "mode", "label": "Mode", "options": ["live", "sandbox"]}
  ],
  "webhooks": true
}]
```

| Key | What it is |
| --- | --- |
| `id`, `label` | The connection's name in code, and on the screen |
| `hosts` | The only hosts requests with these keys may go to. `*.example.com` stands for every subdomain of `example.com`, but not `example.com` itself |
| `fields` | What an administrator fills in. `secret` fields are encrypted and never shown again. `options` makes a field a list to pick from. `optional` lets a field that isn't secret be left blank |
| `auth` | How MissionFlow adds the keys, below |
| `webhooks` | Gives the connection a webhook address to paste into the service's settings. See [Receiving webhooks](#receiving-webhooks) |
| `webhookId` | Optional: the header in which the service gives each call its own ID, such as `X-Request-Id` |

`auth.kind` is one of these. Each names the fields that hold the keys, and
those fields must be `secret`:

| Kind | What MissionFlow sends |
| --- | --- |
| `bearer` | `Authorization: Bearer <token>` |
| `header` | The `token` field in the header named by `header` |
| `basic` | The `username` and `password` fields as Basic sign-in |
| `oauth2` | Trades `username` and `password` at `tokenUrl` for a token, keeps it until it runs out, and sends it as Bearer. `tokenUrl` must be on one of the hosts. `scope` is what to ask for, if the service wants one. `extra` names more values to send with the sign-in, each a name and the field that holds it, such as Box's `{"box_subject_id": "enterpriseId"}` |
| `jwt` | Signs a short claim with the private key in the `key` field (RS256) and trades it at `tokenUrl` for a token, sent as Bearer. `issuer` names the field saying who is asking, such as a Google service account's email. `subject` and `audience` are optional fields for services that want them. `scope` is what to ask for |
| `sigv4` | Signs each request with AWS Signature V4: `username` is the access key ID, `password` the secret access key, `region` the field with the region, and `service` what the requests are for, such as `s3` or `ses`. It works with every S3-compatible store |
| `signin` | Nothing. The keys are only for [Sign-in](#sign-in) |

Some services put the customer's own ID in the address. Put the name of a field
in braces, and MissionFlow fills in what the administrator typed:

```json
"auth": {"kind": "oauth2", "username": "clientId", "password": "secret",
         "tokenUrl": "https://login.microsoftonline.com/{tenantId}/oauth2/v2.0/token",
         "scope": "https://graph.microsoft.com/.default"}
```

The field can't be secret or optional. It can fill in part of the path, but
never the host.

The code makes requests with `http.fetch(url, { connection: "pay", ... })`.
These go only to the connection's hosts and follow no redirects. A plugin
needs no `http` permission for them. `connections.get("pay")` tells the
code whether the connection is set up, its settings that aren't secret, and
the account it is tied to. Screens can't use connections.

**Checking keys.** The code must export `verify.<connection id>()`. When an
administrator saves keys, MissionFlow runs it with the new keys before
keeping them. It returns the account the keys belong to, as
`{ id, name }`, usually by asking the service. If it throws, nothing is
saved.

```ts
export const verify = {
  pay() {
    const me = http.fetch("https://api.example-pay.com/v1/me", { connection: "pay" }).json()
    return { id: me.merchantId, name: me.businessName }
  },
}
```

**Saving keys.** Someone with the Plugins and payments type opens the plugin's
**Connections** under **Setup › Plugins**. Saving keys needs:

- Two-step sign-in turned on, and that person's password and a code
  from their app each time.
- An email account set up to send, because everyone who holds the Plugins
  and payments type, administrators included, is emailed when keys are saved
  or removed.

A `jwt` key can be pasted as it comes, on one line or many. MissionFlow
checks it's a private key when it's saved.

An `oauth2` or `jwt` token that the service refuses before it should run out
is traded for a new one, and the request is sent once more.

If the new keys belong to a different account than before, MissionFlow says
so and asks again before saving. This stops someone quietly swapping in keys
for their own account. Removing a plugin removes its keys.

### Receiving webhooks

A webhook is another service calling MissionFlow when something happens. A
connection with `"webhooks": true` gets an address of its own, ending in a long
secret code, once its keys are saved. The code exports one function per
connection:

```ts
import { files, records } from "mission-flow"

export const webhooks = {
  intake({ headers, query, body, fields, files: sent }) {
    if (!fields.name) throw new Error("No name was sent")
    const person = records.create("person", { name: fields.name })
    for (const file of sent) files.attach("person", person.id, file)
  },
}
```

| It receives | What it is |
| --- | --- |
| `headers` | By lowercase name |
| `query` | The values after `?` in the address |
| `body` | What was sent, as text, such as JSON |
| `fields` | A form's fields, by name |
| `files` | The files sent, each with the `field` it came in. See [Files](#files) |

It runs as the plugin, and can do whatever the plugin's permissions allow.

**Calls sent twice.** Services often send a call again when they aren't sure it
arrived. MissionFlow runs each call once. With `webhookId`, it remembers a
call's ID for 7 days. Without it, a call that says exactly the same thing within
24 hours counts as a repeat.

**When something goes wrong.** If the code throws an error, the service gets a
400 with the message, and MissionFlow forgets the call so it can be sent again.
Records saved before the error stay. So check everything first, and save last.

**The address is the secret.** Anyone who has it can call it. If it leaks, open
**Connections** and click **Replace address**. The old address stops working at
once, and you paste the new one into the service's settings.

**The desktop app can't receive webhooks**, so it won't install a plugin that has
them, unless they're only for payments. If yours can do without, such as by
checking on a schedule, publish that version as a plugin of its own.

The connection used for [payments](#payments) works differently: its webhook can
only read records and name payments to check.

### Storage

A plugin can keep MissionFlow's files in a store outside the database, through one
of its connections. An administrator with the Plugins and payments type
picks it under [Setup › Overview](overview.html#where-files-are-kept) or at the
top of **Setup › Plugins**.

```json
"storage": {"connection": "drive"}
```

Its code exports these. Each gets a `key`, such as `files/<fingerprint>`, and
decides where that goes in the store. Each runs with the connection's keys,
may read records, and reaches the web only through that connection, for up
to 60 seconds:

```ts
export const storage = {
  put({ key, contentType, file }) {
    http.fetch(`https://store.example.com/${key}`, { connection: "drive", method: "PUT", file: file.handle })
    return {}
  },
  get({ key }) {
    const r = http.fetch(`https://store.example.com/${key}`, { connection: "drive", download: true })
    return r.status === 404 ? { missing: true } : { file: r.file }
  },
  delete({ key }) {
    http.fetch(`https://store.example.com/${key}`, { connection: "drive", method: "DELETE" })
    return {}
  },
}
```

`get` returns `{ missing: true }` for a file the store doesn't have, and
`delete` may too. Throw for anything else that goes wrong: the message is
shown to people and administrators, with the plugin's name.

### Payments

A plugin that takes payments on forms names its connection and the
currencies it takes:

```json
"payments": {"connection": "pay", "currencies": ["USD", "CAD"]}
```

Its code exports these. Each runs with the connection's keys, may read
records, and reaches the web only through that connection:

```ts
export const payments = {
  // Start a payment. Return the service's id and where to send the payer,
  // which must be one of the connection's hosts.
  start({ actionId, amount, currency, description, returnUrl, cancelUrl }) {
    return { externalId: "...", redirectUrl: "https://..." }
  },
  // Ask the service how the payment is. status is pending, completed,
  // failed, cancelled or refunded.
  check({ actionId, externalId, amount, currency }) {
    return { status: "completed", externalId, amount: "25.00", currency: "USD", accountId: "MERCHANT-1" }
  },
  // Give a completed payment back in full. status is refunded, or pending
  // while the service works on it.
  refund({ actionId, externalId, amount, currency }) {
    return { status: "refunded" }
  },
}

// A call to the connection's webhook address. Throw to refuse it, such as
// when its signature is wrong. Return the payments it is about.
export const webhooks = {
  pay({ headers, body }) {
    return { externalIds: [JSON.parse(body).resource.id] }
  },
}
```

`amount` is always text with two decimals, such as `"25.00"`. MissionFlow
holds the plugin to what it asked for: a `check` that reports another amount,
currency or payment, or an `accountId` other than the one its keys were
saved with, is held for an administrator, and a `start` that sends
the payer anywhere but the connection's hosts fails. Webhook headers arrive
with lowercase names. See [Taking payments](payments.html) for how this looks
to administrators.

### Sign-in

A plugin can add a way to sign in with Google Workspace or Microsoft Entra. It
needs no code:

```json
"connections": [{
  "id": "entra",
  "label": "Microsoft Entra",
  "hosts": ["login.microsoftonline.com", "graph.microsoft.com"],
  "auth": {"kind": "signin", "username": "clientId", "password": "secret"},
  "fields": [
    {"key": "tenantId", "label": "Tenant ID"},
    {"key": "clientId", "label": "Client ID"},
    {"key": "secret", "label": "Client secret", "secret": true}
  ]
}],
"signIn": {
  "connection": "entra",
  "label": "Microsoft",
  "issuer": "https://login.microsoftonline.com/{tenantId}/v2.0",
  "organization": {"claim": "tid", "field": "tenantId"}
}
```

| Key | What it is |
| --- | --- |
| `connection` | A connection with `auth` of kind `signin` |
| `label` | What the button says after "Sign in with", up to 40 characters |
| `issuer` | The provider's address. MissionFlow finds the rest from it. A field's name in braces is filled in |
| `scope` | Optional: what to ask for. It must include `openid`. Without it, `openid email profile` |
| `organization.claim` | How the provider names the person's organization: `hd` for Google, or `tid` for Microsoft Entra |
| `organization.field` | The field where the administrator types that organization. Accounts from any other are refused |

For Google, `issuer` is `https://accounts.google.com`, the claim is `hd`, and
the field holds the organization's domain, such as `example.org`. `hosts` must
list every host the provider's own settings name. For Google, those are
`accounts.google.com`, `oauth2.googleapis.com`, `www.googleapis.com`, and
`openidconnect.googleapis.com`.

The desktop app won't install a plugin with `signIn`.

MissionFlow asks for a code and trades it for a signed answer, using PKCE, a
state, and a nonce. It takes only answers signed with RS256. It knows people by
the provider's permanent ID for them.

### Screens

A screen is a page the plugin adds. Its code runs on the server, like logic,
and returns a description of the page: headings, figures, a table, dropdowns,
boxes to type in, and buttons. MissionFlow draws that with its own pieces, so
a screen looks like the rest of the app and can't run code in the browser.

![The sample plugin's screen, narrowed to one funder and a search](../images/plugins-screen.png)

The manifest lists each screen. A screen needs `logic`, since its code lives
there:

```json
"screens": [{ "id": "overview", "title": "Grants by funder", "audience": "everyone" }]
```

`audience` is who can open the screen:

- `admins` (the default): only administrators.
- `everyone`: every signed-in person. An administrator can narrow this to
  chosen profiles with **Screens** on the plugin's row under
  **Setup › Plugins**.

A screen that needs the web adds `"fetch": true`, and the plugin must also have
an `http` permission. Other screens can't make web requests.

The logic's entry file exports `screens`, with one object per screen id. Each
has a `render` function, and a function for each control that reacts:

```ts
import { records } from "mission-flow"

export const screens = {
  overview: {
    render(state, context) {
      const funder = state?.funder ?? ""
      const grants = records.find("grants__grant", {
        filters: funder ? [{ field: "funder", op: "eq", value: funder }] : [],
      })
      return [
        { type: "select", name: "funder", label: "Funder", value: funder, onChange: "pickFunder",
          options: [{ value: "", label: "All funders" } /* , ... */] },
        { type: "stats", items: [{ label: "Grants", value: grants.total }] },
      ]
    },
    pickFunder: (state, event) => ({ ...state, funder: event.value }),
  },
}
```

How it works:

1. Opening the screen runs `render(null, context)`.
2. A control with `onChange` or `onClick` names a function. When the control
   changes, the browser sends the change in the background: at once for a
   dropdown, checkbox, or date, and once typing pauses for a third of a
   second for a text box.
3. That function gets `(state, event, context)` and returns the new
   **state**: any small JSON value the screen keeps while it's open, such
   as which funder is picked. Returning nothing keeps the state as it was.
4. `render(state, context)` runs again, and MissionFlow redraws only what
   changed. What the person is typing stays put.

`event` has the control's `name` and `value`, and `values`, every named
control's value. `context.user` is the person viewing, with `id`, `name`,
`email`, and `isAdmin`.

The browser holds the state, but MissionFlow signs it, so a viewer can't
change it to fool the plugin.

A screen acts **as the viewer**, never as the plugin:

- **Records:** it uses the same kit as logic, but only what **both** the
  plugin's permissions and the viewer's profile allow. A person who can't see
  grants gets an error, not the plugin's view of them. Changes are the
  viewer's, marked "via the plugin" in the record's history.
- **Email:** it sends only from accounts the viewer's profile may use, and
  MissionFlow records the message as sent by the viewer. `object` and `recordId` must name
  a record the viewer can read.
- **Stored values:** `store.get` and `store.set` keep each viewer's values
  apart, up to 100 per person. `store.getShared` reads the plugin's shared
  values, and a screen can't change them.
- **Web requests:** only with `"fetch": true`, up to 30 every 10 minutes per
  person. The plugin's log records each one with who made it.

The pieces a screen can use:

| Type | What it shows | Its keys |
| --- | --- | --- |
| `heading` | A heading | `text`, `level` (1 to 3) |
| `text` | A paragraph | `text`, `tone` |
| `alert` | A colored box | `title`, `text`, `tone` |
| `stats` | Big figures in boxes | `items`: each `{ label, value }` |
| `table` | A table | `columns`: each `{ key, label, link }`; `rows`; `object`; `empty` |
| `kanban` | A board of cards in lanes | `name`, `field`, `lanes`: each `{ value, label }`; `columns`; `rows`; `object`; `onMove` |
| `calendar` | A day, week or month of rows | `field`, `end`; `columns`; `rows`; `object` |
| `grid` | A table of boxes to edit | `name`, `columns`: each `{ key, label, edit, inputType, options }`; `rows`; `object`; `onSave`; `errors` |
| `select` | A dropdown | `name`, `label`, `value`, `options`: each `{ value, label }`; `onChange` |
| `input` | A box to type in | `name`, `label`, `value`, `inputType` (`text`, `number`, `date`, `email`, `checkbox`, `textarea`); `onChange` |
| `button` | A button | `label`, `onClick`, `tone` |
| `link` | A link to a record or object | `text`, `object`, `id` |
| `row` | Pieces side by side | `children` |
| `card` | A box around pieces | `title`, `children` |

`tone` is `muted`, `info`, `success`, `warning`, or `danger`, and `primary`
for a button. `select` and `input` can also be `disabled`. In a `table` with
an `object`, a column marked `link` links each row to its record, using the
row's `id`.

A `kanban`, `calendar` or `grid` draws its rows the way a view's kanban,
calendar or editable grid does. Each row needs an `id`, and the first column
is the row's title:

- **Kanban:** `field` is the row key that says which lane a card is in. When
  someone drags a card, or picks a lane from its list, the `onMove` handler
  gets `event.value` as `{ id, to }`. Without `onMove`, cards can't move.
- **Calendar:** `field` is each row's start and `end` its end, if any. A
  date (`2027-03-01`) sits all day; a moment (`2027-03-01T15:00:00Z`) sits at
  its time in your organization's time zone.
- **Grid:** a column with `edit` is a box: a list when it has `options`, or
  else an `inputType` box. **Save** on a row, or **Save all changes**, calls
  `onSave` with `event.value` as `[{ id, values }]`, only the fields that
  changed. To refuse a row, return a state that the next `render` turns into
  `errors`: `{ "<id>": "why" }`. Those rows stay changed and highlighted; the
  rest count as saved.

```ts
{ type: "grid", name: "amounts", onSave: "save", errors: state?.errors ?? {},
  columns: [{ key: "name", label: "Grant" }, { key: "amount", label: "Amount", edit: true, inputType: "number" }],
  rows: grants.map((g) => ({ id: g.id, name: g.data.name, amount: g.data.amount })) }
```

A piece of an unknown type or with an unknown key stops the screen, with a
message naming the plugin, so mistakes show up while writing it.

### Endpoints

An endpoint lets another system call the plugin and get an answer. It suits a
list on your website, a check-in kiosk, or tools for an AI assistant. The
manifest lists each one, and the plugin needs `logic`:

```json
"endpoints": [
  { "id": "upcoming", "title": "Upcoming events", "access": "public" },
  { "id": "checkIn", "title": "Check someone in", "methods": ["POST"], "write": true }
]
```

| Key | What it is |
| --- | --- |
| `id` | Letters, numbers, and underscores. It ends the address: `/api/plugins/<plugin id>/<endpoint id>` |
| `title` | What administrators see, up to 60 characters |
| `access` | `token` (the default) needs an API token. `public` lets anyone call it |
| `methods` | The HTTP methods it answers, from `GET`, `POST`, `PUT`, `PATCH`, and `DELETE`. Without it, only `GET`. A public endpoint can only answer `GET` |
| `write` | `true` lets the code change records, send email, and use `store.set`. Without it, the code only reads. A public endpoint can't have it |

The logic's entry file exports `endpoints`, with one function per id:

```ts
import { records } from "mission-flow"

export const endpoints = {
  checkIn(request, context) {
    const { id } = JSON.parse(request.body)
    records.update("participation", id, { status: "attended" })
    return { body: { checkedInBy: context.user.name } }
  },
}
```

This one also needs the permission `records.write:participation`.

**`request`** has:

- `method`
- `query`: the values after `?` in the address, by name
- `headers`, by lowercase name: only `accept`, `accept-language`,
  `content-type`, `if-none-match`, `origin`, `user-agent`, and the two MCP
  headers. The code never sees the token
- `body`: the text that was sent

**`context.user`** is the token's user, with `id`, `name`, `email`, and
`isAdmin`. On a public endpoint it's null.

The function returns `{ status, headers, body }`, each one optional:

- `status` is 200 unless you set it. It can't redirect.
- `body` is text, or any other value, which goes out as JSON. Returning nothing
  answers 204, "no content".
- `headers` can set `Content-Type`, `Cache-Control`, `Content-Language`,
  `ETag`, `Last-Modified`, `Retry-After`, and the two MCP headers.
- `Content-Type` can be JSON, plain text, CSV, or a calendar. Web pages and
  scripts are refused, because this is the address people sign in at.

If the code throws an error, the caller gets a 502 that doesn't say why. The
reason goes to the plugin's log.

Who the code acts as:

- **With a token**, it acts as the token's user, like a
  [screen](#screens) does for its viewer. Changes are that user's, marked "via
  the plugin", and stored values are kept apart for each user.
- **On a public endpoint**, it acts as the plugin, and can read everything the
  plugin's permissions cover. Return only the fields you mean to publish, not
  whole records.

An endpoint can't make web requests or use a connection's keys. Being signed in
to MissionFlow in a browser doesn't count as a token. The two MCP headers are
`Mcp-Session-Id` and `Mcp-Protocol-Version`.

### Pages

A page is a public web page the plugin draws, such as a list of upcoming events.
The manifest lists each one, and the plugin needs `logic`:

```json
"pages": [
  { "id": "events", "title": "Upcoming events", "address": "/events" }
]
```

| Key | What it is |
| --- | --- |
| `id` | Letters, numbers, and underscores |
| `title` | What administrators see, up to 60 characters |
| `address` | The address it suggests, such as `/events` or `/events/spring`: lowercase letters, numbers, and hyphens. The administrator can change it |

A plugin can have up to 20 pages. The logic's entry file exports `pages`, with
one function per id. It gets the visit's `request` (its `address`, `query` and
`headers`, as for an [endpoint](#endpoints)) and runs as the plugin, only
reading, like a public endpoint. Return only what you mean to publish.

**MissionFlow's look.** Return a `title` and `parts`, and MissionFlow draws them
in your organization's name, logo and colors:

```ts
import { records } from "mission-flow"

export const pages = {
  events() {
    const found = records.find("initiative", { filters: [{ field: "status", op: "eq", value: "active" }] })
    return {
      title: "Upcoming events",
      parts: [
        { type: "heading", text: "Coming up" },
        { type: "table", columns: [{ key: "name", label: "Event" }],
          rows: found.records.map((r) => ({ name: r.data.name })) },
        { type: "form", title: "Volunteer with us", form: "/f/volunteer" },
      ],
    }
  },
}
```

| Part | Keys |
| --- | --- |
| `heading` | `text`, and `level` from 1 to 3 |
| `text` | `text`. A new line starts a new line |
| `image` | `src`, which starts with `https://` or `/`, and `alt` |
| `link` | `text` and `href`, which starts with `https://`, `http://`, `mailto:`, `tel:` or `/` |
| `card` | `title`, and `children`: more parts |
| `row` | `children`, side by side on a wide screen |
| `table` | `columns` of `{ key, label }`, and `rows` |
| `form` | `title`, `text`, and `form`: one of your [public forms](forms.html), as `/f/<slug>`. It shows a button that opens the form |

All text is shown as written: HTML in it shows as text. Add `css` to restyle
the parts, and `description` for search engines.

**Your own look.** Return `html` instead of `parts`: a
[Go template](https://pkg.go.dev/html/template) that MissionFlow fills in from
`data`. A value such as `{{.name}}` is shown as written. `{{html .bio}}` keeps
simple formatting in a value, such as bold, lists and links, and drops the rest.

```ts
return { title: "Our story", css: "h1 { color: teal }",
  html: "<h1>{{.name}}</h1><div>{{html .story}}</div>", data: { name, story } }
```

MissionFlow cleans the HTML before sending it. It drops scripts, frames,
`on…` attributes and `javascript:` links. A page with a password box is
refused, and a form may only send to the plugin's own pages and endpoints.

**Scripts.** With the `site.scripts` permission, a page can return a `script`
too. It runs on the page and can call only the plugin's endpoints and the
`http:` addresses in its permissions.

A page can also return `status` 404 or 410, for something that's gone. If the
code fails, the visitor gets an error, and the reason goes to the plugin's log.

**Why a page can't reach MissionFlow.** Every page is sent sealed off from the
rest of MissionFlow. Even when a signed-in person opens it, the page has no
access to their session, and MissionFlow refuses any request from it that
carries their sign-in. Other sites can't show the page in a frame.

### Limits

**Every run**

| What | Limit |
| --- | --- |
| Memory | 64 MB |
| What the code returns | 4 MB |
| Time for `beforeSave` | 2 seconds |
| Time for `onEvent`, a step of a screen, an endpoint, a webhook, a payment, or checking keys | 10 seconds |
| Time for a schedule | 30 seconds |
| Log | 100 lines a run, of up to 2,000 characters. MissionFlow keeps the last 500 lines for each plugin |

**Records and stored values**

| What | Limit |
| --- | --- |
| Records in one page of `records.find` | 200 |
| Stored values | 1,000 for each plugin, and 100 for each person on its screens |
| A stored value | 64 KB, under a name of up to 200 characters |

**Files**

| What | Limit |
| --- | --- |
| One file | What an administrator sets, from 1 to 25 MB. 10 MB to start with |
| Read or added in one call | 1 MB |
| Open at once in one run | 100 files, and twice the size of the largest file allowed |

**Web requests**

| What | Limit |
| --- | --- |
| An answer read as text | 1 MB |
| An answer downloaded as a file | The largest file allowed |
| Redirects followed | 3, and none with a connection's keys |
| From screens | 30 every 10 minutes for each person |

Plugins reach only public internet addresses, both when MissionFlow downloads
them and when their code makes web requests. MissionFlow refuses private, shared
(such as `100.64.0.0/10`), loopback, link-local, test, and reserved addresses. It
checks the address it actually connects to, so it also refuses a host name that
points inside the network. The install screen shows these limits beside the
permissions.

**Webhooks**

| What | Limit |
| --- | --- |
| A whole call | Twice the largest file allowed, and 1 MB more |
| The files in one call | The largest file allowed, all together. Any past that arrive as `tooBig` |
| A text body, or one form field | 1 MB. A longer body arrives as a file |
| Fields and files in one call | 100 |
| Calls running at once, across all plugins | 4. Others wait up to 2 seconds, then get a 503, "try again" |
| A payment webhook | 256 KB, naming up to 20 payments |

**Endpoints**

| What | Limit |
| --- | --- |
| A call | 256 KB sent, and 1 MB back |
| Calls to one endpoint | 60 a minute for each token, or for each internet address on a public one |
| Calls running at once, across all plugins | 4 with tokens and 4 public. Others wait up to 2 seconds, then get a 503, "try again" |
| Recent calls | The list shows the latest 50. MissionFlow keeps 500 for each plugin |

**Screens**

| What | Limit |
| --- | --- |
| State | 64 KB |
| Pieces | 2,000, nested 12 deep |
| Rows in a table | 500 |
| One piece of text | 10,000 characters |

**The repository**

| What | Limit |
| --- | --- |
| A file | 256 KB |
| A release | 200 files |
| A logic folder | 200 code files, and 2 MB |
| Downloading a release | 20 MB, and 60 seconds. MissionFlow downloads only the tagged commit, not the history |

---

Next: [Importing records](importing.html)

{% endraw %}
