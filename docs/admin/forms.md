---
layout: "doc"
title: "Forms"
source: "docs/admin/forms.md"
---

[Documentation](../) › [Administrator guide](./)

# Forms

**Setup › Forms** builds pages that anyone with the link can fill in: a
volunteer sign-up, an event registration, an application. Nobody needs an
account. Each filled-in form is an **entry**, kept with its form and moved
through the form's own statuses, such as *New*, *In review*, and *Done*.

Entries aren't records of an object. Only administrators see them, unless a
form's [access rules](#who-sees-entries) share them with user groups. A form reaches records
in one place only: a [record lookup](#record-lookups) question, which saves the
ID of the record picked.

![A gala registration form, filled in for two guests, with each ticket and the total worked out](../images/form-public.png)

*What people see: each guest is a row, and the form works out the tickets and
total as they type.*

## Making a form

| Setting | What it does |
| --- | --- |
| Name | What the form is called on the Forms list |
| Link | The form is at `/f/` followed by this, such as `/f/volunteer`. Lowercase letters, numbers, and dashes. Changing it breaks links already shared |
| Open | Deselect to stop taking entries. The link then says the form is closed |
| Title, Introduction | The heading and the words under it |
| Button wording, Message after sending | Default to *Submit* and *Thank you. Your entry has been received.*, in the visitor's [language](languages.html) |

![The form builder: name and link, what people see, the first question, and a live preview](../images/form-builder.png)

*The builder, with a preview that follows the form's rules as you fill it in.*

## Questions

Each question has:

| Setting | What it does |
| --- | --- |
| Question | The wording people see |
| Kind of answer | Short answer, paragraph, email, phone, web address, number, amount of money, percent, checkbox, date, date and time, pick one, pick several, repeating rows, calculated, or record lookup |
| Name | What the answer is stored under and what formulas call it. Made from the wording. It's fixed once saved, so entries already in keep their answers |
| Help text | A hint beside the question |
| Hidden | No, Yes, or Formula: keeps the question off the page. See [Hidden and required](#hidden-and-required) |
| Required | No, Yes, or Formula: must be answered. A required checkbox must be selected, as in *I agree to the terms* |
| Default | None, Value, or Calculation: what the question starts with. See [Defaults](#defaults) |
| Width, Start a new row | Where it sits on the page. See [Layout](#layout) |

MissionFlow checks answers the way it checks [fields](fields.html): an email
must look like one, a number must be a number, and a choice must be on the
list. Each problem shows beside its question right away.

Once a form has entries, a saved question's kind of answer can't change.

### Repeating rows

A *repeating rows* question collects a list, such as each child's name and
age. Choose what each row asks, and the most rows allowed (200 at most). Each
row field has a label and a name, like a question. The name is what formulas
call it, and it's fixed once saved. MissionFlow drops a row left blank. The
answers are kept inside the entry, as one list.

### Calculated

Nobody answers a *calculated* question. The form works it out from the other
answers, such as a total. Give it a [formula](formulas.html) and say what it
shows as: a number, an amount of money, a percent, text, yes or no, or a date.
Money is rounded to the cent.

| Formula | Works out |
| --- | --- |
| `IF(member, 0, 25)` | A fee of 25, or nothing for members |
| `COUNT(tickets)` | How many rows of *Tickets* were filled in |
| `SUM(tickets.cost)` | The total of the *Cost* column of *Tickets* |
| `SUM(tickets.cost) * (1 - discount / 100)` | That total, less a discount |

A repeating question's row fields can be calculated too, from the same row:
`seats * 12.5` gives each row its own cost, and `SUM(tickets.cost)` adds them
up. A row's calculation can also read the questions people answer, but not
other calculated questions. A calculated question can read the calculated
questions above it.

Calculations, defaults, and hidden-when or required-when rules can also read
fields of a record picked in a [lookup](#record-lookups), when the lookup
lets them: `seats * product.price` reads the *Price* of the product picked.

People see each calculation update as they type. The server works it out
again when the entry is sent, ignoring anything sent for it, and saves the
result with the entry. If a calculation can't be worked out, such as one
dividing by zero, it's left blank.

### Hidden and required

Every question, and every field of a repeating question's rows, has a
**Hidden** and a **Required** setting, each on its own line: *No*, *Yes*, or
*Formula*. Choosing *Formula* opens a box to write a [formula](formulas.html)
that decides as the other answers change. Click the formula to change it.

| Hidden when | Hides the question while |
| --- | --- |
| `NOT(hasChildren)` | The *Has children* box is not selected |
| `size <> 'L'` | *Size* is anything but L |
| `total < 100` | The calculated *Total* is under 100 |
| `COUNT(children) <= 2` | Two or fewer rows of *Children* are filled in |

| Required when | Must be answered while |
| --- | --- |
| `wantsCall` | The *Call me* box is selected |
| `age < 18` | *Age* is under 18 |

A formula on a row's field reads that row's fields and the questions people
answer. On a *Children* row, `NOT(attending)` hides a field until that child's
*Attending* box is selected. A formula that can't be worked out counts as *No*.

**What a hidden question saves.** Only its default, or its calculation, never
anything typed into it. So a hidden question with a default tags every entry,
such as *Source: website*, and a hidden calculation still saves its result.
If someone types into a question that's then hidden, MissionFlow drops what
they typed. Hiding a question can hide the questions whose formulas read it.

### Defaults

Every question and row field, apart from calculated ones and repeating rows,
has a **Default**:

| Default | The question starts with |
| --- | --- |
| None | Nothing |
| Value | A fixed answer, entered with the question's own control, such as *USA* |
| Calculation | What a [formula](formulas.html) over the other answers works out, such as `billingAddress` |

A calculated default follows the answers it reads: *Shipping address*
defaulting to `billingAddress` changes as the billing address is typed. It
reads what a hidden-when formula on the same question could.

A default holds only until the person changes the question. Once they type
in it, even if they then empty it, it keeps what they entered and stops
following the formula. A hidden question always holds its default.

### Prefill links

A link can fill the form in before it opens. Add `?entry=` and a JSON object
of answers, keyed by each question's API name. Encode the JSON for a web
address (URL-encode it):

```
/f/weekly-order?entry={"customer":"C-17","note":"Back door","lines":[{"product":"<record id>","mon":4},{"product":"<record id>"}]}
```

- A prefilled answer takes the place of the question's default, hidden
  questions included. So a hidden *Customer* can be set per link, and every
  entry from that link saves it.
- A repeating rows question takes a list of rows, each an object keyed by
  row field names. The form opens with those rows, which people can change,
  remove, or add to. A row field the link leaves out takes its own default.
- A lookup takes a record's ID. The form shows the record's name, if the
  lookup's rules offer that record.
- The form always works out calculated questions, and never takes them from
  the link. It ignores blank answers and answers of the wrong kind.
- What people type wins over the link, apart from hidden questions, which
  they cannot change.

Anyone can edit a link, so a prefilled hidden answer is no more trusted than
a typed one. Don't use one to grant anything.

### Encrypted answers

You can select **Store encrypted** on text-like questions and row fields, just
as an object's fields can be [encrypted](fields.html#encrypted-fields). Text-like means
short answers, paragraphs, emails, phone numbers, and web addresses. Their
answers are stored encrypted in the entry and in the event feed. Administrators
reading entries, and the event feed, see them as usual. Rules, calculations,
and defaults still read the answer while someone fills in the form.

The server needs `ENCRYPTION_KEY` set first. Until then the box is turned off.
Selecting or deselecting it rewrites the entries already in when you save the
form. [Changing the key](fields.html#changing-the-key) re-encrypts form answers
too.

## Layout

Each question takes a **width** of its row: a quarter, a third, a half, two
thirds, three quarters, or the whole row. Questions sit side by side until a
row is full, then wrap. Select **Start a new row** to begin a row with a
question even if the one before has room. On a phone, every question takes
the whole row.

Row fields of a repeating question have widths too, laid out inside each row.

The **Preview** under the questions shows the form as people will see it, and
follows its formulas as you fill it in. Nothing typed into the preview is
saved.

## Record lookups

A **record lookup** question picks a record, such as the site someone
volunteers at or the church that referred them. Choose:

| Setting | What it does |
| --- | --- |
| Records of | The object to pick from. Fixed once the form has entries |
| Only offer records where | Rules on the record's own fields. See below. With no rules, it offers every record |
| Show each choice as | The fields that label each choice, such as *Name* and *City*. With none selected, it shows the record's name |
| Formulas can read | The fields of the picked record the form's formulas may read. See below |

Both field lists are a box of checkboxes with a search above it, the same in
a question and in repeating rows.

**Edit filter** opens a box of numbered rules. Each rule picks a field of the
record, a comparison (*equals*, *contains*, *is at least*, *is blank*, and so
on, as suits the field), and what to compare with: a fixed value, or **an
answer** on this form, so the list follows what was picked. *Type equals the
answer to Kind* offers only records of the kind picked above.

Every rule must hold, unless **Rule logic** says otherwise, by rule number:
`(1 OR 2) AND 3`, or `1 AND NOT 2`. The logic must use every rule. A rule
comparing with an answer left blank matches only records with that field
blank.

People type part of a name and pick from what matches, up to 25 at a time.
The form searches once they pause typing, not on every letter.
The form shows only records the filter lets through, and only the fields
selected to label them. Nothing else about the records leaves the server.
Encrypted fields can't label a choice.

A lookup on a **private** object, one whose
[sharing model](permissions.html#layer-3-record-ownership) lets only a record's
owner see it, offers records only to people who are signed in:

- Someone signed in is offered the records they own, and the ones an
  [access rule](access-rules.html) shares with one of their user groups. Their
  profile needs Read on the object.
- A visitor who isn't signed in is offered none, and a record sent in anyway
  is refused.

The builder says so under **Records of**. The form still reads the records as
the system, so its filters and labels work even on a field the person's
profile hides. They see only the labels and fields the form chooses.

The entry saves the record's ID, and the entries screen shows its name, linked
to the record. When the entry is sent, the server checks the record again. If
it's gone, or the filter no longer lets it through given the other answers,
the form asks the person to choose again.

A row of a repeating rows question can have a lookup too, such as the
partner each visit was with. Its rules can also compare with that row's
answers: *Type equals this row's Kind* offers only records of the kind picked
in the same row. Each row is checked on its own when the entry is sent.

### Reading the picked record

Select fields under **Formulas can read**, and the form's formulas can read
them by the lookup's name and the field's name: `product.price`,
`customer.discount`. A bakery order can price each row from the product
picked in it, and take the customer's discount off every row:

| Row calculation | Works out |
| --- | --- |
| `mon * product.price` | Monday's quantity at the product's price |
| `mon * product.price * (1 - customer.discount / 100)` | The same, less the customer's discount |

- A question's formulas read what the lookup questions let them.
- A row's formulas read what the lookups in that row let them, and what the
  form's lookup questions do. A row field with the same name as a question
  hides that question in the row.
- Nothing picked reads as blank, and blank counts as 0 in sums.
- The server reads the picked records itself when the entry is sent, so the
  saved result uses their current values, whatever the page showed.

The server sends the selected fields of each choice to the page, so anyone
filling in the form can see them. Select only what people may see. You can't
select encrypted fields.

## Putting a form on another site

A form can sit on any web page, such as your own website, as well as at its
own link. Open the form, and under **Put it on another site** pick a look and
copy the code. Paste it into the page where the form should appear:

```html
<div data-mission-flow-form="gala"></div>
<script src="https://crm.example.org/embed/form.js" async></script>
```

![Put it on another site: a choice of look, the code to paste, and Copy the code](../images/form-embed-code.png)

The form is drawn into the page itself, not in a frame, so it's as wide as
the space you give it, and it grows as people add rows. Entries arrive in
MissionFlow as they do from the form's link.

There are two looks:

- **MissionFlow's look** keeps the styling the form has at its own link,
  with your accent color from Branding. It's sealed off from the page, so
  the page's styles don't change it, and it doesn't change the page.
- **The site's own look** (`data-style="page"`) brings no fonts, colors, or
  borders of its own, so the page's styles apply. It keeps only what the
  form needs to work: questions side by side where you set a width, and the
  lookup list and help bubbles floating over the form. Its inputs and
  buttons carry Bootstrap's class names (`form-control`, `form-select`,
  `btn`, `btn-primary`, `alert`), so a site built on Bootstrap styles it with
  no extra work. Any other site can style those classes, or the whole form
  through `.mf-embed`.

![The same form on a venue's website, in MissionFlow's look and in the site's own look](../images/form-embed.png)

A few more settings go on the `div`:

| Setting | What it does |
| --- | --- |
| `data-prefill` | Fills the form in, with the same JSON as a [prefill link](#prefill-links). |
| `data-theme="dark"` | Draws MissionFlow's look in its dark colors. |

An `?entry=` on the page's own address fills the form in too, so prefill
links work on your site as well. The script can go anywhere on the page, once
for any number of forms. A page that adds a form after loading, such as a
single-page app, calls `MissionFlow.embedForms()` to draw it.

Any site can show the form, because anyone can copy the code, just as anyone
can share its link. To stop it, deselect **Open**.

## Confirmation email

A form can email each person who fills it in, at the address they gave, once
their entry is saved. Under **Confirmation email**, select **Email a confirmation
to the person who fills it in**, then choose:

| Setting | What it does |
| --- | --- |
| **Send from** | The [email account](email.html) it comes from |
| **Send to the answer to** | The form's Email question. It can be encrypted |
| **Subject** and **Message** | The email itself, in plain text |
| **Attach a PDF of their answers** | Adds a [PDF of the entry](#pdfs-of-entries) to the email |

Everyone gets the same message, because the form doesn't put answers into it.
To send people a copy of what they filled in, attach the PDF. A person who
leaves the email question blank gets nothing. The confirmation appears in the [send log](email.html#the-send-log), linked to the form's entries.
The entry is saved even if the email later fails. On a form that
[takes payments](payments.html), the confirmation waits until the person has
paid.

## Payment

A form can ask each person to pay once their entry is saved, a fixed amount
or the amount they enter. See [Taking payments](payments.html).

## Statuses

The steps an entry moves through, in order. A new entry takes the first. A form
can have up to 20, each up to 40 characters. A form with none gets *New*.

Renaming or removing a status doesn't change entries that already have it.
They keep showing it until someone moves them.

## Working through entries

The **Entries** count on the Forms list, or the link on a form, opens its
entries, newest first.

![The Forms list with each form's link, whether it is open, and its entry count](../images/forms-list.png)

- Filter by status with the buttons along the top.
- Change an entry's status from its row.
- **View** shows every answer, with repeating rows as a table. Answers to
  questions removed since show as text.
- **Delete entry** erases it for good, and the [audit log](audit-log.html)
  records it. Only administrators can delete entries.

![A form's entries with status buttons, a status per row, and Report on entries](../images/form-entries.png)

## PDFs of entries

Any entry can be printed as a PDF: your logo and organization name at the top,
the form's title, when it was sent and its status, then every answer under its
section. Repeating rows print as a table. Questions that were hidden and left
blank are left out. Lookup answers show the record's name, and dates and
amounts are written out in full.

- **One entry.** Open it with **View**, then **Download PDF**.
- **Several entries.** Select them in the list, or select the box in the header to
  take the whole page, then **Download as one PDF**. Each entry starts on a new
  page. Your selections stay as you move between pages, up to 200 entries at a time.
- **Save to a record.** Open an entry, choose **Save PDF to a record**, pick
  the type of record and the record, then **Save PDF**. The PDF goes into that
  record's files, and the [audit log](audit-log.html) records who saved it. You
  need to be able to edit that record.
- **In the confirmation email.** Select **Attach a PDF of their answers** under
  [Confirmation email](#confirmation-email).

![An entry opened from the list, with Download PDF and Save PDF to a record below its answers](../images/form-entry-pdf.png)

PDFs use Letter-size pages and the fonts built into MissionFlow, so they look
the same on every server and in the desktop app. Characters those fonts don't
have, such as Chinese or emoji, print as **?**.

**Report on entries** builds a [view](views.html#views-over-form-entries) over
them. Pick the questions to show, filter and total them, with a line per
repeating row if you like.

Each new entry, status change, and deletion is also in the
[change feed](../integrations/events.html#form-entries), so an integration can
act on it.

## Who sees entries

A form's entries are private: only administrators see them. To let other
people work through them, add **access rules** at the bottom of the form
builder and save. Each rule shares entries with one or more
[user groups](access-rules.html#user-groups):

| Setting | What it does |
| --- | --- |
| Label | Says what the rule is for, such as *Intake team sees new entries* |
| Share with these groups | One or more user groups. Someone in any of them gets the access |
| They can | **Read only**, or **Read and edit**, which also lets them change an entry's status |
| Only entries where | Filters on the entry's status, when it was sent, or its answers. An entry must match all of them. With none, the rule shares every entry |
| Active | Turn a rule off without deleting it |

People a rule shares entries with:

- find **Form entries** in their sidebar, listing the forms shared with
  them, and open the entries they can see there.
- filter entries, open them, and download them as PDFs.
- with Read and edit, change their status and save a PDF to a record.
- build and run [views](views.html#views-over-form-entries) over them. Views,
  counts and totals only include the entries they can see.

Rules add up: someone sees an entry if any rule for any of their user groups
shares it, and can change it if one of those rules gives Read and edit.
An entry that a status change takes out of their rules drops out of their
list. They can't edit the form or delete entries. They see every answer of
the entries shared with them, including
[encrypted answers](#encrypted-answers), and filters can use encrypted
answers too, so only share with user groups you trust. Removing someone from
a user group, or a rule from the form, takes their access away at once.

## What people filling in a form can do

They can only answer the questions, and open the form from a
[prefill link](#prefill-links). MissionFlow ignores anything else sent with an
entry. It accepts up to 20 entries from one address in 10 minutes, to slow down
scripts that send entries automatically.

## Deleting a form

Deleting a form deletes its entries with it. To stop taking entries but keep
them, deselect **Open** instead. The [audit log](audit-log.html) records creating,
changing, and deleting forms.

---

Next: [Email](email.html)
