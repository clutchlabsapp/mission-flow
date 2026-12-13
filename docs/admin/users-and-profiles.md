[Documentation](../README.md) › [Administrator Guide](README.md)

# Users and profiles

Creating people who can sign in, and the permission bundles they carry.

### Profiles

**Setup → Profiles.** A profile is a named bundle of the permissions above,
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

**Setup → Profiles → Sidebar** arranges the left nav for everyone on that
profile. Until you change it, a profile has the standard sidebar: Home, the
objects, any plugin screens, then Views, Dashboards and Help.

- **Groups:** give each group a heading, or leave it blank for none. Use the
  arrows to reorder groups and the links in them, and **Move to…** to move a
  link to another group. Empty groups don't show.
- **Links:** **Add a link** adds an object, view, dashboard, form, help page,
  plugin screen, one of the app's own pages, or any web address. A web link and
  a form open in a new tab.
- **Hiding:** anything you leave out is hidden from the sidebar. **Not in the
  sidebar** lists everything the profile could have but doesn't, with an
  **Add** button for each. People can still reach hidden pages in other ways,
  so hiding is about a tidy sidebar, not access; use permissions for that.
- **Only what they can open:** the builder only offers what the profile's
  people can open. An object the profile can't read is never offered, and
  saving refuses one. If access is taken away later, the link simply disappears
  from their sidebar.

![Arranging the sidebar for the Volunteer Coordinator profile](../images/profile-sidebar.png)

**Use the standard sidebar** throws the arrangement away. Changes show from
each person's next page, and are recorded in the [audit log](audit-log.md).

Everyone can also pin pages to the top of their own sidebar; see
[Getting started](../guide/getting-started.md#pin-the-pages-you-use-most).

### Users

**Setup → Users.**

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
