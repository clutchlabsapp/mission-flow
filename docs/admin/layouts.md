[Documentation](../README.md) › [Administrator Guide](README.md)

# Page layouts

What each object's detail page, edit form and list view show.

**Object Manager → an object → Edit layout.**

A layout controls the detail page, the edit form, the list view columns, and
the related lists. Each object has one.

| Piece | What it does |
| --- | --- |
| Section | A titled block. Choose 1, 2 or 3 columns |
| Field | Placed in a section; reorder with ↑ ↓ |
| Read only | Shown but not editable, even to users who could edit it |
| Required | Required on this layout even if the field itself is optional |
| List view columns | Which columns the object's list view shows. The first is the link |
| Related lists | Child records shown at the bottom of the detail page |

A related list needs three things: the child object, the lookup field on that
child pointing back here, and the columns to show. Person's layout uses
Membership via `person`, Transaction via `person`, and so on. If the lookup
field doesn't actually point at this object, the layout is rejected on save.

Fields a profile can't see are stripped from the layout before it reaches that
user, so hiding a field in a profile doesn't leave a gap in the form.

An object with no saved layout falls back to a generated one: every field in a
single Details section, first five fields as list columns.

![The layout builder with two sections, list view column checkboxes and five related lists](../images/admin-layout-builder.png)

*Sections and their fields, then list view columns, then related lists.*

---

Next: [Permissions](permissions.md)
