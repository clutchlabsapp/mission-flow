---
layout: home
title: MissionFlow
body_class: home
# How this page works: write plain markdown. The home layout turns it into
# the page's sections, by what each part holds.
#
# - Above the first "##" heading: the top of the page. The first picture is
#   the desktop screenshot, and its "-dark" copy shows in dark mode. The
#   second picture shows as a phone. A paragraph that starts with bold text
#   is shown smaller. The links in the last paragraph show as buttons.
# - A "##" section with "###" headings and lists: the tour. Each "###" is a
#   tab, and each list item is one step: bold title, text, then a picture.
# - A "##" section with "###" headings and no lists: cards. Each card is a
#   "###" heading, a picture, and text.
# - A "##" section with a code block: text beside the code.
# - A "##" section with pictures: text beside the pictures. With two
#   pictures, the second is shown over the right half of the first.
# - Any other "##" section: plain text.
---

# Help your mission, flow

MissionFlow keeps track of the details you need so that you can do the work you love. The open-source <abbr title="Constituent Relationship Manager">CRM</abbr>
that is simple to run, easy to use, and gives you powerful results that take your work to the next level.

You won't need a programmer or a database expert. You can run it for free, for as many users as you want, and on a server for your whole organization or as a desktop app on one computer.

### Built-in features

