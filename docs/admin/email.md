---
layout: "doc"
title: "Email"
source: "docs/admin/email.md"
---

[Documentation](../) › [Administrator guide](./)

# Email

MissionFlow sends email through the accounts your organization already has. It
sends three kinds of email today:

- A **confirmation** to each person who fills in a [form](forms.html#confirmation-email).
- An **email written from a record**, from a [From address](#from-addresses)
  the writer's profile may use, or from the writer themselves.
- **Password emails**: a code for someone who
  [forgot their password](users-and-profiles.html#forgotten-passwords), and a note
  once it has changed. You choose
  [which account sends them](#choosing-who-sends-password-emails). They're
  in [the person's language](languages.html#sending-email-in-each-language).

An email written from a record can go to several people, with copies (Cc) and
blind copies (Bcc), up to 50 addresses in all. Its words can have **bold**,
*italic*, links and lists, and it goes out as formatted HTML with a plain-text
copy for mail apps that want one. Everything else is plain text to one person.
MissionFlow doesn't send newsletters or other bulk email.

**Setup › Email** holds the accounts that send, the From addresses people pick,
and the **send log** of every message.

![The email screen: two accounts, one ready and one waiting for its sign-in, and the send log](../images/email-setup.png)

## How sending works

A message never goes straight out. It waits in an **outbox** first, and a sender
running inside the server delivers it within a few seconds. So a slow or broken
email provider never makes anyone wait, and every message leaves a record.

If a send fails, the sender tries again after 1, 5, 30, and 120 minutes. After
the fifth failure it marks the message **failed**. Some failures aren't worth
retrying, so the sender marks them failed at once: an address the mail server
refuses, an account that's switched off or deleted, or a Microsoft or Google
sign-in that was withdrawn. **Send again** in the send log queues a failed
message once more, after you fix the cause.

A message can carry attachments, such as a [form entry's PDF](forms.html#pdfs-of-entries),
up to 15 MB in all. They wait in the outbox with the message, so a retry sends
the same file.

If the server stops in the middle of a send, the sender tries the message again
when the server next starts. There's no way to know whether the first try got
through, so in that rare case the person may get the email twice.

## Adding an account

An account is one address MissionFlow sends from, such as
`hello@yourorg.org`. You can add as many as you like. Each one has:

| Setting | What it does |
| --- | --- |
| **Name** | How people pick it, such as "Front desk" |
| **From address** and **From name** | What the person receiving it sees |
| **Provider** | Who delivers it. See below |
| **Profiles that may send from it** | People with these profiles can send through it from a plugin. Administrators always can |
| **People may send as themselves** | Offers each person, with a profile you pick, their own address as the From when they write an email. See [Sending as someone else](#sending-as-someone-else) |
| **On** | Deselect to stop all sending from it without deleting it |

A new account's own address is added to the [From addresses](#from-addresses),
for the same profiles.

MissionFlow encrypts passwords, keys, and sign-ins with the server's
`ENCRYPTION_KEY`, the same key as [encrypted fields](fields.html#encrypted-fields),
and never shows them again once saved. The server must have that key set before
you can save one. Leaving the password box blank when you change an account
keeps the one already saved.

**Send test** emails you (or an address you type) from the account, so you can
check it works. Watch the send log for the result.

## From addresses

The **From addresses** list holds what people pick as the From when they write
an email from a record. Each address is sent through an account, so one
mailbox can send as several addresses. For example, a Microsoft 365 account
signed in as `sender@yourorg.org` can send as `support@yourorg.org` and
`events@yourorg.org`.

| Setting | What it does |
| --- | --- |
| **From address** and **From name** | What the person receiving it sees |
| **Sent through** | The account that delivers it |
| **Profiles that may use it** | People with these profiles can pick it. Administrators always can |
| **On** | Deselect to stop offering it without deleting it |

Deleting an account deletes the From addresses sent through it. Installs from
before this list started with each account's own address on it, for the same
profiles.

## Sending as someone else

Whenever the From isn't the account's own mailbox, as with a From address or a
person sending as themselves, the email service must allow it. Set this up in
the service before you offer the address:

- **Office 365.** Give the account's mailbox the **Send As** permission on
  each address, or on each person's mailbox, in the Exchange admin center.
- **Gmail and Google Workspace.** Add each address under **Settings › Accounts
  › Send mail as** in the account's Gmail.
- **Amazon SES.** Verify each address, or the whole domain, in SES.
- **Twilio SendGrid.** Verify each address as a sender, or authenticate the
  domain.
- **SMTP server.** Ask whoever runs it. Many relays only send as their own
  domain.

Without it, the service refuses the message, which shows as **failed** in the
send log, or swaps the From for the account's own address.

## Choosing who sends password emails

Under the accounts, **Send password emails from** picks the account that sends
password reset codes, and the note that a password changed. Pick an address
people will recognize, such as your help desk's. An unexpected code from an
address they've never seen looks like a scam.

If you don't pick one, MissionFlow uses the first account by name that's on and
ready. It does the same while the account you picked is switched off or needs
its sign-in, so nobody is locked out in the meantime. The screen says which
account is standing in.

## Choosing a provider

| Provider | What you need |
| --- | --- |
| **SMTP server** | The server name, security, port, user name, and password |
| **Office 365** | An app registered with Microsoft: its client ID, client secret, and tenant ID, then a sign-in |
| **Gmail / Google Workspace** | An app registered with Google: its client ID and client secret, then a sign-in |
| **Amazon SES** | The AWS (Amazon Web Services) region, and SES (Simple Email Service) SMTP credentials |
| **Twilio SendGrid** | An API key that can send mail |

All five deliver over SMTP (Simple Mail Transfer Protocol), the standard way
mail servers talk. MissionFlow only ever sends a password over an encrypted
connection.

### SMTP server

Use this for any mail server that takes a user name and password. Ask whoever
runs it for the server name and port. **STARTTLS** on port 587 is the usual
choice, and **TLS** on port 465 is the older one. **None** sends without
encryption, and is only for a relay on your own network that needs no password.

### Office 365

Microsoft is ending password sign-in for sending mail, so MissionFlow signs in
the way Microsoft asks apps to. You do this once:

1. In the [Microsoft Entra admin center](https://entra.microsoft.com), go to
   **App registrations › New registration**. Name it "MissionFlow".
2. Under **Redirect URI**, choose **Web** and paste the redirect address shown
   on the new account in MissionFlow. It ends in
   `/api/admin/email/sign-in/callback`.
3. On the app's **Overview**, copy the **Application (client) ID** and the
   **Directory (tenant) ID**.
4. Under **Certificates & secrets › New client secret**, make a secret and copy
   its **Value**. Microsoft shows it only once. Note when it expires, because
   sending stops then, until you add a new one.
5. Under **API permissions › Add a permission › APIs my organization uses**,
   find **Office 365 Exchange Online**, then **Delegated permissions**, and
   add **SMTP.Send**.
6. Make sure the mailbox may send by SMTP: in the Microsoft 365 admin center,
   open the user, then **Mail › Manage email apps**, and select **Authenticated
   SMTP**.

Then, in MissionFlow, add the account with that client ID, tenant ID, and
secret, save it, and click **Sign in**. Sign in as the mailbox it should send
from and accept the permissions. You come back to the email screen, and the
account shows **Ready**.

If the person who signed in isn't the from address, MissionFlow sends as the
person who signed in, and shows "signed in as" beside the account. To send as
a shared mailbox, give that person **Send As** permission on it in Exchange.

### Gmail and Google Workspace

1. In the [Google Cloud console](https://console.cloud.google.com), make a
   project, then open **APIs & Services › OAuth consent screen**. For a
   Workspace organization choose **Internal**, so only your own people can
   sign in.
2. Under **Credentials › Create credentials › OAuth client ID**, choose
   **Web application**. Under **Authorized redirect URIs**, paste the redirect
   address shown in MissionFlow.
3. Copy the **Client ID** and **Client secret**.

Add the account in MissionFlow, save it, and click **Sign in**. Sign in as the
mailbox it should send from and allow access. Google asks for full access to
Gmail because that's the only permission that allows sending by SMTP. MissionFlow
uses it only to send.

Gmail limits how much one mailbox sends: about 2,000 messages a day for
Workspace, and 500 for a personal account.

### Amazon SES

1. In the SES console, verify your sending domain, or at least the from
   address. A new SES account can only send to verified addresses until you
   ask AWS to lift that limit.
2. Under **SMTP settings › Create SMTP credentials**, make a user. Copy its
   **SMTP user name** and **SMTP password**. These aren't your AWS access
   keys.

Add the account with the region you verified in, such as `us-east-1`, and those
credentials.

### Twilio SendGrid

1. Verify your sender or domain under **Settings › Sender Authentication**.
2. Under **Settings › API Keys**, make a key with **Mail Send** access.

Add the account with that key. MissionFlow fills in the rest.

## Getting mail delivered

Sending is the easy part. Landing in the inbox rather than the spam folder is
the hard part, and it depends on your domain's settings, not on MissionFlow.
Whoever manages your domain's DNS (Domain Name System) settings should check
these three records for each domain you send from:

| Record | What it says |
| --- | --- |
| **SPF** (Sender Policy Framework) | Which servers may send mail for your domain. It must include your provider, such as `include:spf.protection.outlook.com` for Office 365, `include:_spf.google.com` for Gmail, `include:amazonses.com` for SES, or `include:sendgrid.net` for SendGrid |
| **DKIM** (DomainKeys Identified Mail) | A signature your provider adds, which proves nobody changed the mail. Each provider shows you the records to add when you set up the domain |
| **DMARC** (Domain-based Message Authentication, Reporting, and Conformance) | What other servers should do with mail that fails SPF or DKIM. Start with `v=DMARC1; p=none; rua=mailto:you@yourorg.org` and tighten it once reports look clean |

Gmail and Yahoo refuse or bury mail from domains without these. Send yourself
a test and look at the message's details ("Show original" in Gmail). SPF,
DKIM, and DMARC should each say **PASS**.

## Limits worth knowing

- **Sending limits.** Every provider caps how much you send per day or per
  second. Messages over the limit fail and the sender tries them again later,
  which can delay them by hours.
- **Bounces.** When an address doesn't exist, the provider sometimes accepts
  the message first and reports the bounce later by email to the from address.
  MissionFlow doesn't read those reports, so a message marked **sent** has
  reached the provider, not necessarily the person. Keep an eye on the from
  address's inbox.
- **Replies.** Replies go to the from address's mailbox, not into MissionFlow.
  An email sent as a person goes to that person's own mailbox.
- **Bulk email law.** Newsletters and appeals need an unsubscribe link and a
  record of consent (under the CAN-SPAM Act in the US, and the General Data
  Protection Regulation in Europe). MissionFlow's email is for one-to-one
  messages and confirmations only. Use a separate service for bulk mail.

## The send log

The send log on **Setup › Email** lists every message, newest first, with its
status:

| Status | Meaning |
| --- | --- |
| **queued** | Waiting to go, for the first time or to be tried again. It shows the time of the next try |
| **sending** | Being handed to the provider now |
| **sent** | The provider accepted it |
| **failed** | The sender gave up. Open it to see why, fix the cause, then **Send again** |

Password reset emails are in the log, but never the code or the link, so nobody
can read one there and use it. A reset email that hasn't gone out within an hour
is dropped, because the person has likely asked again or given up.

Open a message to read it, see the error if it failed, and follow a link to the
record or form it came from. Each record also lists the emails sent about it.
See [Activity](../guide/activity.html#email-someone-from-a-record).

## What MissionFlow records

MissionFlow saves every email that goes out as an **Interaction** of type
Email, on the person it went to. Its subject is the email's subject, and its
summary holds the address and the text.

- An email written from a person's record goes on that person. The summary
  lists its copies too, but not its blind copies.
- Any other email, such as a form confirmation, goes on the person whose email
  address matches the recipient. If several people share it, it goes on the
  one added first.
- An email written from another record, such as a group, is also linked to
  that record when Interactions have a lookup to it.
- An email with no person and no record to link, such as a test to your own
  address, isn't saved as an Interaction.

MissionFlow saves the Interaction once the email is sent, and doesn't save one
for a failed email. It belongs to whoever sent the email. A form confirmation
belongs to whoever made the form.

The [audit log](audit-log.html) records adding, changing, deleting, and signing
in an account. The send log keeps every message, including its text, for as
long as the database does. Deleting an account keeps the messages sent from
it.

---

Next: [Scheduled jobs](scheduled-jobs.html)
