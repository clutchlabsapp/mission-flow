---
layout: "doc"
title: "The starter schema"
source: "docs/admin/starter-schema.md"
---

[Documentation](../) › [Administrator guide](./)

# The starter schema

What a new install ships with, and why it's shaped this way.

A new install ships with 9 objects. They're a starting point, and you can
change them. Rename their labels, add fields, or ignore the ones you don't need.

| Object | API name | Holds | Sharing |
| --- | --- | --- | --- |
| Person | `person` | An individual | Public read/write |
| Group | `group` | Families, households, companies, foundations, and agencies | Public read/write |
| Membership | `membership` | Person ↔ Group: role, dates, and primary flag | Public read/write |
| Relationship | `relationship` | Person ↔ Person: parent and child, spouses, emergency contact | Public read/write |
| Initiative | `initiative` | An appeal, event, drive, or grant cycle | Public read |
| Participation | `participation` | Person ↔ Initiative: invited, attended, or declined | Public read/write |
| Transaction | `transaction` | Money in or out, from pledge to received | Public read |
| Interaction | `interaction` | A call, email, meeting, or note that happened | Public read/write |
| Task | `task` | Something that still needs doing | Public read |

**Why one Group object for both families and companies.** They behave the same
way: people belong to them, money comes from them, and they have relationships.
Splitting them would mean every lookup, every report, and every rollup existed
twice. The `type` field tells them apart.

**Why Membership and Participation exist.** A person's *role* in a group, and
whether they *attended* an initiative, are facts about the pair. They belong to
neither record alone. Someone can be a board member at one foundation and an
employee at another, with different dates. These two objects are hidden from
the nav bar (`showInNavigation` is off) because they're reached through related
lists on the records they connect.

**Why Interaction and Task are separate.** Interaction is past tense, and Task
is future tense. Keeping them apart means "what do I owe someone today" is a
list view rather than a filter on a mixed pile of records.

**Why Person also has `primaryGroup`.** It repeats what Membership stores, on
purpose. List views and page headers show it, so common screens don't have to
look up Memberships. Membership stays the full picture.

**Person's `pronouns` and `namePronunciation`.** Pronouns is a picklist that
starts as they/them, with she/her, he/him, she/they and he/they. Add choices in
Object Manager; the same list is what users choose from for themselves on
**My account**. Installs from before these fields existed get them once, at the
next start, placed after Last Name on the page layout. Existing people are left
blank. If you delete either field, it stays deleted.

**Person's preferred names and `birthday`.** Preferred First Name and Preferred
Last Name hold the names someone goes by, when those aren't their legal ones.
Birthday is a date, and a rule refuses one in the future. Installs from before these fields get them once, at the
next start: the preferred names after Last Name and Birthday after Name
Pronunciation. Existing people are left blank. A field you delete stays deleted.

**Person's `gender` and `raceEthnicity`.** Gender is a picklist: Woman, Man,
Non-binary, Another gender and Prefer not to say. Race / Ethnicity is a
multi-select, so someone can choose every one that applies; it starts with the
U.S. federal categories and Prefer not to say. Both are standard lists, like
Pronouns, so change their choices in Object Manager to match what your funders
ask for. Installs from before these fields get them once, at the next start,
after Birthday. Existing people are left blank. A field you delete stays
deleted.

**Relationship.** Links two people, such as a parent and child. Each one is
saved as a pair of records, one from each person's side: saving "Ben is Ana's
Child" on Ana also saves "Ana is Ben's Parent" on Ben. Editing either side
changes both, and deleting either side, or either person, deletes both. That
keeps a person's Relationships list, list views, filters and roll-ups simple:
each sees only the records from that person's side.

The Relationship picklist uses the list of relationships: each choice names
its **reverse**, the choice the other side takes, such as Child for Parent or
Spouse for Spouse. Choices with no single reverse are worded so they have one,
such as Parent's sibling and Sibling's child. Roles are pairs too, such as
Emergency contact and Emergency contact for. When you add a choice in Object
Manager, give its reverse, and add the reverse choice too if it is new. The
list stays limited to its choices, so every relationship has a reverse.

A person can't be related to themselves, and two people can't have the same
relationship twice, though they can have several different ones. Set an End
Date rather than deleting a relationship that ended; Active is checked while
there is no End Date. If imported data already holds both halves of a pair,
the second half is matched with the first instead of getting a new record.
Installs from before Relationship get it once, at the next start, with a
Relationships list on Person's page.

**Person's `alternateEmail`.** A second address for someone, such as a work or
school one. When you write an email from a record, the To, Cc and Bcc boxes
find people by either address. Installs from before this field get it once, at
the next start, after Email. A field you delete stays deleted.

**Group's `country` and `state`.** Country is a picklist of country codes, and
each country shows by its name in the reader's language. It isn't limited to the
list, so an imported address keeps the country it came with. State / Region is
picked from a list for the United States, Canada, Mexico, the United Kingdom and
Australia, and typed for any other country. Installs from before this move
onto the list once, at the next start: a typed country the app can name, such
as "USA" or "Canada", becomes its code, and anything else is kept as typed.
Your own label for Country stays. If you changed Country into another kind of
field, both fields are left as they are.

---

Next: [Objects](objects.html)
