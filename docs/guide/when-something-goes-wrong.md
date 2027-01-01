---
layout: "doc"
title: "When something goes wrong"
source: "docs/guide/when-something-goes-wrong.md"
---

[Documentation](../) › [User guide](./)

# When something goes wrong

Messages that stop a save, and why a record or field might be missing.

## The app won't let me save

MissionFlow checks each record as you save it. The message says what to fix,
and it highlights the field the message is about.

| Message | What it means |
| --- | --- |
| *Add an email or phone number, or mark this person Do Not Contact* | People need at least one way to be reached. Select Do Not Contact if that's on purpose |
| *Amount must be greater than zero* | Transactions can't be zero or negative. For money going out, use Direction: Outgoing |
| *Link this transaction to a person or a group* | Every transaction needs a person or group on the other side. Starting from their record fills this in |
| *End date cannot be before the start date* | Check the two dates |
| *Birthday cannot be in the future* | Check the year. A birthday is a date that has already happened |
| *Email must be unique; '…' is already used* | Someone already has that address. Search for them first |
| *[Field] is required* | A required field is empty |
| *Someone else changed this record since you opened it* | Another person saved it while you were editing, and changed some of the fields you changed, so nothing of yours was saved. The form shows their value next to yours for each of those fields: drop yours to see their version, or save yours over theirs. If they changed only other fields, your save goes through and keeps their changes |
| *Cannot delete: N Transactions still reference this record* | MissionFlow protects financial history. Delete or reassign those transactions first |

Your organization's administrator can add rules of their own, so you may see
messages that aren't in this table. Someone at your organization wrote them,
and they should say what to do.

![A person form refusing to save, with the message about needing an email or phone](../images/validation-error.png)

*The banner says what's wrong, and the field it's about is marked below.*

## I can't see or change a record

Your **profile**, which your administrator controls, sets what you can see and
change. Three things can be in play:

- **A whole object is missing from the nav.** Your profile has no access to it.
- **A field you expected isn't on the page.** That field is hidden from your
  profile.
- **A record shows no Edit or Delete button.** Someone else owns it, and this
  object doesn't allow others to change it. Deleting is stricter than editing
  everywhere: usually only the owner can delete.

You can't change any of this yourself. Ask an administrator, and tell them the
object and the record. They'll know which of the three it is.

---

Back to the [User guide](./)
