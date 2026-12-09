[Documentation](../README.md) › [Administrator Guide](README.md) › Plugins

# Plugins

A plugin is a set of objects someone else has built and published, such as
Funders and Grants for tracking grant money. You install it by pasting the
address of its git repository. There is no central store: anyone can publish a
plugin on GitHub, GitLab, Codeberg or their own git server, and you choose whose
to trust.

This first version installs **objects only**. A plugin cannot run code, change
your own objects, or read your records. Plugins with logic or their own screens
are planned, and Mission Flow refuses them for now.

**Setup → Plugins** installs and removes them.

![Checking what a plugin adds before installing it](../images/plugins-preview.png)

## Installing a plugin

1. Paste the repository address, such as `github.com/owner/repository`. Only
   `https` addresses work.
2. For a private repository, add an **access token** that can read it. The
   token is used for this install and is not saved.
3. Select **Find releases** and pick a release. A release is a tag such as
   `v1.2.0`; the newest is selected.
4. Select **Check what it adds**. You see the plugin's name, author, the exact
   commit, and every object it would add.
5. Select **Install**.

Nothing changes until step 5. Mission Flow checks the whole release first. If
any object is wrong, or its name is already taken, nothing is installed.

The new objects appear in the navigation and the **Object Manager**, like your
own. You can add fields, change layouts and set permissions on them.

### Pinned to one commit

A tag can be moved to different code after you looked at it. So Mission Flow
records the exact commit you were shown, and installs only that commit. If the
tag moved in between, the install stops and asks you to check again.

Later changes in the repository never reach you on their own. You get them only
by installing again.

### Names

Every object a plugin adds starts with the plugin's id and two underscores, such
as `grants__grant`. Two plugins, or a plugin and your own objects, can never
claim the same name. For the same reason, your own objects cannot have two
underscores together in their API names.

## Removing a plugin

**Remove** asks how:

- **Hide it.** The plugin's objects are hidden and their records kept, just as
  when you [delete an object](objects.md) in the Object Manager. **Install
  again** brings the objects back with their records. Only the repository the
  plugin first came from can install it again.
- **Delete it.** The plugin's objects and every record in them are deleted for
  good, with their files, comments, history and the list views and dashboard
  tiles built on them. Mission Flow forgets the plugin, so any repository can
  install it fresh. You type the plugin's id to confirm. This cannot be undone.

A hidden plugin can be deleted later with **Delete**.

If one of your own objects looks up a plugin's object, the plugin cannot be
removed or deleted. Remove that lookup field first.

## Trust

Install plugins only from people you trust. Today a plugin can only add objects,
so the risk is small: it cannot run code or see your data. That changes when
plugins can run logic, and those will list what they need, such as reading
People, for you to approve.

Only administrators can install, remove and delete plugins. Each is written to the
[audit log](audit-log.md), with the repository and commit.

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
| `id` | 2–20 lowercase letters and numbers, starting with a letter. It starts the name of every object, and cannot change later |
| `name` | What administrators see, up to 80 characters |
| `version` | Like `1.2.0`. It must match the release's tag |
| `description`, `author`, `homepage` | Optional, shown before installing |
| `minMissionFlowVersion` | Optional: the oldest Mission Flow it works with, such as `0.1.0`. An older Mission Flow refuses to install it |
| `setup.objects` | The object files, as paths in the repository |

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

- Every `apiName` must start with the plugin's id and `__`.
- An object can look up the plugin's other objects, listed in any order. It can
  also look up objects most installs have, such as `person`; where one is
  missing, the install stops and says so. It cannot look up another plugin's
  objects.
- The [fields](fields.md) page lists every field type.

To publish a release, commit the files and add a tag that matches the version:

```sh
git tag v1.0.0
git push origin v1.0.0
```

### Limits

- Each file can be up to 256 KB, and a release can list up to 200 files.
- Fetching a release has 60 seconds.
- Mission Flow downloads only the tagged commit, not the history.

---

Next: [Importing records](importing.md)
