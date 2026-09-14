[Documentation](../README.md) › [User Guide](README.md)

# Files on a record

Any record can carry files — a signed agreement on a transaction, a photo on a
person, a grant report on an initiative. They live in the **Files** card at the
bottom of the record's page.

![Files attached to a record](../images/record-files.png)

## Adding one

Select **Choose Files**, or drag files onto the box. Several at once is fine.

Each file can be up to **10 MB**. Anything larger is refused with a message
naming it, before it is sent.

You need permission to edit the record to add or remove files. Anyone who can
*see* the record can open what is attached to it.

## Opening one

Select the name. An image opens in place, over the record:

![An image open in the file viewer](../images/file-viewer.png)

The arrows — or the left and right arrow keys — move between the images on the
record, **Esc** closes it, and selecting the picture swaps between fitting the
window and full size, which is what a scan of a receipt usually needs.
**Download** saves a copy.

PDFs, Word documents, spreadsheets and presentations open the same way, in the
same overlay:

![A Word document open in the file viewer](../images/file-viewer-document.png)

Spreadsheets keep their sheet tabs, presentations show their slides in order,
and a document the app cannot make sense of says so and offers the download
instead of sitting blank. Nothing is converted and nothing leaves your server —
the file is drawn in your browser from the bytes it already fetched.

Anything else — a zip, a text file, a photograph in a format your browser does
not know — downloads as before. Images also show a thumbnail in the list, which
makes a page of photographs much easier to scan.

## Removing one

**Remove** takes the file off this record. What happens to the file itself
depends on whether anything else uses it:

- Attached nowhere else — the file is deleted outright.
- Attached elsewhere — it stays, and only this record's link to it goes.

The list says which case you're in before you confirm, and a file attached in
more than one place carries a note saying so.

## The same file in two places

Attach the same document to twenty records and it is stored **once**. Mission
Flow recognises files by their content, not their name, so a second upload of
identical bytes costs nothing — even if someone renamed it in between.

That has one consequence worth knowing: because the file is shared, whoever can
see *any* record it is attached to can open it. Attaching a confidential
document to a widely visible record makes it widely visible.

## Where files live

Inside the database, alongside your records — not in a folder on a server
somewhere. They are included in your backups automatically, and there is no
second thing to install or configure. Deleting a record takes its files with it,
unless another record shares them.

---

Next: [Dashboards](dashboards.md)
