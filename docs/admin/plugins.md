---
layout: "doc"
title: "Plugins"
source: "docs/admin/plugins.md"
---

[Documentation](../) › [Administrator guide](./) › Plugins

# Plugins

A plugin is something someone else has built and published, such as Funders and
Grants for tracking grant money. You pick one from a
[list in the app](#browsing-plugins), or paste the address of its git
repository. Anyone can publish a plugin on GitHub, GitLab, Codeberg, or their
own git server, and you choose whose to trust.

A plugin can add four things:

- **Objects**, like Funders and Grants.
- **Logic**: code that checks records before they're saved, reacts when
  records change, or runs every hour or day.
- **Screens**: pages of its own, listed under **Plugins** in the side menu.
- **Endpoints**: web addresses other systems can call, such as your website or
  an AI assistant. Each stays off until you turn it on.

Its code runs on the server in a locked box and can only do what you approved
when installing it. None of it runs in anyone's browser.

MissionFlow's own repository has sample plugins in the folder
`examples/plugins`. `grants` has objects, logic, and a screen, and is the best
place to start writing one. Two more have endpoints, and each has its own
repository: [`events`](https://github.com/clutchlabsapp/mf-plugins-events)
lists upcoming events for your website, and
[`mcp`](https://github.com/clutchlabsapp/mf-plugins-mcp) gives AI assistants
tools. `examples/plugins` links to them, and `git submodule update --init`
fills in their folders.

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

**Browse plugins** under **Setup › Plugins** lists plugins MissionFlow's makers
have looked at. Click **Check what it adds** on one to see everything it
would add and do. Then click **Install**, as in step 5 below.

![Browse plugins, listing two plugins with a button to check what each adds](../images/plugin-catalog.png)

The list names one release of each plugin and its exact commit. If the
release's code has changed since it was listed, MissionFlow refuses it. A
plugin already installed shows **Installed**, or **See the update** when the
list has a newer release.

A plugin's `id` is its namespace: `grants` starts the name of everything Grant
Tracking adds, such as `grants__grant`. No two plugins on the list share one.
If a plugin you installed from somewhere else already uses an `id`, the list
says so before you try.

MissionFlow downloads the list from
[GitHub](https://github.com/clutchlabsapp/mission-flow-plugins) once a day, in
the background, and shows the copy it kept. **Download again** gets it now. To use another list, or none, set
[`PLUGIN_CATALOG_URL`](../install/configuration.html).

A plugin on the list still runs its own code, so read what it asks to do. To
add yours, follow the steps in that repository.

## Installing a plugin

To install a plugin that isn't on the list:

1. Paste the repository address, such as `github.com/owner/repository`. Only
   `https` addresses work.
2. For a private repository, add an **access token** that can read it. Mission
   Flow uses the token for this install and doesn't save it.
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

Someone can move a tag to different code after you looked at it. So Mission
Flow records the exact commit you were shown, and installs only that commit. If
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

To change the list later, click **Deleting** on the plugin's row in
**Setup › Plugins**, select or deselect objects, and click **Save**. That's also
where you add a custom object you've just made. The change takes effect right
away. If you run several copies of the MissionFlow server, the others follow
within 10 seconds.

Your choices stay when you update the plugin. They end when you remove it. If an
update asks to delete records for the first time, you see the same red box, and
the button says **Update and allow deleting**.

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
  which you see before installing:

| Permission | What it lets the plugin do |
| --- | --- |
| `records.read:person` | Read People records (any object's API name can follow the colon) |
| `records.write:person` | Read, create, and change People records. It can't delete them |
| `records.delete` | Read, change, and delete records in the objects you select, and no others. See [Letting a plugin delete records](#letting-a-plugin-delete-records) |
| `email.send` | Send email from your [email accounts](email.html) |
| `http:api.example.com` | Make web requests to that one address, over https. It can never reach addresses inside your own network |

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
**Oversight** can read their code, logs, and connection status. The [audit log](audit-log.html) records each one, with the repository
and commit.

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
| `schedules` | Functions under the exported `schedules` that run every `hour` or every `day` |

To delete records outside the plugin's own objects, ask for `records.delete`. It
names no object, because the administrator selects them, and may select none or
change them at any time. So call `records.deletable()` to see what you can use.
A MissionFlow older than this permission refuses the plugin, so set
`minMissionFlowVersion` too.

Each object in `beforeSave` must be the plugin's own, or have a
`records.write` permission. Each in `events` must be its own, or have
`records.read` or `records.write`.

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

**`schedules`** functions take nothing. An hourly schedule first runs an hour
after the plugin is installed. A daily one runs at 02:00 in the
organization's time zone. Each schedule is listed in
[Setup › Scheduled jobs](scheduled-jobs.html), where an admin can pause it,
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
| `email.send({ to, subject, body, from, object, recordId })` | Queues a plain-text email. `from` picks the account by its address. Without it, the email goes from the first account set up to send. `object` and `recordId` list it on that record |
| `http.fetch(url, { method, headers, body, connection })` | Makes a web request to an allowed host, or with `connection`, to that connection's hosts with its keys (see [Connections](#connections)). Returns `{ status, ok, headers, body, json() }` |
| `connections.get(id)` | Whether a connection is set up: `{ ready, settings, accountId, accountName }`, without its keys |
| `store.get(key)`, `store.set(key, value)` | Keeps small values between runs, up to 64 KB each and 1,000 keys. On a screen, these are the viewer's own values (see [Screens](#screens)) |
| `store.getShared(key)` | Reads a value the plugin's background code kept. Lets a screen read what `onEvent` or a schedule saved |
| `console.log`, `warn`, `error` | Write to the plugin's log |

Each function waits for its answer, so there's no need for `await`, though
`async` functions work too.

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
| `hosts` | The only hosts requests with these keys may go to |
| `fields` | What an administrator fills in. `secret` fields are encrypted and never shown again. `options` makes a field a list to pick from. `optional` lets a field that isn't secret be left blank |
| `auth` | How MissionFlow adds the keys, below |
| `webhooks` | Gives the connection a webhook address to paste into the service's settings |

`auth.kind` is one of these. Each names the fields that hold the keys, and
those fields must be `secret`:

| Kind | What MissionFlow sends |
| --- | --- |
| `bearer` | `Authorization: Bearer <token>` |
| `header` | The `token` field in the header named by `header` |
| `basic` | The `username` and `password` fields as Basic sign-in |
| `oauth2` | Trades `username` and `password` at `tokenUrl` for a token, keeps it until it runs out, and sends it as Bearer. `tokenUrl` must be on one of the hosts |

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

**Saving keys.** Someone with the Plugins and payments type opens the plugin's **Connections** under
Setup › Plugins. Saving keys needs:

- Two-step sign-in turned on, and that person's password and a code
  from their app each time.
- An email account set up to send, because everyone who holds the Plugins
  and payments type, administrators included, is emailed when keys are saved or removed.

If the new keys belong to a different account than before, MissionFlow says
so and asks again before saving. This stops someone quietly swapping in keys
for their own account. Removing a plugin removes its keys.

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

### Limits

- Each file can be up to 256 KB, and a release can list up to 200 files. A
  logic folder can hold up to 200 code files and 2 MB.
- Fetching a release can take up to 60 seconds, and a release can download up
  to 20 MB.
- Plugins reach only public internet addresses, both when MissionFlow
  downloads them and when their code makes web requests. MissionFlow refuses
  private, shared (such as `100.64.0.0/10`), loopback, link-local, test, and
  reserved addresses. It checks the address it actually connects to, so it
  also refuses a host name that points inside the network. The install screen
  shows these limits beside the permissions.
- MissionFlow downloads only the tagged commit, not the history.
- Each run has a memory limit of 64 MB, and a time limit: 2 seconds for
  `beforeSave`, 10 for `onEvent` and for each step of a screen, and 30 for a
  schedule.
- A screen's state can be up to 64 KB. A screen can have up to 2,000 pieces,
  nested 12 deep, with up to 500 rows in a table.
- A web request can bring back up to 1 MB.
- An endpoint has 10 seconds to answer. A call can send up to 256 KB and get
  back up to 1 MB. Each token, or each internet address on a public endpoint,
  can call one endpoint 60 times a minute.
- Up to 4 calls with tokens and 4 public calls run at once, across all plugins.
  Others wait up to 2 seconds, then get a 503, "try again".
- The list of recent calls shows the latest 50. MissionFlow keeps 500 for each
  plugin.

---

Next: [Importing records](importing.html)
