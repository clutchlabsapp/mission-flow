[Documentation](../README.md) › [Administrator Guide](README.md)

# Validation rules

Rules that block a save, written in the same language as formulas.

A rule blocks the save **when its condition is true**. That reads backwards the
first time: you write the description of the *problem*, not of the valid state.

Transaction ships with:

```
amount <= 0
```
→ *Amount must be greater than zero*

```
ISBLANK(person) AND ISBLANK(group)
```
→ *Link this transaction to a person or a group*

| Setting | What it does |
| --- | --- |
| API name | Identifies the rule; permanent-ish, but rules can be deleted |
| Label | Shown to you, not to users |
| Condition | Blocks the save when true |
| Error message | Exactly what the user sees — write it as an instruction |
| Show error on field | Attaches the message to one field, which highlights it in the form. Leave blank for a record-level error |
| Active | Turn a rule off without deleting it |

**Check syntax** compiles the expression against the object's fields before you
save. Use it — a rule that references a misspelled field is rejected when the
object is saved, but the message is easier to read here.

Rules run on both create and edit, and on API writes as well as UI ones.
Existing records that violate a new rule are left alone until someone edits
them, at which point the save is blocked. Adding a strict rule to an object with
messy data will surface that data one edit at a time.

Blank values are the usual trap. `ISBLANK` treats null, empty text and
whitespace as blank, so guard date comparisons:

```
NOT(ISBLANK(startDate)) AND NOT(ISBLANK(endDate)) AND endDate < startDate
```

Without those guards, a record with no dates would trip the rule.

![The validation rule editor with a condition, an error message and a confirmed syntax check](../images/admin-validation-rule.png)

*Check syntax compiles the condition against the object before you save it.*

## Reading related records

Like [formula fields](formulas.md#reading-through-lookups), a rule can read
through a lookup:

```
initiative.status = 'cancelled'
```
→ *This initiative was cancelled, so it takes no new transactions*

A rule reads the related record in full, whoever is saving. Someone who can't
see the initiative, or its Status, is still held to the rule. A lookup left blank
reads every field through it as blank.

Someone held to a rule that reads data they can't see (a field hidden from
them, an object they can't open, or a linked record they can't see, such as
someone else's private record) is not shown its error message, which could
tell them about that data. They see *This record cannot be saved because
of a validation rule that reads data you cannot see. Ask an administrator.*
instead. Non-admins never see a rule's condition or message in the app. The
save is still blocked, so they learn only that some rule stopped it, never
which one or why.

A rule cannot use a **formula field**, here or on a related record. Formula
values are worked out when read and never stored, so there is nothing to test
at save time. Test the fields the formula is built from instead.

---

Next: [Page layouts](layouts.md)
