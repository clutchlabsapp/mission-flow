---
layout: "doc"
title: "Permissions"
source: "docs/admin/permissions.md"
---

[Documentation](../) › [Administrator guide](./)

# Permissions

The three layers that decide what a user can see and change.

The server checks all three layers, and a user must pass every one.

Administrators skip all three. There's no way to hide anything from an
administrator, which is why few people should be one. To let someone run part of
Setup without skipping permissions, use
[admin permission types](users-and-profiles.html#admin-permission-types).

### Layer 1: object permissions

You set these for each profile, on each object.

| Permission | Grants |
| --- | --- |
| Create | Making new records |
| Read | Seeing records at all |
| Edit | Changing records they're allowed to change |
| Delete | Deleting records they're allowed to delete |
| View All | Seeing every record regardless of owner or sharing model |
| Modify All | Editing and deleting every record |

### Layer 2: field permissions

For each profile, on each field: **Edit**, **Read only**, or **Hidden**. A field
you haven't set is Edit.

Hidden means hidden. MissionFlow leaves the field out of every API response
and ignores it when saving. A user can't see a hidden field in a report, an
export, or by calling the API directly. It's also missing from that record's
[history](field-history.html) and from the
[change feed](../integrations/events.html) if they hold an API token.

### Layer 3: record ownership

Every record has an owner: whoever created it, unless an admin reassigns it.
The object's **sharing model** decides what everyone else gets:

| Sharing model | Others can read | Others can edit |
| --- | --- | --- |
| Private | No | No |
| Public read | Yes | No |
| Public read/write | Yes | Yes |

Deleting is stricter than editing everywhere. Only the owner, or someone with
Modify All, can delete a record. Public read/write doesn't allow it.

On a private object, [access rules](access-rules.html) can also share records
with groups of people, to read or to edit.

The database filters private objects before anything reaches the app, so record
counts and pages match what the user can actually see. The
[change feed](../integrations/events.html) follows the same rule. A token whose
user doesn't own a private record, and isn't given it by an access rule, never
sees its changes.

Formula fields that read through lookups obey all three layers as well. A value
the viewer isn't allowed to see comes back blank, so nobody can use a formula
to get around a permission.

### Reading the layers together

A user editing a Transaction they don't own needs three things: Edit on
Transaction, the field set to Edit in their profile, and either Modify All or a
Public read/write sharing model on the object. Transaction ships as Public
*read*, so at first people edit only their own. That's on purpose, because
money records are the ones you least want quietly changed.

![A profile's permissions for People: object checkboxes above, per-field access dropdowns below](../images/admin-profile-permissions.png)

*One object inside a profile: object permissions on top, field-level access underneath.*

---

Next: [Users and profiles](users-and-profiles.html)
