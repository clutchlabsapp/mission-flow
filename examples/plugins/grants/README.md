# Grant Tracking: a sample Mission Flow plugin

A small plugin that shows the three things a plugin can hold. Copy it to start
your own.

| Part | Where | What it does |
| --- | --- | --- |
| Objects | `objects/` | Adds **Funders** and **Grants**. A grant looks up its funder |
| Logic | `logic/index.ts` | Before a grant is saved, it refuses an amount of zero or less, asks for the amount of an awarded grant, and gives an awarded grant a report deadline 90 days later. Every day, it logs the reports due in the next two weeks |
| Screen | `logic/overview.ts` | **Grants by funder**: pick a funder or status, or type to search, and the figures and table update in place |

`mission-flow-plugin.json` ties them together. It asks for no permissions,
because it only uses its own objects.

## Trying the plugin

Publish this folder as its own git repository, tag it `v1.0.0`, and install it
in **Setup › Plugins** by the repository's address. The
[plugins documentation](../../../docs/admin/plugins.md) explains every part.
