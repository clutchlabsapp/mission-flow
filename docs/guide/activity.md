---
layout: "doc"
title: "Activity"
source: "docs/guide/activity.md"
---

[Documentation](../) › [User guide](./)

# Activity

Logging what happened, and tracking what still needs doing.

## Log a call, email, or meeting

Interactions are things that already happened. Log them so the next person to
pick up the relationship knows where it stands.

1. Open the person, group, or initiative it was about.
2. In the **Interactions** related list, click **New**.
3. Enter a **Subject**. Keep it short and specific, such as "Thank-you call for
   spring gift".
4. Choose the **Type**: Call, Email, Meeting, Note, or Event.
5. Set the **Date** it happened.
6. Write what came of it in **Summary**.
7. Click **Save**.

If it hasn't happened yet, it's a [task](#create-a-task), not an interaction.

![The new interaction form with subject, type, date, related records and summary](../images/interaction-new.png)

## Create a task

1. Open the person or group it relates to. For a task about an initiative, or
   one that stands alone, click **Tasks** in the left nav.
2. In the **Tasks** list, click **New**. For a task about an initiative, pick
   it in **Initiative**.
3. Enter the **Subject**: what needs doing.
4. Leave **Status** as *Open*.
5. Set the **Priority** and a **Due Date**.
6. Click **Save**.

The task belongs to whoever created it, and the owner is the person it's
assigned to. To hand a task to a colleague, ask an administrator. They see an
**Owner** picker at the top of the edit form.

As work moves on, edit the task and move **Status** to *In Progress*,
*Waiting*, *Done*, or *Cancelled*. Mark tasks Done rather than deleting them,
because the record of what was handled is often the useful part.

## See what's due

1. Click **Tasks**.
2. Click the **Due Date** column header to sort by date. Click it again to
   flip the order.

For a saved list you can come back to, such as "my open tasks, soonest first",
build a [view](finding-and-summarizing.html#make-your-own-view) with a filter of
Status *equals* Open.

![The Tasks list sorted by due date, showing status, priority and related people](../images/tasks-list.png)

*Selecting a column header sorts by it. Selecting it again reverses the order.*

## Comment on a record

Every record has a **Comments** box near the bottom of its page, for notes
between colleagues: "Called back, she wants the gala date".

1. Type your comment.
2. To link another record, type **@** and the start of its name, then pick it
   from the list. It shows as a link in the comment.
3. Click **Post**, or press Ctrl+Enter.

A comment that mentions a record also appears in that record's comments, marked
"mentioned this on" with a link back. You can delete your own comments, and
administrators can delete anyone's.

## Email someone from a record

Records show an **Emails** box when your administrator has given your profile
an email account to send from.

1. Click **Write an email**.
2. Pick the account it goes **From**.
3. Check **To**: it starts with the record's email address, and offers the
   others it has.
4. Write a **Subject** and **Message**. Email is plain text.
5. Click **Send**.

MissionFlow sends the message within a few seconds and lists it in the box
with its status: **waiting**, **sent**, or **failed**. Click one to read it
again.

![An email listed on a person's page, opened to show its text](../images/record-emails.png)

Everyone who can see the record sees what was sent about it. Once the email is
sent, MissionFlow also saves it as an Email
[interaction](#log-a-call-email-or-meeting) on the person, so it shows in their
history with your calls and meetings.

Replies go to the account's own mailbox, not into MissionFlow, so log anything
that matters in them as an interaction yourself.

If a message failed, ask an administrator: the send log on **Setup › Email**
says why, and can send it again.

---

Next: [Initiatives](initiatives.html)
