---
layout: "doc"
title: "The desktop app"
source: "docs/install/desktop.md"
---

[Documentation](../) › [Installation](./)

# The desktop app

The desktop app is MissionFlow for one office on one computer. It installs
like any other program, opens in its own window, and keeps everything on that
computer. Nothing reaches it over the network, not even from other computers
in the same office.

Need several computers, or people outside the office filling in forms? Run a
server instead: see [Running in containers](containers.html).

## How it differs from a server

| | Desktop app | Server |
| --- | --- | --- |
| Who can use it | People signed in on that one computer | Anyone who can reach the server |
| Database | SQLite, in the computer's app data folder | SQLite or Postgres |
| Forms | Filled in by signed-in people only. Public links and [embedded forms](../admin/forms.html) don't work | Open to anyone with the link |
| Plugins | Most work. Ones that need [sign-in with another service or webhooks](../admin/plugins.html#plugins-on-the-desktop-app) can't be installed | All work |
| Scheduled jobs | Run while the app is open. One missed while it was closed runs once when you open it | Run day and night |
| Encryption key | Made at the first start and kept in a hidden file | You set `ENCRYPTION_KEY` |
| Two-step sign-in | Off for the Admin profile at first; an admin can [turn it on](../admin/users-and-profiles.html#require-two-step-sign-in) | Required for Admin when there's a key |
| Staying signed in | Until the app closes. Opening it again asks you to sign in | For two weeks, unless you [change it](configuration.html) |
| Backups | Every day, to a folder you choose | Up to you |
| Updates | The app offers them | You pull a new image |

Everything else, such as objects, views, dashboards and email, works the same.

## Installing

Download the installer for your computer from the newest release on the
[releases page](https://github.com/clutchlabsapp/mission-flow/releases), under
**Assets**.

The Mac app is signed, and Apple has checked it. The Windows installer isn't
signed yet, so Windows warns you the first time. The steps below get past the
warning.

### Windows 10 and 11

1. Download `MissionFlow-<version>-windows-x64-setup.exe` and open it.
2. Windows shows **Windows protected your PC**. Click **More info**, then
   **Run anyway**.
3. Click through the installer. It installs for you only, so it doesn't ask
   for an administrator's password.

MissionFlow is now in the Start menu and on the desktop. It needs Microsoft
WebView2, which Windows 11 and an up-to-date Windows 10 already have. If yours
doesn't, the installer offers to download it.

### Mac (macOS 13 Ventura or later)

1. Download `MissionFlow-<version>-mac.dmg` and open it.
2. Drag **MissionFlow** onto **Applications**.
3. Open MissionFlow from Applications. The Mac says it was downloaded from the
   internet and asks if you're sure. Click **Open**.

The same app runs on Apple silicon and Intel
Macs.

## The first start

The first time MissionFlow opens, it:

1. Makes an encryption key and saves it in a hidden file in your home folder.
2. Creates the database.
3. Asks you to make your account. You're the administrator, and you can add
   accounts for anyone else who uses this computer in **Setup › Users**.
4. Asks you to **save a copy of your key** and **choose where backups go**.
   Do both now. You can change them later in **Setup › This computer**.

## Where things are kept

| What | Windows | Mac |
| --- | --- | --- |
| The program | `C:\Users\<you>\AppData\Local\Programs\MissionFlow` | `/Applications/MissionFlow.app` |
| The database and settings | `C:\Users\<you>\AppData\Roaming\MissionFlow` | `~/Library/Application Support/MissionFlow` |
| The encryption key | `C:\Users\<you>\.missionflow-key` | `~/.missionflow-key` |
| The log, for troubleshooting | `MissionFlow.log` in the data folder | the same |

The data belongs to the person who installed MissionFlow. Someone else who
signs in to the computer with their own Windows or Mac account gets an empty
MissionFlow of their own.

## Backups

Once a day, while MissionFlow is open, it saves a copy of the database to the
folder you chose and keeps the newest 30. A USB drive, or a OneDrive, Dropbox or
iCloud Drive folder, keeps the copies safe if the computer fails.

In **Setup › This computer** administrators, and people whose profile has the
[Operations type](../admin/users-and-profiles.html#admin-permission-types), can:

- **Change folder**: send backups somewhere else. If MissionFlow can't save
  to the new folder, it keeps using the old one.
- **Back up now**: take one straight away.
- **Restore a backup**: go back to an earlier copy. MissionFlow restarts with
  the backup, and keeps the data it replaced in a `before-restore-<date>`
  folder inside the data folder. If the backup can't be opened with this
  computer's key, or can't be put in place, MissionFlow keeps the old data
  and says so.

## The encryption key

The key locks [encrypted fields](../admin/fields.html#encrypted-fields), saved
email passwords and two-step sign-in. **Backups don't contain the key.** That
way a lost backup alone can't reveal encrypted fields, but a backup without its
key can't be fully read either.

**Setup › This computer › Save a copy of the key** saves it as a text file.
Only people on the Admin profile can.
Keep it somewhere other than your backups, such as a password manager.

If the key file is deleted or empty, MissionFlow won't open and says where to put it
back. Never make a new one for an existing database.

## If you forget your password

If you've set up [email](../admin/email.html), click **Forgot your password?**
on the sign-in page and type the code it sends you. The email has no link,
because the desktop app has no web address to open.

Without email, ask another administrator to set you a new password. If there's
nobody to ask, use the small command that comes with the app. It works only for
the Windows or Mac account that installed MissionFlow.

**On Windows**, open **Command Prompt** from the Start menu and run:

```bat
"%LOCALAPPDATA%\Programs\MissionFlow\missionflow-command.exe" reset-password --email you@example.org
```

**On a Mac**, open **Terminal** and run:

```bash
/Applications/MissionFlow.app/Contents/MacOS/missionflow-command reset-password --email you@example.org
```

Use the email you sign in with. The command shows a new password once. Sign in
with it within 48 hours, then change it on **My account**.

This means anyone who can use your Windows or Mac account can get into
MissionFlow. So lock the computer when you leave it, and give that account a
password of its own.

## Moving to a new computer

1. Install MissionFlow on the new computer, but **don't open it yet**.
2. In your home folder, make a file named `.missionflow-key` holding only the
   key, the line from the key file you saved. In Notepad, type the name in
   quotes, `".missionflow-key"`, so it doesn't add `.txt`.
3. Open MissionFlow and make a temporary account.
4. In **Setup › This computer**, click **Restore a backup** and pick your
   newest backup. When MissionFlow restarts, sign in with your usual account.

## Updates

Once a day MissionFlow checks for a new version. When there is one, admins see
**Update** beside **This computer** in the sidebar. **Update to <version>** in
**Setup › This computer** takes a backup first, then downloads the new
version, checks it against the release's checksums, installs it, and reopens
MissionFlow.

Updating never touches the data folder or the key.

## Uninstalling

- **Windows:** Settings › Apps › Installed apps › MissionFlow › Uninstall.
- **Mac:** drag MissionFlow from Applications to the Trash.

Uninstalling removes the program only. The data folder, the key and your
backups stay, so reinstalling picks up where you left off. To remove
everything, also delete the data folder and the key file listed in
[Where things are kept](#where-things-are-kept).

## Building the installers

Publishing a GitHub release runs the browser tests first. Once they pass, it
builds both installers and attaches each to the release as soon as it's ready
(see `.github/workflows/release.yml`). If a test fails, nothing is built. If
GitHub has no Mac free, the Mac build is tried again for up to about 6 hours. To
build one yourself, from the repository root:

```bash
make build-web build-docs
server/cmd/desktop/build/windows/build.sh 2026.12.21 dist   # on Linux or a Mac, with NSIS's makensis
server/cmd/desktop/build/mac/bundle.sh 2026.12.21 dist      # on a Mac, with Xcode's command line tools
```

A Mac app you build yourself isn't signed with a certificate, so it's only for
your own Mac. The top of `bundle.sh` lists what to set to sign it. Releases take
the same things from the repository's secrets, listed at the top of
`release.yml`.

The app's code is in `server/cmd/desktop` (the window) and
`server/internal/desktop` (the data folder, key, backups and updates). The
command is in `server/cmd/desktop-command`.

---

Next: [What gets installed](what-gets-installed.html)
