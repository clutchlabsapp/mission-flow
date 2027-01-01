---
layout: page
title: Plugins on offer
permalink: /plugins/
description: Every plugin the catalog offers, with what each one is for, who made it, and where its code lives.
body_class: page plugins
---

A plugin is code someone else has built and published, such as Grant Tracking,
which adds Funders and Grants. This page lists every plugin in the catalog: the
list of plugins whose code we've read, kept in
[mission-flow-plugins](https://github.com/clutchlabsapp/mission-flow-plugins).
It's the same list the app shows under **Setup › Plugins › Browse plugins**.

Each plugin's name links to its repository, so you can read what it does before
you install it. The version links to the exact commit (the saved version of its
code) that the catalog lists for it. MissionFlow refuses a plugin whose code has
changed since we read it, so what you install is what was checked.

The app downloads the catalog once a day and keeps its own copy, so the app and
this page can be a day behind it. This page always lists every plugin. In the
app, a plugin you've installed leaves **Browse plugins** and moves to the list
of installed plugins, which also shows any update.

See [Plugins](/docs/admin/plugins.html) for what a plugin can add, how to
install one, and what to check first.

<!-- build_plugins.py writes everything below this line. -->

## Plugins you can install

| Plugin | What it does | Category | Author | Version | Needs MissionFlow |
| --- | --- | --- | --- | --- | --- |
| [Upcoming Events](https://github.com/clutchlabsapp/mf-plugins-events) | A sample MissionFlow plugin that lists your upcoming events for your website. Anyone can call it, with no token. | Events | MissionFlow | [1.0.0](https://github.com/clutchlabsapp/mf-plugins-events/commit/486578daa7f94df7d7a387daed7bae0c7510cf7f) | v2026.12.21 |
| [AI Assistant Tools](https://github.com/clutchlabsapp/mf-plugins-mcp) | Lets an AI assistant look things up in MissionFlow over MCP, and add tasks and notes if you allow it. | Integrations | MissionFlow | [2.0.0](https://github.com/clutchlabsapp/mf-plugins-mcp/commit/c1f58ad0cb46e0f57980cb154725a11944f3b57a) | v2026.12.30 |
| [Grant Tracking](https://github.com/clutchlabsapp/mf-plugins-grants) | Funders, the grants they make, and a page to see each funder's grants at a glance. | Fundraising | MissionFlow | [1.1.1](https://github.com/clutchlabsapp/mf-plugins-grants/commit/3804b37ca53023673f98c0374fa5ea5d76b673c9) | v2026.12.25 |
| [Public Tracker](https://github.com/clutchlabsapp/mf-plugins-public-tracker) | Web pages that show your community the work under way, generates a page you add to your own site. | Integrations | Clutch Labs | [1.1.0](https://github.com/clutchlabsapp/mf-plugins-public-tracker/commit/981d35fd2b05584e98e47006d7d670981893c4ae) | v2026.12.28 |
| [Automation Rules](https://github.com/clutchlabsapp/mf-plugins-automation-rules) | Rules that create a record, update a record or send an email when a record is added or changed. | Integrations | MissionFlow | [1.0.0](https://github.com/clutchlabsapp/mf-plugins-automation-rules/commit/ba89da62b7ccb563034d4a6354c5a18bc7e49be6) | v2026.12.26 |
| [Mailchimp Sync](https://github.com/clutchlabsapp/mf-plugins-mailchimp) | Keeps one Mailchimp tag per Initiative in step with its members, and ticks "Do Not Contact" when Mailchimp has dropped someone. | Integrations | MissionFlow | [1.0.0](https://github.com/clutchlabsapp/mf-plugins-mailchimp/commit/9e2abbc0e00b6d61b11cb0d80d6d31c5eefe4ac8) | v2026.12.30 |

The catalog lists 6 plugins, in the order the app shows them.

To add your own, follow the steps in [the catalog's README](https://github.com/clutchlabsapp/mission-flow-plugins/blob/main/README.md) and open a pull request. We read each plugin's code before adding it to the catalog.
