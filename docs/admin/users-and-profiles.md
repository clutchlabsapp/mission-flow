[Documentation](../README.md) › [Administrator guide](README.md)

# Users and profiles

Creating people who can sign in, and the permission bundles they carry.

### Profiles

**Setup › Profiles.** A profile is a named bundle of the permissions above,
assigned to users. Two ship by default:

| Profile | Grants |
| --- | --- |
| Standard User | Create, read, edit, delete on all eight objects |
| Read Only | Read and View All, no writes |

Editing a profile takes effect on the affected users' next request. A profile
with users assigned cannot be deleted — reassign them first.

New objects are not automatically added to existing profiles. After creating an
object, open each profile that should see it and grant access, or nobody but
administrators will know it exists.

### A profile's sidebar

Each profile can have its own arrangement of the sidebar, which several
profiles can share. See [Sidebars](sidebars.md).

### Users

**Setup › Users.**

| Action | Notes |
| --- | --- |
| New User | Email, name, password (10 characters minimum), profile, admin flag |
| Change profile | Takes effect immediately |
| Administrator | Bypasses all permissions |
| Active | Unchecking signs the user out and blocks sign-in |
| Reset password | Sets a new one and signs the user out of every session |

Record ownership is set on the record, not here: administrators get an
**Owner** picker at the top of any record's edit form. On Tasks, the owner is
the assignee.

You cannot remove your own administrator flag or deactivate yourself. That
guard exists so an org can't lock itself out of its own Setup.

Sessions last 14 days by default (`SESSION_TTL_DAYS`).

### Users for integrations

An [API token](../integrations/api-tokens.md) acts as a user and inherits that
user's profile. So an integration that needs to read the change feed gets a
user of its own, with a profile granting only the objects it needs — not an
administrator's token.

Kept that way, an integration's access is visible in the same two screens as
everybody else's, and deactivating the user stops every token it holds.

Sign-ins, failed sign-ins, user changes and profile changes are all recorded in
the [audit log](audit-log.md).

![The Profiles list showing four profiles with descriptions and user counts](../images/admin-profiles.png)

![The Users list with inline profile, admin and active controls, and a reset password button](../images/admin-users.png)

*Profile, administrator and active state are edited inline; changes save immediately.*

---

Next: [Views](views.md)
