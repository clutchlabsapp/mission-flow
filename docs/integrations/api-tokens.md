---
layout: "doc"
title: "API tokens"
source: "docs/integrations/api-tokens.md"
---

[Documentation](../) › [Integrations](./)

# API tokens

An integration proves who it is with a bearer token, a long secret sent with
each request:

```
Authorization: Bearer mf_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
```

## Issuing a token

**Setup › API Tokens › New Token.** A token needs a name and a user it **Acts as**.

![The API tokens screen listing two tokens, both acting as an Integration Service user](../images/admin-api-tokens.png)

*The list shows only the start of each token. The full value appears once, when
the token is issued.*

The user it acts as is all there is to a token's permissions. A token takes on
its user's profile, and every check in the system applies to it unchanged. So
there's no separate set of integration permissions to keep in step with the
real ones.

Most organizations make a user just for this, such as *Integration*, with a
profile granting only the objects that integration needs. Then you see the
token's access in the same place as everybody else's, and you take it away the
same way you would a person's.

> A token issued for an administrator can do everything an administrator can,
> including changing the schema. Point tokens at a limited user unless you have
> a specific reason not to. Making one takes the Users and access
> [admin permission type](../admin/users-and-profiles.html#admin-permission-types), and the
> Profiles type as well if the user holds any admin permission type.

**The full token is shown once.** MissionFlow stores only a scrambled form of
it that can't be turned back, so you can't recover a lost token. Issue a new
one and revoke the old.

## Managing tokens

| | |
| --- | --- |
| **Active** | Deselecting it stops the token working, and keeps it in the list for the record |
| **Revoke** | Deletes it |
| **Expires** | Optional date after which the token stops working |
| **Last used** | Updated at most every 5 minutes, which is enough to spot a token nobody uses |

Deactivating or deleting the token's user also stops the token.

## What a token can reach

A token can call the whole API, not just the event feed, within its user's
profile. That's what lets an integration read the feed and then write back,
such as updating a record or creating a task, with one token.

---

Back to [Integrations](./)
