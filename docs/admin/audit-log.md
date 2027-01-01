---
layout: "doc"
title: "Audit log"
source: "docs/admin/audit-log.md"
---

[Documentation](../) › [Administrator guide](./)

# Audit log

**Setup › Audit Log** records what administrators and the system did, as opposed
to what changed inside records. MissionFlow keeps it forever.

![The audit log listing a CSV export, API tokens issued, and users and profiles created](../images/admin-audit-log.png)

*Filter by a kind of action such as **user**, or search for a person's email or
a record ID.*

An audit rarely asks "who edited this donation?" That's what
[field history](field-history.html) is for. The questions are usually:

- Who granted this person access to Transactions?
- Who removed the validation rule that was enforcing this?
- Who exported the donor list, and when?
- Who has been failing to sign in?

## What gets recorded

| Action | Recorded with |
| --- | --- |
| Signed in, signed out | The account, and the address it came from |
| Sign-in failed | The email that was tried, never the password |
| Two-step code wrong | The account. A run of these means someone has the password |
| Two-step sign-in on or off, recovery code used, recovery codes renewed | The account. A recovery code records how many are left |
| Two-step sign-in reset | Who reset it, and for whom: an administrator, or the command line |
| Password changed | The account. The person did it on **My account** |
| Password reset asked for, password reset by email | The account, and the address it came from |
| Password reset refused | The email that was typed, and why: no such account, too many tries, or a wrong or expired code |
| Password reset on the server | For whom. Someone ran `reset-password` on the command line |
| Site address changed | The old and new address that links in emails open |
| Password email sender chosen | The email account picked, or none |
| Largest file size changed | The old and new size |
| Outside sign-in connected or disconnected | Whose account, and which service, such as Google |
| Automatic accounts changed | The plugin, whether new people get an account, and their profile |
| Connection keys saved or removed | The plugin and the connection, never the keys |
| Webhook address replaced | The plugin and the connection, never the address |
| Object created, changed, or deleted | Which fields and rules were added, removed, or changed, and whether its access rules changed |
| Layout saved | The object |
| Data imported | The object, the file's name, and how many records were created, updated, and refused |
| Record restored, or deleted for good | The record, and how many records went with it |
| File attached to or taken off a record | The record and the file's name |
| User created or changed | What changed: profile, administrator, active, or password reset |
| Profile created, changed, or deleted | The full set of permissions after the change |
| User group created, changed, or deleted | The user group's name, and the people and user groups in it after the change |
| API token issued, changed, or revoked | The token's name and the user it acts as |
| Form created, changed, or deleted | The form's name and link, and how many entries were deleted with it |
| Form entry deleted | The form and the entry's ID |
| Payment refunded | The form, the payment, the amount, and the currency |
| Home page or sidebar created, changed, or deleted | Its name, and the profiles that use it |
| Help page created, changed, moved, reset, or deleted, or a picture added | The page's title, or the picture's file name |
| Email account added, changed, deleted, or signed in | The account's name and address, never its password |
| Scheduled job changed or run | The job, and its schedule after the change |
| Time zone changed | The old and new zone |
| Plugin installed, updated, turned on or off, removed, or deleted | The plugin. Installing or updating also records the repository and commit |
| Who can open a plugin's screen changed | The plugin, the screen, and the profiles |
| Objects a plugin can delete in changed | The plugin, and the objects now selected |
| Plugin endpoint turned on or off | The plugin, the endpoint, and whether it's public or can change records |
| View exported | The view, its object, and how many rows went into the file |

A schema change records a summary, such as `fieldsRemoved: amount`, rather than
two copies of the schema. A profile change records the whole permission set,
because "what could this profile do afterwards?" is the question a permissions
audit actually asks, and profile edits are rare.

The log never records passwords, codes, links, or secrets, in any form. For a reset,
it records only that one happened.

## Logging exports, not every view

A [view](views.html) runs every object's list screen, so views run all the time.
Opening People runs one, and so does each page of it. Logging those would bury
the entries that matter under ordinary browsing.

So the log records the **export**: someone clicking **Export CSV**, with the view,
its object, and the number of rows that went into the file.

The browser builds the file from rows the view already returned, so the browser
reports the export when it hands over the download. That makes it a record of
what people took out of the system through the app, which is the question an
auditor asks. It isn't a tamper-proof record of every read. Someone with an
[API token](../integrations/api-tokens.html) reads records through the API, and
the token's profile, not this log, controls what they can reach.

## Actions taken with an API token

The log credits an action taken with an
[API token](../integrations/api-tokens.html) to the user the token acts as. The
entry also carries `viaApiToken` with the token's ID. You revoke the user and
the token separately, so the log has to name both.

## Where the address column comes from

The address the request came from. MissionFlow takes it from the connection
itself, unless `TRUSTED_PROXY` is set. Then it reads the `X-Forwarded-For`
header. Behind a reverse proxy (a server that passes requests on to
MissionFlow), set
[`TRUSTED_PROXY`](../install/configuration.html) and make sure the proxy sends
that header. Otherwise every entry shows the proxy's own address.

## When an entry can't be written

Writing an audit entry never makes the action it describes fail. In practice
both go to the same database, so a failure to record means the action failed
too. Either way, MissionFlow writes a warning to the server log, because a
silently missing entry would be worse than a noisy log.

---

Next: [Forms](forms.html)
