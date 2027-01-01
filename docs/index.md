---
layout: "doc"
title: "MissionFlow documentation"
source: "docs/README.md"
---

# MissionFlow documentation

## [Installation](install/)

Getting a server running, from prerequisites to production hardening.

| | |
| --- | --- |
| [Prerequisites](install/prerequisites.html) | What has to be on the machine first |
| [Quickstart](install/quickstart.html) | 6 steps to a working system |
| [Running in containers](install/containers.html) | Database, API and web app from one compose file |
| [The desktop app](install/desktop.html) | One office on one computer, installed like any program |
| [What gets installed](install/what-gets-installed.html) | The pieces, the ports, the tables |
| [Configuration](install/configuration.html) | Environment variables, your own Postgres, tests |
| [Going to production](install/production.html) | What to change before real users |
| [Troubleshooting](install/troubleshooting.html) | Failures people actually hit |

## [User guide](guide/)

Day-to-day work, one task per section.

| | |
| --- | --- |
| [Getting started](guide/getting-started.html) | Signing in and finding your way around |
| [People and groups](guide/people-and-groups.html) | Adding people, families and organizations |
| [Money](guide/money.html) | Pledges, gifts and payments |
| [Activity](guide/activity.html) | Interactions and tasks |
| [Initiatives](guide/initiatives.html) | Appeals, events and who took part |
| [Finding and summarizing](guide/finding-and-summarizing.html) | Search, views, totals, CSV export |
| [Files on a record](guide/files.html) | Attachments, sharing and storage |
| [Dashboards](guide/dashboards.html) | Tiles, charts and gauges built from views |
| [When something goes wrong](guide/when-something-goes-wrong.html) | Error messages and missing records |

## [Administrator guide](admin/)

Shaping the system: objects, fields, rules, layouts and access.

| | |
| --- | --- |
| [Setup overview](admin/overview.html) | Shortcuts, counts, and what takes up space |
| [The starter schema](admin/starter-schema.html) | What ships, and why it's shaped that way |
| [Objects](admin/objects.html) | Creating objects and their properties |
| [Fields](admin/fields.html) | The 18 field types, roll-ups, indexing, history and encryption |
| [Relationships](admin/relationships.html) | Lookups and delete behavior |
| [Formulas](admin/formulas.html) | The expression language, with every function and examples |
| [Validation rules](admin/validation-rules.html) | Blocking bad saves |
| [Page layouts](admin/layouts.html) | Arranging detail pages and list views |
| [Permissions](admin/permissions.html) | Object, field and record-level access |
| [User groups and access rules](admin/access-rules.html) | Sharing private records with sets of users |
| [Field history](admin/field-history.html) | What changed, who changed it, and what is tracked |
| [Audit log](admin/audit-log.html) | Schema, permission, sign-in and export events |
| [Users and profiles](admin/users-and-profiles.html) | Who can sign in, and what they can do |
| [Views](admin/views.html) | List screens and reports, over records or a form's entries |
| [Home pages](admin/home-pages.html) | The first screen after signing in, for each profile |
| [Sidebars](admin/sidebars.html) | The links down the left, for each profile |
| [Forms](admin/forms.html) | Public pages, forms on your own site, and working through their entries |
| [Email](admin/email.html) | Sending through your own email accounts, and the send log |
| [Scheduled jobs](admin/scheduled-jobs.html) | Background work, and the organization's time zone |
| [Support details](admin/support-details.html) | What to copy when you ask for help |
| [Taking payments](admin/payments.html) | Payments on forms through PayPal, Square or another payment plugin |
| [Plugins](admin/plugins.html) | Adding what others have built, and writing your own |
| [Importing records](admin/importing.html) | Loading a spreadsheet saved as CSV |
| [Recycle bin](admin/recycle-bin.html) | Restoring deleted records, and erasing them for good |
| [Help pages](admin/help-pages.html) | These guides in the app, and editing them |
| [Changing a live schema](admin/changing-a-live-schema.html) | What's refused, and why |
| [Branding](admin/branding.html) | Name, logo, colors, light and dark |
| [Languages](admin/languages.html) | Offering the app in other languages, and writing their words |
| [Naming rules](admin/naming.html) | Reserved words |

## [Integrations](integrations/)

Connecting MissionFlow to other systems.

| | |
| --- | --- |
| [The event feed](integrations/events.html) | Polling record changes by cursor |
| [API tokens](integrations/api-tokens.html) | Credentials for integrations |
| [Plugin endpoints](admin/plugins.html#turning-on-a-plugins-endpoints) | Web addresses a plugin adds for other systems to call |

## [Development](development/architecture.html)

| | |
| --- | --- |
| [Architecture](development/architecture.html) | How the metadata engine works inside |
| [Reading the code](development/reading-the-code.html) | A map of the code for developers |
| [Why MissionFlow is built this way](development/history.html) | The main design choices and the reasons for them |

---

## About these guides

We wrote each guide in a different shape, on purpose.

**Installation** is a runbook: one supported path, a check after every step,
and branching kept out of the main line. **The administrator guide** is
reference tables paired with short explanations of consequences, because admins
arrive with a specific question and their mistakes affect everyone. **The user
guide** is one self-contained task per section, because nobody reads a CRM
(customer relationship management) manual front to back. They search it in the
middle of a task.

### Screenshots

Every image in `docs/images` comes from one script, so they can be retaken
whenever the screens change:

```bash
make docs-screenshots                         # all of them
make docs-screenshots SHOTS="home view-builder"  # just these
```

It builds the app, runs it against a throwaway database filled with the sample
organization the guides use (the Chen family, Bright Futures Foundation, and the
Spring Gala) and photographs each screen. Your own data is never touched. The
first time, install the browser it drives: `cd web && npx playwright install
chromium`. To change what an image shows, edit
[`web/scripts/docs-screenshots.mjs`](https://github.com/clutchlabsapp/mission-flow/blob/main/web/scripts/docs-screenshots.mjs).

Screenshots show the nine objects a new install ships with: Person, Group,
Membership, Relationship, Initiative, Participation, Transaction, Interaction
and Task. If
your administrator has renamed or added objects, your screens show different
labels, but the steps are the same.

---

MissionFlow is free software under the [GNU Affero General Public License,
version 3](/license/). You may use, modify and redistribute it, including
commercially; if you run a modified version as a service, its users are
entitled to your source.
