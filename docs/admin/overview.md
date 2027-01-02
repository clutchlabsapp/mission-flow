---
layout: "doc"
title: "Setup overview"
source: "docs/admin/overview.md"
---

[Documentation](../) › [Administrator guide](./)

# Setup overview

**Setup › Overview** is the first page of Setup. It shows what the system
holds, what takes up the database's space, and the last few changes to how
it's set up. Every admin can open it. Changing what it shows, such as the
largest file size, still needs the admin type for that part.

![The Setup overview with shortcuts, counts, space by table and by record type, and recent changes](../images/admin-overview.png)

## Shortcuts

The buttons at the top start the things administrators make most:
**New object**, **New user**, **New home page**, **New sidebar**, and
**New form**. Each opens the usual screen, ready to fill in.

## Counts

- **Users:** people who can sign in, how many are active, and how many are
  administrators. Plugins' own users aren't counted.
- **Records:** records outside the [recycle bin](recycle-bin.html), and how
  many record types there are.
- **Files:** files uploaded to records and help pages, and their total size.
  MissionFlow stores and counts a file uploaded more than once only once.
- **Database size:** the whole database, and how much of it is files.
- **Plugins:** plugins installed, and how many are switched on.

## Forgotten passwords

Whether people can [reset a forgotten password](users-and-profiles.html#forgotten-passwords)
by email. If they can't yet, it lists what to set up.

On a server it also shows the address that links in those emails open.
MissionFlow saves it the first time an administrator signs in at a real address,
not `localhost`, and never changes it by itself. If you open MissionFlow at
another address, the overview asks whether to switch. Select **Use this address**
only if MissionFlow has moved for everyone. Otherwise the links could open
somewhere other people can't reach.

## Files

**Largest file, in MB** is the biggest file people can add to a record, from 1
to 25 MB. It's 10 MB until you change it. Type a number and click **Save**.

It covers files that [plugins](plugins.html#files) download, receive, or save too.
Files already saved stay, even if they're bigger than a new limit. Bigger files
make the database and its backups bigger. If you run a server behind a reverse
proxy, check that it
[lets them through](../install/containers.html#putting-a-reverse-proxy-in-front).

### Where files are kept

Files are kept in the database until you install a plugin that
stores files, such as one for SharePoint, Google Drive or an S3 bucket. Then
**Keep files in** lets you pick it, here or at the top of **Setup › Plugins**. Changing it takes the Plugins and payments [admin type](users-and-profiles.html#admin-permission-types), since it hands every file to a plugin; others see it without being able to change it. The plugin must be turned on with
its keys saved under [Setup › Plugins](plugins.html#connections) first.

- **Encrypt files before they leave** scrambles each file with your
  `ENCRYPTION_KEY` before it's sent, so the store only ever holds files it
  can't read. It shows only when `ENCRYPTION_KEY` is set. If the key is lost,
  so are the files.
- Files already saved move to the new place a few at a time, through the
  **Move files** [scheduled job](scheduled-jobs.html). The count under the
  setting says how many are left. Picking **Database** again moves them back.
- Everything is kept in one place: records' files, help page pictures and
  email attachments.
- Turning **Encrypt files before they leave** on or off saves every file
  already in the store again, the same way, through the same job.
- Every file that comes back from a store is checked against its fingerprint,
  so a changed file is never given out.

If the store stops working, new files can't be added until it works again.
A warning shows here, and everyone who can manage plugins gets one email. A
plugin that holds files can't be turned off or removed until its files are
moved somewhere else.

## Roll-ups

This card appears only while there's something to show. It lists
[roll-ups](fields.html#roll-ups) being worked out for every record after one was
added or changed, with how many records are done. It also lists records that
kept their old value because their validation rules refused the new one, each
linked to the record.

## Space by table

How much of the database each table takes, its indexes included. MissionFlow
stores files inside the database, in the `files` table, so that table is
usually the largest. The overview lists the 7 largest tables and adds up the
rest in one row.

On SQLite, deleting data doesn't shrink the database file: the space is kept
for new data to reuse. The overview says how much of the size is that unused
space.

## Space by record type

Each record type's records, the space their own data takes, and the files on
them. A file on several records counts once, against the record it was put on
first. Records in the recycle bin don't count. A type marked *(hidden)* belongs
to an object that's no longer in use, such as one from a removed plugin, whose
records MissionFlow has kept.

## Recent setup changes

The last 5 changes to how the app is set up: objects, layouts, users,
profiles, forms, home pages, sidebars, help pages, API tokens, email accounts,
and plugins. Sign-ins and record changes aren't included. **Audit log** opens
the [whole log](audit-log.html).

---

Next: [The starter schema](starter-schema.html)
