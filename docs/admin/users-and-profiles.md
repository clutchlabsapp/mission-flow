---
layout: "doc"
title: "Users and profiles"
source: "docs/admin/users-and-profiles.md"
---

[Documentation](../) › [Administrator guide](./)

# Users and profiles

Creating people who can sign in, and the permission bundles they carry.

## Choosing what each profile can do

**Setup › Profiles.** A profile is a named set of
[permissions](permissions.html) that you give to users. Three come with a new
install:

| Profile | Grants |
| --- | --- |
| Admin | Everything, including Setup. Built in |
| Standard User | Create, Read, Edit, and Delete on all 9 starter objects |
| Read Only | Read and View All on the 9 starter objects, with no changes allowed |

A profile can also allow **Refund payments**, for giving back payments made
on forms. See [Taking payments](payments.html#refunds).

A profile can also open parts of Setup. See
[Admin permission types](#admin-permission-types).

Editing a profile takes effect the next time each of its users loads a page.
You can't delete a profile that users have. Move them to another profile first.

MissionFlow doesn't add new objects to existing profiles by itself. After
creating an object, open each profile that should see it and grant access.
Otherwise nobody but administrators knows it exists.

### The Admin profile

Putting someone on the **Admin** profile makes them an administrator. Moving
them to another profile takes that away. There's no separate administrator
setting.

The Admin profile is built in, so you can't rename or delete it. It has no
permissions to set, because administrators skip them all. It always holds every
[admin permission type](#admin-permission-types), and none can be taken off it.

It requires [two-step sign-in](#require-two-step-sign-in) from the start. Each
administrator sets it up the first time they sign in. You can deselect
**Require two-step sign-in** on it, but we recommend leaving it on: an
administrator's password opens everything.

On a server without `ENCRYPTION_KEY`, two-step sign-in can't be set up, so
administrators sign in with their password alone. **Setup › Overview** warns
about this. Set the key, and they set it up at their next sign-in.

### Admin permission types

To let someone run part of Setup without making them an administrator, select
**admin permission types** on their profile. A profile can hold any mix of them.

| Type | Risk | What it opens |
| --- | --- | --- |
| Profiles | Full admin | Create and edit profiles, these types included, and give people any profile |
| Plugins and payments | Full admin | Install plugins, turn them on and off, save connection keys, and choose where files are kept |
| Users and access | High | Add people, turn them off, reset passwords and two-step sign-in, and manage user groups and API tokens |
| Data model | High | Objects, fields, page layouts, access rules on objects, importing, and the recycle bin |
| Email | High | The accounts email is sent from, and the send log |
| Forms | Medium | Forms, their confirmations and payments, and who sees their entries |
| Operations | Medium | The largest file size on the Setup overview, scheduled jobs, the time zone, support details, and the desktop app's backups and updates |
| Look and navigation | Low | Home pages, sidebars, branding, and the languages people read the app in |
| Oversight | Low | Read the audit log, the email send log, and plugins' logs, code, and connection status. It changes nothing and never shows a key |

Every type opens the Setup overview, which is where Setup starts.

![The admin permission types on a profile, with Forms and Look and navigation selected](../images/admin-permission-types.png)

**They open Setup, not records.** Which records someone sees still comes from
their profile's [permissions](permissions.html) and from
[access rules](access-rules.html). For example:

- Someone with Forms can build a form but sees its entries only if an access
  rule shares them.
- Someone with Data model sees every deletion in the recycle bin, but not the
  name of a record they couldn't have opened.
- An import saves only what the person's own profile lets them save.

**Users and access can't touch administrators.** Changing anyone who holds a
type, making an API token for them, or giving someone a profile that holds a
type also takes the Profiles type. Someone with only Profiles can change which
profile a person has, and nothing else about them.

**Two of these are as good as full admin.** Someone with Profiles can give
their own profile every other type, and a plugin's code can do a great deal.
Someone with Users and access can also join a group that sees private records.
Give these to people you'd trust as administrators.

**Two-step sign-in follows the Admin profile.** If the Admin profile requires
it, so does every profile that holds a type. There's one switch, on the Admin
profile.

Three things stay with the Admin profile alone: deleting form entries, editing
[help pages](help-pages.html), and saving a copy of the desktop app's encryption
key.

### Require two-step sign-in

With [two-step sign-in](../guide/getting-started.html#two-step-sign-in), people
type a code from an authenticator app after their password. Anyone can turn it
on for themselves on **My account**. To make it required, open the profile, select
**Require two-step sign-in**, and click **Save profile**.

When you save:

- Everyone on the profile who hasn't set it up is signed out.
- The next time they sign in, the app has them set it up before they can go
  on.
- They can't turn it off while the profile requires it.

Moving someone onto a profile that requires it works the same way. Two-step
sign-in needs the server's `ENCRYPTION_KEY`, so the box can't be selected until
it's [set](../install/configuration.html).

The setting is per profile, except that profiles holding an
[admin permission type](#admin-permission-types) follow the Admin profile.

### Pronouns

People choose their own pronouns, and write how to say their name, on
**My account**. Administrators see both on the **Users** page.

The pronoun choices are the ones on the **Person** object's **Pronouns** field.
To add one, open **Object Manager › Person › Pronouns** and add a choice. A
choice you make inactive is no longer offered, but people who already chose it
keep it. The field's default is what new users start with: they/them unless you
change it.

### A profile's sidebar

Each profile can have its own arrangement of the sidebar, which several
profiles can share. See [Sidebars](sidebars.html).

## Adding and managing users

**Setup › Users.**

| Action | Notes |
| --- | --- |
| New User | Email, name, a [temporary password](#temporary-passwords) (10 to 72 characters), and profile. Choose **Admin** to make them an administrator |
| Change profile | Takes effect right away. Moving someone onto a profile that requires two-step sign-in signs them out if they haven't set it up |
| Active | Deselecting it signs the user out and blocks sign-in |
| Reset password | Sets a new [temporary one](#temporary-passwords) and signs the user out of every session |
| Two-step | **On**, **Off**, or **Not set up** (their profile requires it, and they haven't set it up yet) |
| Reset two-step | Turns their two-step sign-in off and signs them out. For a lost phone. If their profile requires it, they set it up again at their next sign-in |

You set who owns a record on the record, not here. Administrators get an
**Owner** picker at the top of any record's edit form. On Tasks, the owner is
the person it's assigned to.

You can't move yourself off the Admin profile or deactivate yourself. That
stops an organization from locking itself out of its own Setup. For the same
reason, nobody can move or deactivate the last active administrator.

People stay signed in for 14 days unless you change `SESSION_TTL_DAYS`.

If the only administrator is locked out of two-step sign-in, someone with access
to the server can turn it off from the command line:

```bash
docker compose run --rm mission-flow reset-mfa --email someone@example.org
```

It signs them out and writes the reset to the [audit log](audit-log.html).

### Temporary passwords

A password someone else gave you works for 48 hours. That covers one an
administrator typed for you, and one MissionFlow made up. Until you change it on
**My account**, every page says when it stops. After that you're signed out,
and need a new one: use **Forgot your password?** or ask an administrator.

You can't keep the temporary password as your own. Setting your own password
under **Setup › Users** isn't temporary, and neither is the `ADMIN_PASSWORD` the
server starts with. Signing in with an outside account, and API tokens, carry on
as before.

### Forgotten passwords

People can reset a forgotten password themselves. **Forgot your password?** on
the sign-in page emails them a code, good for 30 minutes, and a link that does
the same. Afterwards they're signed out everywhere, and get an email saying the
password changed. Their two-step sign-in stays on.

It needs three things: the server's `ENCRYPTION_KEY`, an
[email account](email.html) that can send, and email delivery that isn't set to
`log`. [**Setup › Overview**](overview.html#forgotten-passwords) says which are
missing. Until they're all there, the sign-in page says to ask an administrator.

The page never says whether an email has an account, so nobody can use it to
find out who does. If someone says their code didn't arrive, look for
**Password reset refused** in the [audit log](audit-log.html). It gives the
reason:

| Reason | What to do |
| --- | --- |
| No active account | Check the spelling, and that the user is **Active** |
| Admin permissions without two-step sign-in | See below |
| Too many codes in the last hour | Wait. Each account gets 5 an hour |

**People with admin permissions may need two-step sign-in to get a code.**
Whoever can change the email accounts could send everyone's codes to
themselves. So while anyone outside the Admin profile holds the **Email** type,
people with admin permissions get a code only if their two-step sign-in is on.
Otherwise an administrator sets their password for them. The desktop app doesn't
have this rule.

API tokens keep working after a reset, so integrations don't break. If someone
else may have had the password, review that person's
[tokens](../integrations/api-tokens.html) too.

If no administrator can sign in, someone with access to the server can set a new
password from the command line:

```bash
docker compose run --rm mission-flow reset-password --email someone@example.org
```

It shows the new password once, signs them out everywhere, and writes the reset
to the audit log. The password is [temporary](#temporary-passwords). For the desktop app, see
[If you forget your password](../install/desktop.html#if-you-forget-your-password).

### Users for integrations

An [API token](../integrations/api-tokens.html) acts as a user and inherits that
user's profile. So give an integration that reads the change feed a user of its
own, with a profile granting only the objects it needs. Don't give it an
administrator's token.

That way, you see an integration's access in the same two screens as everybody
else's, and deactivating the user stops every token it holds.

The [audit log](audit-log.html) records sign-ins, failed sign-ins, user changes,
and profile changes.

![The Profiles list showing four profiles with descriptions and user counts](../images/admin-profiles.png)

![The Users list with a profile menu, an active checkbox, and a reset password button for each person](../images/admin-users.png)

*You edit profile and active right in the list. Changes save at once.*

---

Next: [User groups and access rules](access-rules.html)
