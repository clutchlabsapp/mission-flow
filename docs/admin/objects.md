[Documentation](../README.md) › [Administrator guide](README.md)

# Objects

Creating objects, and the properties that control how each one behaves.

![The Object Manager listing eight objects with their field and record counts](../images/admin-object-manager.png)

*Setup › Object Manager. Field and record counts tell you what is actually in use.*

**Setup › Object Manager** lists every object with its field count and record
count.

### Creating one

**New Object** asks for three things:

| Field | Rules |
| --- | --- |
| API name | Permanent. Letters, numbers and underscores; must start with a letter; 60 characters max |
| Label | The singular name users see. Editable later |
| Plural label | Used in nav and list views. Editable later |

The new object starts with a single required `name` text field. Add the rest on
the object's page.

### Object properties

| Property | What it does |
| --- | --- |
| Label / Plural label | Display names. Change these freely |
| Name field | Which field titles a record in lists, lookups and page headers. Cannot be a multi-select picklist |
| Sharing model | Who can see and edit records other people own — see [Permissions](permissions.md) |
| Show in navigation | Off for junction objects reached through related lists |
| Navigation order | Lower sorts first; blank sorts last, alphabetically |
| Description | Internal note for other admins |

### Saving

The object page is a draft until you press **Save object**. Adding a field with
**Apply** changes the draft only. If you navigate away first, nothing is saved.

### Deleting

Deleting deactivates an object rather than dropping it: records stay in the
database, the object disappears from the app. If another object has a lookup
pointing at it, the delete is refused until that lookup is removed.

## Help where it's needed

Setup screens carry **?** icons next to the settings that most often trip people
up — sharing model, name field, field type, delete behavior, validation
conditions, filter logic. Hover or focus one for a sentence or two and, where
there's more to say, a link into these guides.

![The object properties panel with the sharing model tooltip open](../images/help-tooltip-admin.png)

## The object page

![The Transaction object page showing properties, fourteen fields and two validation rules](../images/admin-object-builder.png)

*An object page: properties at the top, then fields, then validation rules.*

---

Next: [Fields](fields.md)
