# API tokens

An integration authenticates with a bearer token:

```
Authorization: Bearer mf_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
```

## Issuing one

**Setup › API tokens › New token.** A token needs a name and a **user to act
as**.

![The API tokens screen listing two tokens, both acting as an Integration Service user](../images/admin-api-tokens.png)

*Only a prefix of each token is shown — the full value appears once, when it is
issued.*

That last part is the whole permission model: a token inherits its user's
profile, and every check in the system applies to it unchanged. There is no
separate set of integration permissions to keep in step with the real ones.

The usual arrangement is a dedicated user — call it *Integration* — with a
profile granting only the objects that integration needs. Then the token's
access is visible in the same place as everybody else's, and revoking it is the
same as revoking a person's.

> A token issued for an administrator can do everything an administrator can,
> including changing the schema. Point tokens at a limited user unless you have
> a specific reason not to.

**The plaintext is shown once.** Only a hash is stored, so a lost token cannot
be recovered — issue a new one and revoke the old.

## Managing them

| | |
| --- | --- |
| **Deactivate** | Stops the token working, keeps the row for the record |
| **Revoke** | Deletes it |
| **Expires** | Optional date after which the token stops working |
| **Last used** | Stamped at most every five minutes — enough to spot a token nobody calls |

Deactivating the token's user, or deleting it, also stops the token.

## Scope

A token can call the whole API, not just the event feed, governed by its user's
profile. That is what lets an integration read the feed and then write back —
updating a record, creating a task — with one credential.
