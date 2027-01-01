---
layout: "doc"
title: "Administrator guide"
source: "docs/admin/README.md"
---

[Documentation](../) › Administrator guide

# Administrator guide

Reference for the people who set the system up. You edit everything here under
**Setup** in the left nav. Administrators see all of it. Other people see the parts
their profile's [admin permission types](users-and-profiles.html#admin-permission-types)
open.

Changes take effect on the next page load. There's no migration to run, no
restart, and no deploy. An object definition is a row in the database, and
saving it is all it takes.

| Page | What's in it |
| --- | --- |
| [Setup overview](overview.html) | The first page of Setup: shortcuts, counts, and what takes up the database's space |
| [The starter schema](starter-schema.html) | The nine objects a new install ships with, and the reasoning behind them |
| [Objects](objects.html) | Creating objects: labels, name field, sharing model, and navigation |
| [Fields](fields.html) | All 18 types, with what each accepts and enforces, roll-ups, and encrypting a field |
| [Relationships](relationships.html) | Lookups, and what a delete does to the records below it |
| [Formulas](formulas.html) | Operators, every function with examples, context variables, and calculated fields |
| [Validation rules](validation-rules.html) | Conditions that block a save, and how to write them |
| [Page layouts](layouts.html) | Sections, field placement, list columns, and related lists |
| [Permissions](permissions.html) | Object, field, and record-ownership access |
| [Users and profiles](users-and-profiles.html) | Accounts, profiles, admin permission types, and ownership |
| [User groups and access rules](access-rules.html) | Sets of users, and sharing a private object's records with them |
| [Views](views.html) | List screens and reports in one: filters, totals, summaries, form entries, and who sees them |
| [Home pages](home-pages.html) | The first screen after signing in: layouts, what goes on them, and a page for each profile |
| [Sidebars](sidebars.html) | The links down the left: sections, order, and what's hidden, shared by several profiles |
| [Field history](field-history.html) | What changed on a record, and choosing what to track |
| [Audit log](audit-log.html) | Schema, permission, sign-in, and export events |
| [Forms](forms.html) | Pages anyone can fill in, on their own or on your site, and the entries they collect |
| [Email](email.html) | Accounts to send from, setting up each provider, getting mail delivered, and the send log |
| [Scheduled jobs](scheduled-jobs.html) | Background work such as sending email, when it runs, and the organization's time zone |
| [Support details](support-details.html) | A summary of your MissionFlow to paste when you ask for help |
| [Taking payments](payments.html) | Asking people to pay on a form, through a payment plugin, and refunds |
| [Plugins](plugins.html) | Installing objects others publish in git repositories, removing them, and writing your own |
| [Importing records](importing.html) | Loading a CSV into an object: mapping, matching, and checking first |
| [Recycle bin](recycle-bin.html) | Restoring deleted records, and erasing them for good |
| [Help pages](help-pages.html) | These guides in the app: who sees them, editing, and updates |
| [Changing a live schema](changing-a-live-schema.html) | What's refused on an object that holds data, and why |
| [Branding](branding.html) | The app's name, logo, colors, and the light and dark themes |
| [Languages](languages.html) | Reading the app in other languages, adding one, and writing its words |
| [Naming rules](naming.html) | Words the product reserves |

## Where to start

If you're setting up for the first time, read
[The starter schema](starter-schema.html), then [Permissions](permissions.html) and
[Users and profiles](users-and-profiles.html) so people can sign in with the right
access. Extend the schema after that.

MissionFlow keeps two permanent records that are worth knowing about before an
auditor asks: [field history](field-history.html) for changes to record data, and
the [audit log](audit-log.html) for everything administrators do.

Before changing an object that already holds records, read
[Changing a live schema](changing-a-live-schema.html). MissionFlow refuses a few
changes outright to protect data, and knowing which ones saves a wasted
afternoon.

---

Next: [Setup overview](overview.html)
