---
layout: "doc"
title: "Support details"
source: "docs/admin/support-details.md"
---

[Documentation](../) › [Administrator guide](./) › Support details

# Support details

When you ask for help, the first questions are usually which version you have and
how you run it. **Setup › Support details** answers them in one block of text.
Click **Copy**, then paste it into your message.

Administrators can open it, and so can people whose profile has the
[Operations](users-and-profiles.html#admin-permission-types) type.

## What's in it

| Part | What it says |
| --- | --- |
| App | Version, whether it's the desktop app or a server, the operating system, and how long it's been running |
| Database | SQLite or Postgres and its version, the last migration (change to the database's layout), its size, and how many users, objects, records and files it holds |
| Settings | Time zone, languages, largest file, and whether an encryption key is set, but not the key |
| Plugins | Each plugin's id and release, and whether it's on |
| Email | How many accounts of each kind, and how many messages were sent, are waiting, or failed |
| Scheduled jobs | Which jobs failed last time, and which are paused |
| Browser | Your browser, window size, language and time zone |

The block is always in English, so whoever helps can read it.

## What's left out

It has no names, email addresses, web addresses, passwords or keys, and nothing
from your records. It doesn't include error messages either, because those can
quote any of these. If a job failed, look up why in
[Scheduled jobs](scheduled-jobs.html), and check the message before you share it.

Your plugins' ids are listed, so read the block before you post it in public.

If MissionFlow won't start, see
[Troubleshooting](../install/troubleshooting.html) instead.

---

Back to the [Administrator guide](./)
