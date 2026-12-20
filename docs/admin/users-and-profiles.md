---
layout: "doc"
title: "Users and profiles"
source: "docs/admin/users-and-profiles.md"
---

[Documentation](../) › [Administrator guide](./)

# Users and profiles

Creating people who can sign in, and the permission bundles they carry.

### Profiles

**Setup › Profiles.** A profile is a named set of
[permissions](permissions.html) that you give to users. Three come with a new
install:

| Profile | Grants |
| --- | --- |
| Admin | Everything, including Setup. Built in |
| Standard User | Create, Read, Edit, and Delete on all 8 objects |
| Read Only | Read and View All, with no changes allowed |

A profile can also allow **Refund payments**, for giving back payments made
on forms. See [Taking payments](payments.html#refunds).

Editing a profile takes effect the next time each of its users loads a page.
You can't delete a profile that users have. Move them to another profile first.

### The Admin profile

Putting someone on the **Admin** profile makes them an administrator. Moving
them to another profile takes that away. There's no separate administrator
setting.

The Admin profile is built in, so you can't rename or delete it. It has no
permissions to set, because administrators skip them all.

It requires [two-step sign-in](#require-two-step-sign-in) from the start. Each
administrator sets it up the first time they sign in. You can untick
**Require two-step sign-in** on it, but we recommend leaving it on: an
administrator's password opens everything.

On a server without `ENCRYPTION_KEY`, two-step sign-in can't be set up, so
administrators sign in with their password alone. **Setup › Overview** warns
about this. Set the key, and they set it up at their next sign-in.

### Require two-step sign-in

With [two-step sign-in](../guide/getting-started.html#two-step-sign-in), people
type a code from an authenticator app after their password. Anyone can turn it
on for themselves on **My account**. To make it required, open the profile, tick
**Require two-step sign-in**, and select **Save profile**.

When you save:

- Everyone on the profile who hasn't set it up is signed out.
- The next time they sign in, the app has them set it up before they can go
  on.
- They can't turn it off while the profile requires it.

Moving someone onto a profile that requires it works the same way. Two-step
sign-in needs the server's `ENCRYPTION_KEY`, so the box can't be ticked until
it's [set](../install/configuration.html).

The setting is per profile. An administrator with no profile can't be required
to use it, but can still turn it on for themselves.

MissionFlow doesn't add new objects to existing profiles by itself. After
creating an object, open each profile that should see it and grant access.
Otherwise nobody but administrators knows it exists.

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

### Users

**Setup › Users.**

| Action | Notes |
| --- | --- |
| New User | Email, name, password (at least 10 characters), and profile. Choose **Admin** to make them an administrator |
| Change profile | Takes effect right away. Moving someone onto a profile that requires two-step sign-in signs them out if they haven't set it up |
| Active | Unchecking signs the user out and blocks sign-in |
| Reset password | Sets a new one and signs the user out of every session |
| Two-step | **On**, **Off**, or **Not set up** (their profile requires it, and they haven't set it up yet) |
| Reset two-step | Turns their two-step sign-in off and signs them out. For a lost phone. If their profile requires it, they set it up again at their next sign-in |

You set who owns a record on the record, not here. Administrators get an
**Owner** picker at the top of any record's edit form. On Tasks, the owner is
the person it's assigned to.

You can't move yourself off the Admin profile or deactivate yourself. That
stops an organization from locking itself out of its own Setup.

People stay signed in for 14 days unless you change `SESSION_TTL_DAYS`.

If the only administrator is locked out of two-step sign-in, someone with access
to the server can turn it off from the command line:

```bash
docker compose run --rm mission-flow reset-mfa --email someone@example.org
```

It signs them out and writes the reset to the [audit log](audit-log.html).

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

![The Users list with inline profile, admin and active controls, and a reset password button](../images/admin-users.png)

*You edit profile, administrator, and active right in the list. Changes save at once.*

---

Next: [Views](views.html)
