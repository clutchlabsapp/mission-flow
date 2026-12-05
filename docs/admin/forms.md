[Documentation](../README.md) › [Administrator Guide](README.md)

# Forms

**Setup › Forms** builds pages that anyone with the link can fill in: a
volunteer sign-up, an event registration, an application. Nobody needs an
account. Each entry is saved as a new record of the form's object, so entries
are listed, filtered, reported on and put on dashboards like any other record.

Administrators only.

## Making a form

| Setting | What it does |
| --- | --- |
| Name | What the form is called on the Forms list |
| Link | The form is at `/f/` followed by this, such as `/f/volunteer`. Lowercase letters, numbers and dashes. Changing it breaks links already shared |
| Entries become | The object each entry is saved as. Fixed once the form is saved |
| Owner of entries | The user who owns every entry, so someone can see them even when the object is private. See [Permissions](permissions.md) |
| Open | Untick to stop taking entries. The link then says the form is closed |

A new form starts with the questions its object cannot be saved without. A
warning stays on screen while a required field is neither asked nor filled in,
and saving such a form is refused.

## Questions

Each question is one field of the object. Lookups, formulas and auto-numbers
cannot be asked: the last two are worked out, and a lookup would show a
stranger the records it can point at.

| Setting | What it does |
| --- | --- |
| Question wording | Replaces the field's label on the form. The field's own help text is dropped too, since it may no longer fit |
| Help text | A hint under the question |
| Required | Must be answered. A field the object already requires is always required. A required checkbox must be ticked, as in *I agree to the terms* |
| Ask only when | A [formula](formulas.md) over the form's other answers. The question appears only while it is true |

Group questions into sections, each with an optional heading.

### Asking only when

`Ask only when` reads the other answers by field name, as a formula does:

| Condition | Asks the question when |
| --- | --- |
| `hasChildren` | The *Has children* box is ticked |
| `personType = 'volunteer'` | *Type* is Volunteer |
| `childCount > 2` | More than two children were given |

A question that is not asked is not saved, even if it was answered before the
answer that hid it changed. A condition that hides a question can hide the
questions that depend on that one too. A field the object always requires
cannot have a condition, because the entry could not be saved without it.

## Filled in for every entry

Values every entry gets without asking, such as a *Type* of Volunteer or a
*Source* of Website. People filling in the form never see them. A field cannot
be both asked and filled in.

## What people filling it in can do

Only what the form asks. Anything else sent with an entry is ignored, so a
form can never set a field it does not show, and the entry gets the object's
defaults, [validation rules](validation-rules.md) and unique checks like any
other save. Every problem is shown beside its question at once.

Entries are limited to 20 per address in 10 minutes, to slow down scripts.

In [field history](field-history.md) and the [change feed](../integrations/events.md),
an entry is made by a **guest** rather than a user, and its *Created By* is
blank.

## Changing or deleting a form

Changes apply to the next person who opens the link. Deleting a form removes
the page; its entries stay, as records. Creating, changing and deleting forms
are recorded in the [audit log](audit-log.md).

---

Next: [Importing records](importing.md)
