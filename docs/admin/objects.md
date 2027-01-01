---
layout: "doc"
title: "Objects"
source: "docs/admin/objects.md"
---

[Documentation](../) › [Administrator guide](./)

# Objects

Creating objects, and the properties that control how each one behaves.

![The Object Manager listing each object with its field and record counts](../images/admin-object-manager.png)

*Setup › Object Manager. Field and record counts tell you what's actually in use.*

**Setup › Object Manager** lists every object with its field count and record
count.

## Creating an object

**New Object** asks for three things:

| Field | Rules |
| --- | --- |
| API name | The name formulas, imports, and integrations use. Permanent. Letters, numbers, and underscores only. Must start with a letter. At most 60 characters |
| Label | The singular name users see. You can change it later |
| Plural label | Used in the nav and list views. You can change it later |

The new object starts with a single required `name` text field. Add the rest on
the object's page.

## Setting an object's properties

| Property | What it does |
| --- | --- |
| Label and Plural label | Display names. Change these freely |
| Name field | Which field titles a record in lists, lookups, and page headers. It can't be a multi-select picklist |
| Sharing model | Who can see and edit records other people own. See [Permissions](permissions.html) |
| Show in navigation | Turn it off for objects that only connect two others, such as Membership, which people reach through related lists |
| Navigation order | Lower sorts first; blank sorts last, alphabetically |
| Description | Internal note for other admins |

## Saving an object

The object page is a draft until you click **Save object**. Adding a field with
**Apply** changes only the draft. If you leave the page first, nothing is saved.
While the draft has changes, a yellow bar stays at the top of the screen saying
they aren't saved yet, with **Save object** and **Discard changes**.

## Deleting an object

Deleting turns an object off rather than removing it. Its records stay in the
database, and the object disappears from the app. If another object has a
lookup (a field that points to another record) pointing at it, MissionFlow
refuses the delete until you remove that lookup.

## Getting help where it's needed

Setup screens carry **?** icons next to the settings that most often trip people
up: sharing model, name field, field type, delete behavior, validation
conditions, and filter logic. Hover over or tab to one for a sentence or two
and, where there's more to say, a link into these guides.

![The object properties panel with the sharing model tooltip open](../images/help-tooltip-admin.png)

## Reading the object page

![The Transaction object page showing its properties, fields and two validation rules](../images/admin-object-builder.png)

*An object page: properties at the top, then fields, then validation rules.*

---

Next: [Fields](fields.html)
