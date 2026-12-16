---
layout: "doc"
title: "Validation rules"
source: "docs/admin/validation-rules.md"
---

[Documentation](../) › [Administrator guide](./)

# Validation rules

Rules that block a save, written in the same language as formulas.

A rule blocks the save **when its condition is true**. That reads backwards the
first time. You describe the *problem*, not what a good record looks like.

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
| API name | Identifies the rule. You can't rename it, but you can delete the rule |
| Label | Shown to you, not to users |
| Condition | Blocks the save when true |
| Error message | Exactly what the user sees. Write it as an instruction |
| Show error on field | Attaches the message to one field, which highlights it in the form. Leave blank for a record-level error |
| Active | Turn a rule off without deleting it |

**Check syntax** checks the condition against the object's fields before you
save. Use it. Saving the object refuses a rule with a misspelled field anyway,
but the message is easier to read here.

Rules run when a record is created and when it's edited, whether in the app or
through the API. Mission Flow leaves alone existing records that break a new
rule, until someone edits them. Then the save is blocked. So adding a strict
rule to an object with messy data brings that data up one edit at a time.

Blank values are the usual trap. `ISBLANK` treats empty values, empty text,
and spaces as blank, so check for blanks before comparing dates:

```
NOT(ISBLANK(startDate)) AND NOT(ISBLANK(endDate)) AND endDate < startDate
```

Without those checks, a record with no dates would trip the rule.

![The validation rule editor with a condition, an error message and a confirmed syntax check](../images/admin-validation-rule.png)

*Check syntax compiles the condition against the object before you save it.*

## Reading related records

Like [formula fields](formulas.html#reading-through-lookups), a rule can read
through a lookup:

```
initiative.status = 'cancelled'
```
→ *This initiative was canceled, so it takes no new transactions*

A rule reads the related record in full, whoever is saving. Someone who can't
see the initiative, or its Status, is still held to the rule. A lookup left
blank reads every field through it as blank.

Sometimes a rule reads data the person saving can't see: a field hidden from
them, an object they can't open, or a linked record they can't see, such as
someone else's private record. Then Mission Flow doesn't show them the rule's
error message, because it could tell them about that data. They see *This
record cannot be saved because of a validation rule that reads data you cannot
see. Ask an administrator.* instead. People who aren't admins never see a
rule's condition or message in the app. The save is still blocked, so they
learn only that some rule stopped it, never which one or why.

A rule can't use a **formula field**, here or on a related record. Mission Flow
works out formula values when it reads them and never stores them, so there's
nothing to test at save time. Test the fields the formula is built from
instead.

---

Next: [Page layouts](layouts.html)
