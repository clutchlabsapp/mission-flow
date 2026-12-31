---
layout: "doc"
title: "Page layouts"
source: "docs/admin/layouts.md"
---

[Documentation](../) › [Administrator guide](./)

# Page layouts

What each object's detail page and edit form show.

**Object Manager › an object › Edit layout.**

A layout controls the detail page, the edit form, and the related lists. Each
object has one.

| Piece | What it does |
| --- | --- |
| Section | A titled block. Choose 1, 2, or 3 columns. Move it up or down the page with its ↑ ↓ |
| Field | Placed in a section. Reorder with ↑ ↓ |
| Read only | Shown but not editable, even to users who could edit it |
| Required | Required on this layout even if the field itself is optional |
| List columns | Not here. The columns of a list screen belong to its [view](views.html) |
| Related lists | Child records shown at the bottom of the detail page. Move one up or down with its ↑ ↓ |

A related list needs three things: the child object, the lookup field on that
child pointing back here, and the columns to show. Person's layout uses
Membership through `person`, Transaction through `person`, and so on. Choosing
the child object fills in its label, its lookup back here, and its name column.
The lookup menu only offers fields that point at this object, and marks a
lookup another list already uses as *already listed*: one child through one
lookup can only be listed once, and a layout that lists it twice won't save.
The same child through a different lookup, such as a Match's mentor and its
youth, is a separate list. Add columns by
searching for them. They show on the record page in the order of their tokens,
which you can drag or move with ‹ ›.

MissionFlow takes the fields a profile can't see out of the layout before it
reaches that user, so hiding a field in a profile doesn't leave a gap in the
form.

An object with no saved layout gets one made for it: every field in a single
Details section, the first 5 fields as list columns, and a related list for
every lookup on another object that points at it.

Adding a lookup to an object also adds a related list for it to the saved
layout of the object it points at, so new child records show on their
parent's page straight away. It shows the child's name and up to three more
of its fields, 10 rows. Change it or take it off in the layout builder like
any other; saving the child object again doesn't put it back.

![The layout builder with two sections and five related lists](../images/admin-layout-builder.png)

*Sections and their fields, then related lists.*

---

Next: [Permissions](permissions.html)