- Keep track of people's details, communications, and how they're connected
- Follow gifts and pledges from pledged to received
- Organize and track events and appeals
- Collect sign-ups, take payments, and generate PDFs with public forms
- Find and summarize what you need with views and dashboards
- Add your own objects, fields, formulas, roll-ups, and page layouts
- Use the app in English, Spanish, French, or Chinese, or add another language
- Secure your data with two-step sign-ins, encrypted fields, and a full history of changes
- Integrate with automation platforms like Windmill.dev, Power Automate, and Zapier
- [And much more](#features)

[Get started](/get-started/) [See the screens](#tour)

![A fundraising dashboard showing giving by stage](/docs/images/dashboard.png)
![The people list on a phone](/docs/images/phone-list.png)

## User experiences

MissionFlow gives each audience what it needs without being overwhelming

### Staff

- **The information you need at a glance**
  A person page shows their pronouns and how to say their name, their family, their gifts, the events they went to, and every call and email.
  ![A person's page, with their details, notes, and groups](/docs/images/person-detail.png)
- **Find and total what you need**
  Save a view of gifts from the last 30 days, summarize it by stage, and export it as a spreadsheet. The view counts from today, so it stays current by itself.
  ![A view of gifts summarized by stage, with totals](/docs/images/view-summary.png)
- **Your home page is your starting point**
  Your home page shows your tasks and the numbers you track. Your admin chooses what's on it for each role.
  ![A staff home page with a task form, a dashboard, and the tasks due next](/docs/images/home-page.png)
- **Field history, safety by default**
  Every change to a field is kept, with who made it and when. A deleted record goes to the recycle bin first.
  ![A record's history, showing each field change](/docs/images/record-history.png)

### Administrators

- **Customize to fit your model**
  Add a Volunteer Shift object with a date and a link to Person. Staff can use it on their next page load, and each person's page lists their shifts. If a change would break records you already have, MissionFlow refuses it and says why.
  ![The object manager, showing the fields and validation rules of Transactions](/docs/images/admin-object-builder.png)
- **Make the user experience work for you**
  Choose which fields show on each page, in what order, and in which section.
  ![The page layout builder for Person](/docs/images/admin-layout-builder.png)
- **Protect the data, protect your community**
  Set access by object, by field, and by who owns the record. Encrypt data by field in storage. Require two-step sign-in for a profile, so a stolen password isn't enough. Hand someone one part of Setup, such as Forms, without making them an administrator.
  ![A profile's access to each field](/docs/images/admin-profile-permissions.png)
- **Know who changed what when**
  The audit log keeps every change to objects and permissions, every sign-in, and every export.
  ![The audit log](/docs/images/admin-audit-log.png)

### Your community

- **Make forms to capture the information you need**
  A volunteer fills in a form from a link you send. There's no account to make and no password to forget. If you offer their language, the buttons and messages show in it.
  ![A Spring Gala registration form filled in for two guests](/docs/images/form-public.png)
- **Embed the form into your world**
  Put a form on your own site or a partner's, such as the venue for the Spring Gala.
  ![The same form on a venue's website](/docs/images/form-embed.png)
- **Take payments with a form**
  Someone booking seats at the Spring Gala fills in the form, then pays on PayPal's or Square's own page. MissionFlow never sees their card details.
  ![The payment settings of a form: Square, US dollars, and the total from the form](/docs/images/form-payment.png)
- **Confirmations and notifications**
  Each person can get a confirmation email from your organization's own email account. Staff work through the entries from New to Done.
  ![A form's entries, each with its status](/docs/images/form-entries.png)
- **Track interactions**
  Emails written from a person's page are saved there, so whoever helps them next can see what was said.
  ![The emails saved on a person's page](/docs/images/record-emails.png)

## Built-in Features {#features}

[Read the administrator guide](/docs/admin/)

### [Access rules](/docs/admin/access-rules.html)

![](/docs/images/access-rules.png)

Keep an object private, then share some of its records with a user group, such as active mentoring matches with your program specialists. Read only, or read and edit.

### [Dashboards](/docs/guide/dashboards.html)

![](/docs/images/dashboard-builder.png)

Charts, totals, and gauges, each built from a saved view.

### [Email from your own accounts](/docs/admin/email.html)

![](/docs/images/email-setup.png)

Send through Office 365, Gmail or Google Workspace, Amazon SES, or any SMTP server your organization already uses.

### [Encrypted fields](/docs/admin/fields.html#encrypted-fields)

![](/docs/images/admin-field-encrypted.png)

Store any text field scrambled in the database and its backups. People using the app see it as usual, if they're allowed to.

### [Files](/docs/guide/files.html)

![](/docs/images/record-files.png)

Attach files to any record, such as a signed agreement on a gift or a photo on a person, and open them in the browser. You choose the largest size, up to 25 MB.

### [Formulas and validation rules](/docs/admin/formulas.html)

![](/docs/images/formula-editor.png)

Formula fields work out a value from other fields, like a spreadsheet cell. Validation rules use the same language to stop a bad record from being saved.

### [Help inside the app](/docs/admin/help-pages.html)

![](/docs/images/help-tooltip.png)

These guides come with the app. Your admins can correct them, add your own procedures, and hide what your people don't need.

### [Importing](/docs/admin/importing.html)

![](/docs/images/admin-import.png)

Load a spreadsheet saved as CSV, from your old system or from a list you've kept by hand.

### [Languages](/docs/admin/languages.html)

![](/docs/images/language-spanish.png)

Each person reads the app in English, Spanish, French, or Chinese. Add any other language written left to right, and fill in its words on screen or in a spreadsheet. The Spanish, French, and Chinese were translated by machine, so have someone fluent check them first.

### [Payments on forms](/docs/admin/payments.html)

![](/docs/images/form-payment.png)

Charge a set price, an amount people choose, or a total the form works out, through your own PayPal or Square account. Refund a payment from the entry. Repeating payments, such as monthly gifts, aren't included.

### [PDFs of form entries](/docs/admin/forms.html#pdfs-of-entries)

![](/docs/images/form-entry-pdf.png)

Download an entry as a PDF, save it to a record's files, or attach it to the confirmation email so people get a copy of their answers.

### [Plugins](/docs/admin/plugins.html)

![](/docs/images/plugin-catalog.png)

Add what others have built, from a list in the app or by pasting the address of a git repository. You see everything a plugin adds and asks to do before you install it, including whether it can delete records. When a new release comes out, you see what would change before you update. You can turn a plugin off at any time.

### [Roll-ups](/docs/admin/fields.html#roll-ups)

![](/docs/images/rollup-editor.png)

Count or total related records on the record itself, such as the gifts a person gave this year. It updates when a gift changes, and views can filter and sort by it.

### [Scheduled jobs](/docs/admin/scheduled-jobs.html)

![](/docs/images/scheduled-jobs.png)

See what MissionFlow does in the background, such as sending email, and whether it worked. Choose when each job runs, such as every 15 minutes or every other Friday. Set your organization's time zone here, so "today" starts at your midnight.

### [Signing in](/docs/guide/getting-started.html#sign-in)

![](/docs/images/my-account.png)

Anyone can turn on two-step sign-in with an authenticator app. On a server with an encryption key, administrators always use it. Someone who forgets their password can reset it with a code sent by email, once you've connected an email account.

## Use your own name, logo, and colors

Set them once in Setup › Branding, for both light and dark mode. Your logo becomes the browser tab's icon too. Each person then picks light or dark from the top bar.

Every screen also works on a phone, including Setup. Our tests check screens for readable contrast and for the labels screen readers need.

[Read the branding guide](/docs/admin/branding.html)

![The people list in light mode](/docs/images/theme-light.png)
![The same list in dark mode](/docs/images/theme-dark.png)

## Install it on a server or one computer

On a server, MissionFlow is one program with the web app built in, run with Docker. It stores everything in one SQLite file unless you point it at a Postgres database.

For one office on one computer, install the desktop app on Windows or a Mac instead. It opens in its own window, backs itself up every day, and offers new versions as they come out. Forms there work only for people signed in on that computer. Most plugins work, except ones that need other services to reach them.

[Get started](/get-started/)

```sh
# With Docker, in an empty folder:
curl -o docker-compose.yml https://raw.githubusercontent.com/clutchlabsapp/mission-flow/main/docs/docker-compose.example.yml
docker compose up -d
# Then open http://localhost:8080 on that machine.
# For the prerelease, first see Get started.
```

## Integrate with your world

MissionFlow supports plugins as well as an events feed to make sure the tools you use have access to your data. Plugins not only allow you to bundle objects
and actions, but also to send data to external systems. Similarly the event feed allows external systems to subscribe to catch updates as they happen.

A plugin can also answer other systems at [a web address of its own](/docs/admin/plugins.html#turning-on-a-plugins-endpoints), once you turn it on. The Upcoming Events plugin lists your events for your
website. The AI Assistant Tools plugin lets an AI assistant look up records and, if you allow it, add tasks and notes. Neither is installed unless you choose it.

On a server, a plugin can also [receive webhooks](/docs/admin/plugins.html#receiving-webhooks), the calls another service makes when something happens there. If you write a plugin
for your signing service, for example, it can save each signed agreement on the person's record.

Tools like Windmill, Power Automate, or Zapier can follow every change to your records. Each save adds an event to a feed, allowing an automation to ask for
everything since the last event it read with one line of code:

```sh
# Everything that changed since the last event you read:
curl -H "Authorization: Bearer $TOKEN" \
  "https://crm.example.org/api/events?after=$CURSOR&limit=100"
```

With that <abbr title="Application Programming Interface">API</abbr> token the same automation can also write back, such as updating a record or creating
a task. The token itself is generated with the permissions of that user, allowing them to use it in other tools in a secure way.

[Read the integrations guide](/docs/integrations/)
