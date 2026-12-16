[Documentation](../README.md) › [Administrator guide](README.md)

# Users and profiles

Creating people who can sign in, and the permission bundles they carry.

### Profiles

**Setup › Profiles.** A profile is a named set of
[permissions](permissions.md) that you give to users. Two come with a new
install:

| Profile | Grants |
| --- | --- |
| Standard User | Create, Read, Edit, and Delete on all 8 objects |
| Read Only | Read and View All, with no changes allowed |

Editing a profile takes effect the next time each of its users loads a page.
You can't delete a profile that users have. Move them to another profile first.

### Require two-step sign-in

With [two-step sign-in](../guide/getting-started.md#two-step-sign-in), people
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
it's [set](../install/configuration.md).

The setting is per profile. An administrator with no profile can't be required
to use it, but can still turn it on for themselves.

Mission Flow doesn't add new objects to existing profiles by itself. After
creating an object, open each profile that should see it and grant access.
Otherwise nobody but administrators knows it exists.

### A profile's sidebar

Each profile can have its own arrangement of the sidebar, which several
profiles can share. See [Sidebars](sidebars.md).

### Users

**Setup › Users.**

| Action | Notes |
| --- | --- |
| New User | Email, name, password (at least 10 characters), profile, and whether they're an admin |
| Change profile | Takes effect right away |
| Administrator | Skips all permissions |
| Active | Unchecking signs the user out and blocks sign-in |
| Reset password | Sets a new one and signs the user out of every session |
| Two-step | **On**, **Off**, or **Not set up** (their profile requires it, and they haven't set it up yet) |
| Reset two-step | Turns their two-step sign-in off and signs them out. For a lost phone. If their profile requires it, they set it up again at their next sign-in |

You set who owns a record on the record, not here. Administrators get an
**Owner** picker at the top of any record's edit form. On Tasks, the owner is
the person it's assigned to.

You can't remove your own administrator access or deactivate yourself. That
stops an organization from locking itself out of its own Setup.

People stay signed in for 14 days unless you change `SESSION_TTL_DAYS`.

If the only administrator is locked out of two-step sign-in, someone with access
to the server can turn it off from the command line:

```bash
docker compose run --rm mission-flow reset-mfa --email someone@example.org
```

It signs them out and writes the reset to the [audit log](audit-log.md).

### Users for integrations

An [API token](../integrations/api-tokens.md) acts as a user and inherits that
user's profile. So give an integration that reads the change feed a user of its
own, with a profile granting only the objects it needs. Don't give it an
administrator's token.

That way, you see an integration's access in the same two screens as everybody
else's, and deactivating the user stops every token it holds.

The [audit log](audit-log.md) records sign-ins, failed sign-ins, user changes,
and profile changes.

![The Profiles list showing four profiles with descriptions and user counts](../images/admin-profiles.png)

![The Users list with inline profile, admin and active controls, and a reset password button](../images/admin-users.png)

*You edit profile, administrator, and active right in the list. Changes save at once.*

---

Next: [Views](views.md)
