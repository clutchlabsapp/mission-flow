[Documentation](../README.md) › [Administrator Guide](README.md)

# Help pages

**Help** in the left nav opens these guides inside the app, for everyone who
signs in. Administrators can change them: correct a page, add your own
procedures, and hide what your people do not need.

## Who sees what

The User Guide and the front page are for everyone. Everything else —
installation, this Administrator Guide, integrations, architecture — starts as
**administrators only**. Tick or untick **Only administrators see this page**
when editing a page; it covers the pages under it too. Administrators see an
*admins* tag on those pages in the list.

## Finding a page

The list on the left shows the top pages and opens the branch you are in.
**Search help** finds pages holding every word you type, those with the words
in their titles first. The **?** tips around the app link to the page that
explains more.

## Editing

Open a page and choose:

| Button | Does |
| --- | --- |
| **Edit** | Changes the title, the address, where the page goes, who sees it, and its words |
| **New page under this** | Starts a page beneath this one; **New top-level page** starts one at the top |
| **↑ ↓** | Moves the page up or down among the pages beside it |
| **Reset to original** | Puts a page that came with Mission Flow back to its original words |
| **Delete** | Removes the page; a page with pages under it has to lose them first |

Pages are written in markdown, shown beside the words as the page will look:
`**bold**`, `*italic*`, `## headings`, `- lists`, tables and links. Link to
another help page by its address, such as `[Forms](/help/admin/forms)`.
Anything that could run in the browser, such as a script, is left out.

**Add picture** uploads a PNG, JPEG, GIF or WebP picture, up to 10 MB, and puts
it where the cursor is. Pictures are stored in the database like files on a
record.

The **address** is what links use: `/help/` and then the address. Changing it
breaks links already written to the old one.

Every change is recorded in the [audit log](audit-log.md).

## When Mission Flow is updated

Each start of the server brings in the guides it came with:

- pages new in this version are added, under the page they belong to,
- pages nobody has edited take the new version's words,
- pages you edited keep your words, and say *A newer version of this page came
  with an update*. **Reset to original** takes the new version, losing your
  changes,
- pages you deleted stay deleted.

Where a page sits and who sees it are never changed by an update.

---

Next: [Changing a live schema](changing-a-live-schema.md)
