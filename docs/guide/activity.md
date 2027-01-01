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

Whoever creates a task owns it, and the owner is the person it's assigned to. To hand a task to a colleague, ask an administrator. They see an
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

*Clicking a column header sorts by it. Clicking it again reverses the order.*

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
an address to send from.

1. Click **Write an email**.
2. Pick who it's **From**: one of your organization's addresses, or your own.
   When more than one account sends for you, your own address says which
   one, as **your address (via the account)**.
3. Check **To**: it starts with the record's email address. Type a name or an
   address to find people, then pick one with the arrow keys and Enter, or
   click it. People are found by any of their email addresses, such as their
   Alternate Email. You can also type or paste addresses: each becomes a chip
   when you type a comma or press Enter. Click a chip's **×** to take it off.
4. To send copies, click **Add Cc or Bcc**. People in **Bcc** get the email
   without anyone else seeing their address. An email can go to 50 addresses
   in all.
5. Write a **Subject** and **Message**. The message is in Markdown, a way of marking up plain text: `**bold**`,
   `*italic*`, `[a link](https://example.org)` and lines starting `- ` for a
   list. The box beside it shows how it will look. The buttons above the
   message add these for you: select words and click **B** for bold, **I** for
   italic, or the link button to make them a link, then type its address. Click
   a button again to take it off.
6. Click **Send**.

MissionFlow sends the message within a few seconds and lists it in the box
with its status: **waiting**, **sent**, or **failed**. Click one to read it
again, formatted as it was sent.

![An email listed on a person's page, opened to show its text](../images/record-emails.png)

Everyone who can see the record sees what was sent about it. Once the email is
sent, MissionFlow also saves it as an Email
[interaction](#log-a-call-email-or-meeting) on the person, so it shows in their
history with your calls and meetings.

Replies go to the From address's mailbox, or yours when you sent as yourself,
not into MissionFlow, so log anything that matters in them as an interaction
yourself.

If a message failed, ask an administrator: the send log on **Setup › Email**
says why, and can send it again.

---

Next: [Initiatives](initiatives.html)
