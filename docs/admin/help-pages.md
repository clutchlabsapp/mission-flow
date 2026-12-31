---
layout: "doc"
title: "Help pages"
source: "docs/admin/help-pages.md"
---

[Documentation](../) › [Administrator guide](./)

# Help pages

**Help** in the left nav opens these guides inside the app, for everyone who
signs in. Administrators can change them: correct a page, add your own
procedures, and hide what your people don't need.

## Who sees which page

The User guide and the front page are for everyone. Everything else starts as
**administrators only**: installation, this Administrator guide, integrations,
and architecture. Select or deselect **Only administrators see this page** when
editing a page. It covers the pages under it too. Administrators see an
*admins* tag on those pages in the list. People whose profile holds an
[admin permission type](users-and-profiles.html#admin-permission-types) can read them too, but
not change them.

## Finding a page

The list on the left shows the top pages and opens the section you're in.
**Search help** finds pages holding every word you type, with pages that have
the words in their titles first. The **?** tips around the app link to the page
that explains more.

## Editing a page

Open a page and choose:

| Button | Does |
| --- | --- |
| **Edit** | Changes the title, the address, where the page goes, who sees it, and its words |
| **New page under this** | Starts a page beneath this one. **New top-level page** starts one at the top |
| **↑ ↓** | Moves the page up or down among the pages beside it |
| **Reset to original** | Puts a page that came with MissionFlow back to its original words |
| **Delete** | Removes the page. You must move or delete the pages under it first |

You write pages in Markdown, a way of marking up plain text, and the editor
shows how the page will look beside it: `**bold**`, `*italic*`, `## headings`,
`- lists`, tables, and links. Link to another help page by its address, such as
`[Forms](/help/admin/forms)`. MissionFlow leaves out anything that could run in
the browser, such as a script.

The buttons above the box add the marks for you. Select words and click **B**,
**I** or the link button to wrap them, or click **H**, **•** or **1.** to turn
the lines you've selected into a heading or a list. Click a button again to
take it off.

**Add picture** uploads a PNG, JPEG, GIF, or WebP picture, up to 10 MB, and puts
it where the cursor is. MissionFlow stores pictures in the database, like files
on a record.

The **address** is what links use: `/help/` and then the address. Changing it
breaks links already written to the old one.

The [audit log](audit-log.html) records every change.

## When MissionFlow is updated

Each time the server starts, it brings in the guides it came with:

- It adds pages that are new in this version, under the page they belong to.
- Pages nobody has edited take the new version's words.
- Pages you edited keep your words, and say *A newer version of this page came
  with an update*. **Reset to original** takes the new version, losing your
  changes.
- Pages you deleted stay deleted.

An update never changes where a page sits or who sees it.

---

Next: [Changing a live schema](changing-a-live-schema.html)
