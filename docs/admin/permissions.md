[Documentation](../README.md) › [Administrator Guide](README.md)

# Permissions

The three layers that decide what a user can see and change.

Three layers, all enforced on the server. A user must clear every one.

Administrators bypass all three. There is no way to hide anything from an
administrator, which is why the flag should be rare.

### Layer 1 — object permissions

Set per profile, per object.

| Permission | Grants |
| --- | --- |
| Create | Making new records |
| Read | Seeing records at all |
| Edit | Changing records they're allowed to change |
| Delete | Deleting records they're allowed to delete |
| View All | Seeing every record regardless of owner or sharing model |
| Modify All | Editing and deleting every record |

### Layer 2 — field permissions

Per profile, per field: **Edit**, **Read only**, or **Hidden**. Unset fields
default to Edit.

Hidden means hidden: the field is stripped from every API response and ignored
on write. A user with a hidden field cannot see it in a report, an export, or
by calling the API directly — nor in that record's
[history](field-history.md), nor in the
[change feed](../integrations/events.md) if they hold an API token.

### Layer 3 — record ownership

Every record has an owner — whoever created it, unless an admin reassigns it.
The object's **sharing model** decides what everyone else gets:

| Sharing model | Non-owners can read | Non-owners can edit |
| --- | --- | --- |
| Private | No | No |
| Public read | Yes | No |
| Public read/write | Yes | Yes |

Deletion is stricter than editing everywhere: only the owner, or someone with
Modify All, can delete a record. Public read/write does not grant that.

Private objects are filtered in SQL, not in the app, so record counts and
paging reflect what the user can actually see. The
[change feed](../integrations/events.md) applies the same rule: a token whose
user does not own a private record never sees its changes.

Formula fields that read through lookups obey all three layers as well: a value
the viewer isn't allowed to see comes back blank, so a formula can't be used to
reach around a permission.

### Reading the layers together

A user editing a Transaction they don't own needs: `edit` on Transaction, the
field set to Edit in their profile, and either Modify All or a public
read/write sharing model on the object. Transaction ships as public *read*, so
by default people edit only their own — deliberately, since money records are
the ones you least want quietly changed.

![A profile's permissions for People: object checkboxes above, per-field access dropdowns below](../images/admin-profile-permissions.png)

*One object inside a profile: object permissions on top, field-level access underneath.*

---

Next: [Users and profiles](users-and-profiles.md)
