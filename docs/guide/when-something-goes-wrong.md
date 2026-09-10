[Documentation](../README.md) › [User Guide](README.md)

# When something goes wrong

Messages that stop a save, and why a record or field might be missing.

## The app won't let me save

The system checks records as they're saved. The message says what to fix, and
the field it applies to is highlighted.

| Message | What it means |
| --- | --- |
| *Add an email or phone number, or mark this person Do Not Contact* | People need at least one way to be reached. Tick Do Not Contact if that's deliberate |
| *Amount must be greater than zero* | Transactions can't be zero or negative. For money going out, use Direction: Outgoing |
| *Link this transaction to a person or a group* | Every transaction needs a counterparty. Starting from their record fills this in |
| *End date cannot be before the start date* | Check the two dates |
| *Email must be unique* | Someone already has that address — search for them first |
| *[Field] is required* | A required field is empty |
| *Cannot delete: N Transactions still reference this record* | Financial history is protected. Handle those transactions first |

Your organization's administrator can add rules of their own, so you may see
messages that aren't in this table. They're written by someone at your
organization and should say what to do.

![A person form refusing to save, with the message about needing an email or phone](../images/validation-error.png)

*The banner says what is wrong; the field it applies to is marked below.*

## I can't see or change a record

Access is set by your **profile**, which your administrator controls. Three
things can be in play:

- **A whole object is missing from the nav.** Your profile has no access to it.
- **A field you expected isn't on the page.** That field is hidden from your
  profile.
- **A record shows no Edit or Delete button.** Someone else owns it, and this
  object doesn't allow others to change it. Deleting is stricter than editing
  everywhere: usually only the owner can delete.

None of this is something you can change yourself. Ask an administrator, and
tell them the object and the record — they'll know which of the three it is.

---

Back to the [User Guide](README.md)
