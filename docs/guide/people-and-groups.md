---
layout: "doc"
title: "People and groups"
source: "docs/guide/people-and-groups.md"
---

[Documentation](../) › [User guide](./)

# People and groups

Adding the people and organizations you work with, and connecting them.

## Add a person

1. Click **People**.
2. Click **New Person**.
3. Fill in **First Name** and **Last Name**. Both are required.
4. Add an **Email** or a **Phone**. One of the two is required unless you select
   **Do Not Contact**.
5. Set **Primary Group** if they belong to a family or organization: start
   typing and pick from the list. Leave it empty if they don't.
6. Set **Type**: Supporter, Volunteer, Staff, Board Member, Program
   Participant, or Other.
7. Click **Save**.

**Full Name** fills in by itself from the first and last name. You can't type
into it.

Emails must be unique, so two people can't share one. If someone already has
that address, MissionFlow refuses the save. Search People for the address
first, because you're probably about to create a duplicate.

![The new person form with first name, last name, email, phone, primary group and type](../images/person-new.png)

## Add a group

1. Click **Groups**.
2. Click **New Group**.
3. Enter the **Name**: a family name ("The Chen Family") or an organization
   name ("Bright Futures Foundation").
4. Choose the **Type**: Family, Household, Company, Foundation, Congregation,
   School, Government, Coalition, or Other. It's required.
5. Add contact details and an address if you have them.
6. Click **Save**.

Families and organizations are both Groups on purpose, because they behave the
same way here. Money comes from them, people belong to them, and the Type field
keeps them apart when you report.

## Connect a person to a group

Use this when someone belongs to more than one group, or when you want to
record their role and dates. A **Membership** is the link between the two.

1. Open the person or the group. Either works.
2. Scroll to the **Group Memberships** related list (on a group, it's called **People**).
3. Click **New**.
4. The person is already filled in. Pick the **Group**. If you started from the
   group, the group is filled in and you pick the **Person**.
5. Choose a **Role**: Member, Head of Household, Spouse / Partner, Child,
   Employee, Board Member, Volunteer, Program Officer, or Other.
6. Select **Primary** if this is their main group.
7. Add a **Start Date** and **End Date** if you know them.
8. Click **Save**.

MissionFlow gives each membership a number (MEM-1, MEM-2…) by itself.

To end a membership, open it from the related list with **View** and set an
**End Date**. Don't delete it, because a former board member is history worth
keeping.

![The Group Memberships related list on a person, showing two memberships and a New button](../images/related-list.png)

*Every related list has a **New** button that fills in the link back to this record.*

![The new membership form with the person already filled in](../images/membership-new.png)

*Starting from Mei Chen's page fills her in; you only pick the group and the role.*

## Connect two people

Use this for family ties, such as a parent and child, and for roles like an
emergency contact. A **Relationship** links the two people.

1. Open one of the people.
2. Scroll to the **Relationships** related list.
3. Click **New**.
4. The person is already filled in. Pick the **Related Person**.
5. Choose the **Relationship**: what the related person is to this person. To
   say Ben is Ana's child, start from Ana and choose Child.
6. Add a **Start Date** if you know it.
7. Click **Save**.

MissionFlow saves the other side for you, so Ana shows on Ben's page as Ben's
Parent. Changing either side changes both. When a relationship ends, set an
**End Date** on either side rather than deleting it.

## What a person's page shows

![A person detail page with fields at the top, then related lists, comments, emails, files and history](../images/person-detail.png)

*Fields first, then everything connected to this person: group memberships, relationships, transactions, initiatives, interactions, and tasks. Below those come comments, emails, files, and the record's history.*

## Edit or delete a record

1. Open the record.
2. Click **Edit**, change what you need, and click **Save**.

To delete, open the record and click **Delete**. MissionFlow asks you to
confirm.

MissionFlow refuses some deletes on purpose, to protect financial history.
Deleting a person who has transactions gives you *"Cannot delete: 1
Transactions still reference this record"*. If you really want to delete them,
delete or reassign those transactions first.

Other deletes take related records with them: deleting a person also deletes
their memberships, relationships, participations, and interactions, because those records mean
nothing on their own. Their tasks stay, with **Person** left blank.

---

Next: [Money](money.html)
