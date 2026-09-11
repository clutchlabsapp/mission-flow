[Documentation](../README.md) › [Administrator Guide](README.md)

# Audit log

**Setup → Audit Log** records what administrators and the system did, as opposed
to what changed inside records. It is kept permanently.

![The audit log listing sign-ins, a report run, a schema change, tokens issued and a user created](../images/admin-audit-log.png)

*Filter by an action family such as **user**, or search for a person's email or
a record id.*

The questions asked of a CRM in an audit are rarely "who edited this donation" —
that is [field history](field-history.md). They are usually:

- Who granted this person access to Transactions?
- Who removed the validation rule that was enforcing this?
- Who pulled the donor list, and when?
- Who has been failing to sign in?

## What gets recorded

| Action | Recorded with |
| --- | --- |
| Signed in / Signed out | The account, and the address it came from |
| Sign-in failed | The email that was tried — never the password |
| Object created / changed / deleted | Which fields and rules were added, removed or changed |
| Layout saved | The object |
| User created / changed | What changed: profile, administrator, active, password reset |
| Profile created / changed / deleted | The full set of permissions after the change |
| API token issued / changed / revoked | The token's name and the user it acts as |
| Report run | The report, its object, and how many rows came back |

A schema change records a summary — `fieldsRemoved: amount` — rather than two
copies of the schema. A profile change records the whole permission set, because
"what could this profile do afterwards" is the question a permissions audit
actually asks, and profile edits are rare.

Passwords are never recorded, in any form. A reset is recorded as the fact that
one happened.

## Report runs, not CSV exports

The CSV file is built in the browser from the rows a report run already
returned. The run is therefore the moment data left the database, and that is
what the log records — including the row count. A user who runs a report and
then exports it produces one entry, not two.

## Actions taken with an API token

An action performed with an [API token](../integrations/api-tokens.md) is
attributed to the user the token acts as, and the entry also carries
`viaApiToken` with the token's id. The two are revoked separately, so the log
has to name both.

## The address column

The client address, taken from `X-Forwarded-For` when present and otherwise from
the connection itself. Behind a reverse proxy, make sure the proxy sets that
header — otherwise every entry will show the proxy's own address.

## Reliability

Writing an audit entry never fails the action it describes. In practice both go
to the same database, so a failure to record means the action failed too, but a
warning is written to the server log either way. A silently missing entry would
be worse than a noisy log.
