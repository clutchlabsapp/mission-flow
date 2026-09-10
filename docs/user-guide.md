# User Guide

How to do the things you'll do every day. Each section stands on its own —
start at whichever one matches what you're trying to get done.

**Records and people**
- [Sign in](#sign-in)
- [What's in the left nav](#whats-in-the-left-nav)
- [Add a person](#add-a-person)
- [Add a group](#add-a-group)
- [Connect a person to a group](#connect-a-person-to-a-group)
- [Edit or delete a record](#edit-or-delete-a-record)

**Money**
- [Record a pledge](#record-a-pledge)
- [Mark a pledge as received](#mark-a-pledge-as-received)
- [Record money going out](#record-money-going-out)

**Activity**
- [Log a call, email or meeting](#log-a-call-email-or-meeting)
- [Create a task](#create-a-task)
- [See what's due](#see-whats-due)

**Initiatives**
- [Set up an initiative](#set-up-an-initiative)
- [Track who's coming](#track-whos-coming)

**Finding things**
- [Search and sort a list](#search-and-sort-a-list)
- [Build a report](#build-a-report)
- [Export a report to a spreadsheet](#export-a-report-to-a-spreadsheet)

**When something goes wrong**
- [The app won't let me save](#the-app-wont-let-me-save)
- [I can't see or change a record](#i-cant-see-or-change-a-record)

---

## Sign in

1. Open the address your administrator gave you.
2. Enter your email and password.
3. Select **Sign in**.

You stay signed in for two weeks unless you sign out. **Sign out** is at the top
right.

Forgotten your password? There's no self-service reset — ask an administrator to
set a new one.

---

## What's in the left nav

**Objects** — the records you work with:

| | |
| --- | --- |
| **People** | Individuals |
| **Groups** | Families, households, companies, foundations, agencies |
| **Initiatives** | Appeals, events, drives, grant cycles |
| **Transactions** | Money in and out, from pledge to received |
| **Interactions** | Calls, emails, meetings and notes that already happened |
| **Tasks** | Things that still need doing |

**Reports** — saved lists you can filter and export.

**Setup** appears only if you're an administrator.

You won't find Memberships or Participations in the nav. They connect two
records together, so you create them from the record they belong to — see
[Connect a person to a group](#connect-a-person-to-a-group).

---

## Add a person

1. Select **People**.
2. Select **New Person**.
3. Fill in **First Name** and **Last Name** — both required.
4. Add an **Email** or a **Phone**. One of the two is required unless you tick
   **Do Not Contact**.
5. Set **Primary Group** if they belong to a family or organization: start
   typing and pick from the list. Leave it empty if they don't.
6. Set **Type** — Supporter, Volunteer, Staff, Board Member, Program
   Participant or Other.
7. Select **Save**.

**Full Name** fills in by itself from the first and last name. You can't type
into it.

Emails must be unique. If someone already has that address, the save is refused
— search People for the address first; you're probably about to create a
duplicate.

---

## Add a group

1. Select **Groups**.
2. Select **New Group**.
3. Enter the **Name** — a family name ("The Chen Family") or an organization
   name ("Bright Futures Foundation").
4. Choose the **Type**: Family, Household, Company, Foundation, Congregation,
   School, Government, Coalition or Other. Required.
5. Add contact details and an address if you have them.
6. Select **Save**.

Families and organizations are both Groups on purpose — they behave the same
way here. Money comes from them, people belong to them, and the Type field
keeps them apart when you report.

---

## Connect a person to a group

Use this when someone belongs to more than one group, or when you want to
record their role and dates. A **Membership** is the link between the two.

1. Open the person (or the group — either works).
2. Scroll to the **Groups** related list (on a group, it's called **People**).
3. Select **New**.
4. The person is already filled in. Pick the **Group** — or the other way round
   if you started from the group.
5. Choose a **Role**: Member, Head of Household, Spouse / Partner, Child,
   Employee, Board Member, Volunteer, Program Officer or Other.
6. Tick **Primary** if this is their main group.
7. Add a **Start Date** and **End Date** if you know them.
8. Select **Save**.

The membership number (MEM-1, MEM-2…) is assigned automatically.

To end an affiliation, open the membership from the related list with **View**
and set an **End Date**. Don't delete it — a former board member is history
worth keeping.

---

## Edit or delete a record

1. Open the record.
2. Select **Edit**, change what you need, and select **Save**.

To delete, open the record and select **Delete**. You'll be asked to confirm.

Some deletes are refused on purpose. Deleting a person who has transactions
gives you *"Cannot delete: 1 Transactions still reference this record"* —
financial history is protected. Delete or reassign those transactions first, if
that's really what you want.

Other deletes take related records with them: deleting a person also deletes
their memberships and participations, because those records mean nothing on
their own.

---

## Record a pledge

A pledge is money someone has promised but not sent. Record it now so it shows
up in your forecast, then update it when the money arrives.

1. Open the person or group who made the pledge.
2. In the **Transactions** related list, select **New**.
3. Leave **Direction** as *Incoming*.
4. Enter the **Amount**.
5. Set **Stage** to **Pledged**.
6. Set the **Date** — the date of the promise.
7. Under Attribution, set the **Initiative** if this came from an appeal or
   event.
8. Set **Restriction** if the money is earmarked: Unrestricted, Program
   Restricted, Capital or Endowment.
9. Select **Save**.

The transaction number (TXN-1, TXN-2…) is assigned automatically.

**The stages, in order:** Pledged → Committed → Received. *Pledged* is a verbal
promise; *Committed* is signed or otherwise firm; *Received* is money in hand.
*Refunded* and *Declined* are the two ways it can end instead.

Every transaction needs either a person or a group. Starting from their record
fills that in for you.

---

## Mark a pledge as received

1. Open the transaction — from the person's or group's **Transactions** related
   list, select **View**.
2. Select **Edit**.
3. Change **Stage** to **Received**.
4. Update the **Date** to the date the money arrived.
5. Set the **Method**: Cash, Check, Card, Bank Transfer, Stock, In Kind or
   Other.
6. Put the check or receipt number in **Reference**.
7. Select **Save**.

Update the existing record rather than creating a second one — otherwise the
same gift is counted twice, once as a pledge and once as a receipt.

---

## Record money going out

Grants you pay, stipends, refunds — same object, opposite direction.

1. Select **Transactions**, then **New Transaction**.
2. Set **Direction** to **Outgoing**.
3. Enter the **Amount** and **Date**.
4. Set **Stage**: *Committed* when you've promised it, *Received* once it's
   paid.
5. Set the **Person** or **Group** you're paying.
6. Select **Save**.

When you report on income, filter on Direction *equals* Incoming — otherwise
outgoing money is added to your totals.

---

## Log a call, email or meeting

Interactions are things that already happened. Log them so the next person to
pick up the relationship knows where it stands.

1. Open the person, group or initiative it concerned.
2. In the **Interactions** related list, select **New**.
3. Enter a **Subject** — short and specific, e.g. "Thank-you call for spring
   gift".
4. Choose the **Type**: Call, Email, Meeting, Note or Event.
5. Set the **Date** it happened.
6. Write what came of it in **Summary**.
7. Select **Save**.

If it hasn't happened yet, it's a [task](#create-a-task), not an interaction.

---

## Create a task

1. Open the person, group or initiative it relates to — or select **Tasks** for
   one that stands alone.
2. In the **Tasks** related list, select **New**.
3. Enter the **Subject**: what needs doing.
4. Leave **Status** as *Open*.
5. Set the **Priority** and a **Due Date**.
6. Select **Save**.

The task belongs to whoever created it, and the owner is the assignee. To hand
a task to a colleague, ask an administrator — they see an **Owner** picker at
the top of the edit form.

As work progresses, edit the task and move **Status** to *In Progress*,
*Waiting*, *Done* or *Cancelled*. Mark tasks Done rather than deleting them;
the record of what was handled is often the useful part.

---

## See what's due

1. Select **Tasks**.
2. Select the **Due Date** column header to sort by date. Select it again to
   flip the order.

For a saved view you can come back to — "my open tasks, soonest first" — build
it as a [report](#build-a-report) with a filter of Status *equals* open.

---

## Set up an initiative

An initiative is anything you want to attribute results to: an appeal, an
event, a membership drive, a grant cycle.

1. Select **Initiatives**, then **New Initiative**.
2. Enter the **Name**, e.g. "Spring Appeal 2026".
3. Choose the **Type**: Appeal, Event, Membership Drive, Grant Cycle, Volunteer
   Drive, Advocacy or Other.
4. Set **Status** — start at *Planned*, move to *Active* when it launches.
5. Set the **Start Date** and **End Date**.
6. Enter a **Goal Amount** if you're raising money.
7. Use **Parent Initiative** to nest this inside a bigger one — a gala inside
   an annual campaign, say.
8. Select **Save**.

Once it exists, attribute transactions to it by setting **Initiative** on each
one. The initiative's page then lists every transaction and participant
attached to it.

---

## Track who's coming

A **Participation** records one person's involvement in one initiative,
including the fact that they were asked and said no.

1. Open the initiative.
2. In the **Participants** related list, select **New**.
3. The initiative is already filled in. Pick the **Person**.
4. Set the **Status**: Invited, Registered, Attended, Declined or No Show.
5. Set the **Date**.
6. Select **Save**.

Update the status as things change — Invited becomes Registered becomes
Attended. Keeping the Declined and No Show records is the point: next year's
invitation list is better for knowing who didn't come.

---

## Search and sort a list

1. Select any object in the left nav.
2. Type in the **Search** box to filter as you type. Search matches the
   record's name. On People it matches email, phone and notes as well, because
   their name is calculated from other fields.
3. Select a column header to sort by it; select it again to reverse.
4. Use **Previous** and **Next** at the bottom to move through pages of 25.

Search doesn't cover every field. To find records by amount, date, stage or any
other field, use a [report](#build-a-report).

---

## Build a report

Say you want every gift over $1,000 received this spring.

1. Select **Reports**, then **New Report**.
2. Name it — "Spring gifts over $1,000".
3. Choose the **Object**: Transactions.
4. Under **Columns**, tick what you want to see and untick what you don't —
   the first few are ticked for you. For this report: Transaction Number,
   Amount, Stage, Date, Person.
5. Under Filters, select **Add filter** three times and set:
   - Amount — *at least* — 1000
   - Stage — *equals* — received
   - Date — *at least* — 2026-03-01
6. Select **Preview** to check the rows before saving.
7. Under Sort & limit, select **Add sort**, choose Amount, Descending.
8. Select **Save**.

**Filter logic.** Filters are combined with AND by default. To express *this
and either of those*, type the logic in the box beside **Add filter**, using
each filter's number:

```
1 AND (2 OR 3)
```

**Filters worth knowing:** *contains* and *starts with* for text, *includes*
for multi-select fields, *is blank* / *is not blank* for finding gaps — like
People with no email.

A report shows only records you're allowed to see, so your row count may differ
from a colleague's on the same report.

---

## Export a report to a spreadsheet

1. Open the report from **Reports**.
2. Select **Export CSV**.
3. Open the downloaded file in Excel, Numbers or Google Sheets.

The export contains the rows currently shown, so widen the row limit in the
report first if you need everything.

---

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

---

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
