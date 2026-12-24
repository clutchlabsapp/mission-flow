---
layout: "doc"
title: "Files on a record"
source: "docs/guide/files.md"
---

[Documentation](../) › [User guide](./)

# Files on a record

Any record can carry files, such as a signed agreement on a transaction, a
photo on a person, or a grant report on an initiative. They live in the
**Files** card at the bottom of the record's page.

![Files attached to a record](../images/record-files.png)

## Add a file

Click **Choose Files**, or drag files onto the box. You can add several at
once.

Each file can be up to **10 MB** (megabytes), unless your administrator has
[set another size](../admin/overview.html#files). MissionFlow refuses anything
larger before sending it, with a message naming the file.

You need permission to edit the record to add or remove files. Anyone who can
*see* the record can open what is attached to it.

## Open a file

Click the name. An image opens in place, over the record:

![An image open in the file viewer](../images/file-viewer.png)

The arrows on screen, or the left and right arrow keys, move between the images
on the record. **Esc** closes the viewer. Selecting the picture swaps between
fitting the window and full size, which is what a scan of a receipt usually
needs. **Download** saves a copy.

PDFs, Word documents, spreadsheets, and presentations open the same way, in the
same overlay:

![A Word document open in the file viewer](../images/file-viewer-document.png)

Spreadsheets keep their sheet tabs, and presentations show their slides in
order. If the app can't make sense of a document, it says so and offers the
download instead of showing a blank page. Nothing is converted and nothing
leaves your server. Your browser draws the file from what it already
downloaded.

Anything else downloads, such as a zip file, a text file, or a photograph in a
format your browser doesn't know. Images also show a thumbnail in the list, so
you can scan a page of photographs by eye.

## Remove a file

**Remove** takes the file off this record. What happens to the file itself
depends on whether anything else uses it:

- If it's attached nowhere else, MissionFlow deletes the file.
- If it's attached elsewhere, the file stays, and only this record's link to it
  goes.

The list says which case you're in before you confirm, and a file attached in
more than one place carries a note saying so.

## Attach the same file in two places

Attach the same document to 20 records and MissionFlow stores it **once**. It
recognizes files by their content, not their name, so uploading the same file
again takes no extra space, even if someone renamed it in between.

Because the file is shared, whoever can see *any* record it's attached to can
open it. So attaching a confidential document to a widely visible record makes
it widely visible.

## Where your files are stored

MissionFlow keeps files inside the database, alongside your records, not in a
folder on a server somewhere. Your backups include them, and there's no second
thing to install or set up. Deleting a record takes its files with it, unless
another record shares them.

---

Next: [Dashboards](dashboards.html)
