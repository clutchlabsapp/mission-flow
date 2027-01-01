---
layout: "doc"
title: "User groups and access rules"
source: "docs/admin/access-rules.md"
---

[Documentation](../) › [Administrator guide](./)

# User groups and access rules

A private object shows each record only to its owner, and to people whose
profile has View All. Access rules let you share some of those records with
**user groups**, sets of people you name, without opening the whole object to everyone.

For example, Matches in a mentoring program are private, because they hold
details about young people. But the program specialists need to see every
active match. One rule does it: share Matches whose Status is Active with the
Program specialists user group, read only.

Forms use access rules too, to share their entries with user groups. See
[Who sees entries](forms.html#who-sees-entries).

## User groups

You make user groups in **Setup › User groups**.

| Setting | What it does |
| --- | --- |
| Name | Shown when you pick groups for a rule. Each group's name is its own |
| Description | A note for admins |
| People | The people in the group |
| Groups inside this one | Everyone in these groups is in this group too |

User groups can go inside other user groups. If Mentors is inside Program staff, everyone in
Mentors is also in Program staff, and so is anyone in a group inside Mentors.
A group can't end up inside itself, so the page doesn't offer a group that
already holds the one you're editing.

You can't delete a user group while an access rule, on an object or a form,
shares with it. Take it out of the rules first, so nobody's access changes without you noticing. Deleting a
group takes it out of any group it was inside. The people stay.

## Access rules

You add rules at the bottom of an object's page in **Setup › Object Manager**,
then click **Save object**.

![The access rules on a private Matches object: active matches are shared with the Program specialists group, read only](../images/access-rules.png)

| Setting | What it does |
| --- | --- |
| Label | Says what the rule is for, such as *Specialists see active matches* |
| Share with these groups | One or more user groups. Someone in any of them gets the access |
| They can | **Read only**, or **Read and edit** |
| Only records where | Filters on the record's fields. A record must match all of them. With none, the rule shares every record |
| Active | Turn a rule off without deleting it |

Some things to know:

- **Rules only apply to private objects.** On a public read object everyone
  can already look. A rule stays saved if you change the sharing model, and
  works again if you change it back.
- **The profile still decides.** A rule only shares *which records*. Someone
  needs Read on the object in their profile to see any, and Edit to change
  one. Field access still hides and locks fields as usual.
- **Rules never share deleting.** Only the owner, or someone with Modify All,
  can delete a record.
- **Filters use stored fields.** A formula is worked out when a record is
  read, and an encrypted value can't be compared, so neither can be used.
  Roll-ups, picklists, dates, and the Created and Last changed dates all work.
- **Dates follow today.** A rule like *Start date is in the last 90 days*
  shares a record as it comes into the window, and stops when it leaves.
- **Rules add up.** Someone sees a record if they own it, or if any rule for
  any of their user groups shares it.

Lists, views, dashboards, search, related lists, formulas that read through a
lookup, and the change feed all follow the rules. Counts and totals only count
what each person can see.

Form lookups follow the rules for people who are signed in: they're offered
the records they own or a rule shares with them. A visitor who isn't signed
in is offered none. See [Forms](forms.html).

The [audit log](audit-log.html) records each user group change, and each object
saved with changed access rules.

---

Next: [Views](views.html)
