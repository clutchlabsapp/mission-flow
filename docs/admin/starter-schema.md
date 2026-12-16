[Documentation](../README.md) › [Administrator guide](README.md)

# The starter schema

What a new install ships with, and why it is shaped this way.

A new install ships with eight objects. They are a starting point, not a
fixture — rename their labels, add fields, or ignore the ones you don't need.

| Object | API name | Holds | Sharing |
| --- | --- | --- | --- |
| Person | `person` | An individual | Public read/write |
| Group | `group` | Families, households, companies, foundations, agencies | Public read/write |
| Membership | `membership` | Person ↔ Group: role, dates, primary flag | Public read/write |
| Initiative | `initiative` | An appeal, event, drive or grant cycle | Public read |
| Participation | `participation` | Person ↔ Initiative: invited, attended, declined | Public read/write |
| Transaction | `transaction` | Money in or out, from pledge to received | Public read |
| Interaction | `interaction` | A call, email, meeting or note that happened | Public read/write |
| Task | `task` | Something that still needs doing | Public read |

**Why one Group object for both families and companies.** They behave
identically in a CRM: people belong to them, money comes from them, and they
carry relationships. Splitting them would mean every lookup, every report and
every rollup existed twice. The `type` field tells them apart.

**Why Membership and Participation exist.** A person's *role* in a group, and
whether they *attended* an initiative, are facts about the pair — they belong
to neither record alone. Someone can be a board member at one foundation and an
employee at another, with different dates. These two objects are hidden from
the nav bar (`showInNavigation` is off) because they're reached through related
lists on the records they connect.

**Why Interaction and Task are separate.** Interaction is past tense, Task is
future tense. Keeping them apart means "what do I owe someone today" is a list
view rather than a filter on a mixed pile of records.

**Person also has `primaryGroup`.** That duplicates what Membership stores, on
purpose: it's what list views and page headers show, so common screens don't
have to query the junction. Membership stays the full picture.

---

Next: [Objects](objects.md)
