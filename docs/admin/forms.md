[Documentation](../README.md) › [Administrator guide](README.md)

# Forms

**Setup › Forms** builds pages that anyone with the link can fill in: a
volunteer sign-up, an event registration, an application. Nobody needs an
account. Each filled-in form is an **entry**, kept with its form and moved
through the form's own statuses, such as *New*, *In review* and *Done*.

Entries are not records of an object. Administrators see them, and so do
the [profiles you choose](#who-sees-entries) for each form. A form
reaches records in one place only: a [record lookup](#record-lookups)
question, which saves the id of the record picked.

![A gala registration form, filled in for two guests, with each ticket and the total worked out](../images/form-public.png)

*What people see: each guest is a row, and the tickets and total are
calculated as they type.*

## Making a form

| Setting | What it does |
| --- | --- |
| Name | What the form is called on the Forms list |
| Link | The form is at `/f/` followed by this, such as `/f/volunteer`. Lowercase letters, numbers and dashes. Changing it breaks links already shared |
| Open | Untick to stop taking entries. The link then says the form is closed |
| Title, Introduction | The heading and the words under it |
| Button wording, Message after sending | Default to *Submit* and *Thank you. Your entry has been received.* |

![The form builder: name and link, what people see, the first question, and a live preview](../images/form-builder.png)

*The builder, with a preview that follows the form's rules as you fill it in.*

## Questions

Each question has:

| Setting | What it does |
| --- | --- |
| Question | The wording people see |
| Kind of answer | Short answer, paragraph, email, phone, web address, number, amount of money, percent, tick box, date, date and time, pick one, pick several, repeating rows, calculated, or record lookup |
| Name | What the answer is stored under and what formulas call it. Made from the wording; fixed once saved, so entries already in keep their answers |
| Help text | A hint beside the question |
| Hidden | No, Yes, or Formula: keeps the question off the page; see [Hidden and required](#hidden-and-required) |
| Required | No, Yes, or Formula: must be answered. A required tick box must be ticked, as in *I agree to the terms* |
| Default | None, Value, or Calculation: what the question starts with; see [Defaults](#defaults) |
| Width, Start a new row | Where it sits on the page; see [Layout](#layout) |

Answers are checked the way [fields](fields.md) are: an email must look like
one, a number must be a number, a choice must be on the list. Every problem is
shown beside its question at once.

Once a form has entries, a saved question's kind of answer cannot change.

### Repeating rows

A *repeating rows* question collects a list, such as each child's name and
age. Choose what each row asks, and the most rows allowed (200 at most). Each
row field has a label and a name, like a question; the name is what formulas
call it and is fixed once saved. A row left blank is dropped. The answers are kept inside the entry, as one list.

### Calculated

A *calculated* question is worked out from the other answers, such as a
total, rather than answered. Give it a [formula](formulas.md) and say what it
is shown as: a number, an amount of money, a percent, text, yes or no, or a
date. Money is rounded to the cent.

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

Calculations, defaults and hidden-when or required-when rules can also read
fields of a record picked in a [lookup](#record-lookups), when the lookup
lets them: `seats * product.price` reads the *Price* of the product picked.

People see each calculation update as they type. The server works it out
again when the entry is sent, ignoring anything sent for it, and saves the
result with the entry. A calculation that cannot be worked out, such as one
dividing by zero, is left blank.

### Hidden and required

Every question, and every field of a repeating question's rows, has a
**Hidden** and a **Required** setting, each on its own line: *No*, *Yes*, or
*Formula*. Choosing *Formula* opens a box to write a [formula](formulas.md)
that decides as the other answers change; click the formula to change it.

| Hidden when | Hides the question while |
| --- | --- |
| `NOT(hasChildren)` | The *Has children* box is not ticked |
| `size <> 'L'` | *Size* is anything but L |
| `total < 100` | The calculated *Total* is under 100 |
| `COUNT(children) <= 2` | Two or fewer rows of *Children* are filled in |

| Required when | Must be answered while |
| --- | --- |
| `wantsCall` | The *Call me* box is ticked |
| `age < 18` | *Age* is under 18 |

A formula on a row's field reads that row's fields and the questions people
answer: on a *Children* row, `NOT(attending)` hides a field until that child's
*Attending* box is ticked. A formula that cannot be worked out counts as
*No*.

**What a hidden question saves.** Only its default, or its calculation, never
anything typed into it. So a hidden question with a default tags every entry,
such as *Source: website*, and a hidden calculation still saves its result.
Anything typed into a question that is then hidden is dropped. Hiding a
question can hide the questions whose formulas read it.

### Defaults

Every question and row field, apart from calculated ones and repeating rows,
has a **Default**:

| Default | The question starts with |
| --- | --- |
| None | Nothing |
| Value | A fixed answer, entered with the question's own control, such as *USA* |
| Calculation | What a [formula](formulas.md) over the other answers works out, such as `billingAddress` |

A calculated default follows the answers it reads: *Shipping address*
defaulting to `billingAddress` changes as the billing address is typed. It
reads what a hidden-when formula on the same question could.

A default holds only until the person changes the question. Once they type
in it, even if they then empty it, it keeps what they entered and stops
following the formula. A hidden question always holds its default.

### Prefill links

A link can fill the form in before it opens. Add `?entry=` and a JSON object
of answers, keyed by each question's API name, with the JSON URL-encoded:

```
/f/weekly-order?entry={"customer":"C-17","note":"Back door","lines":[{"product":"<record id>","mon":4},{"product":"<record id>"}]}
```

- A prefilled answer takes the place of the question's default, hidden
  questions included. So a hidden *Customer* can be set per link, and every
  entry from that link saves it.
- A repeating rows question takes a list of rows, each an object keyed by
  row field names. The form opens with those rows, which people can change,
  remove or add to. A row field the link leaves out takes its own default.
- A lookup takes a record's ID. The form shows the record's name, if the
  lookup's rules offer that record.
- Calculated questions are always worked out, never taken from the link.
  Blank answers, and answers of the wrong kind, are ignored.
- What people type wins over the link, apart from hidden questions, which
  they cannot change.

Anyone can edit a link, so a prefilled hidden answer is no more trusted than
a typed one. Don't use one to grant anything.

### Encrypted answers

Text-like questions and row fields — short answers, paragraphs, emails, phone
numbers and web addresses — can tick **Store encrypted**, as an object's
fields can be [encrypted](fields.md#encrypted-fields). Their answers are
stored encrypted in the entry and in the event feed; administrators reading
entries, and the event feed, see them as usual. Rules, calculations and
defaults still read the answer while the form is being filled in.

The server needs `ENCRYPTION_KEY` set first; until then the box is disabled.
Ticking or unticking it rewrites the entries already in when the form is
saved. [Changing the key](fields.md#changing-the-key) re-encrypts form answers
too.

## Layout

Each question takes a **width** of its row: a quarter, a third, a half, two
thirds, three quarters, or the whole row. Questions sit side by side until a
row is full, then wrap. Tick **Start a new row** to begin a row with a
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
| Only offer records where | Rules on the record's own fields; see below. None offers every record |
| Show each choice as | The fields that label each choice, such as *Name* and *City*. None ticked shows the record's name |
| Formulas can read | The fields of the picked record the form's formulas may read; see below |

Both field lists are a box of tick boxes with a search above it, the same in
a question and in repeating rows.

**Edit filter** opens a box of numbered rules. Each rule picks a field of the
record, a comparison (*equals*, *contains*, *is at least*, *is blank* and so
on, as suits the field), and what to compare with: a fixed value, or **an
answer** on this form, so the list follows what was picked. *Type equals the
answer to Kind* offers only records of the kind picked above.

Every rule must hold, unless **Rule logic** says otherwise, by rule number:
`(1 OR 2) AND 3`, or `1 AND NOT 2`. The logic must use every rule. A rule
comparing with an answer left blank matches only records with that field
blank.

People type part of a name and pick from what matches, up to 25 at a time.
The form shows only records the filter lets through, and only the fields
ticked to label them; nothing else about the records leaves the server.
Sealed (encrypted) fields cannot label a choice.

The entry saves the record's id, and the entries screen shows its name, linked
to the record. When the entry is sent, the server checks the record again: if
it is gone, or the filter no longer lets it through given the other answers,
the person is asked to choose again.

A row of a repeating rows question can have a lookup too, such as the
partner each visit was with. Its rules can also compare with that row's
answers: *Type equals this row's Kind* offers only records of the kind picked
in the same row. Each row is checked on its own when the entry is sent.

### Reading the picked record

Tick fields under **Formulas can read**, and the form's formulas can read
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

The ticked fields of each choice are sent to the page, so anyone filling in
the form can see them. Tick only what people may see. Sealed (encrypted)
fields cannot be ticked.

## Putting a form on another site

A form can sit on any web page, such as your own website, as well as at its
own link. Open the form, and under **Put it on another site** pick a look and
copy the code. Paste it into the page where the form should appear:

```html
<div data-mission-flow-form="gala"></div>
<script src="https://crm.example.org/embed/form.js" async></script>
```

![Put it on another site: a choice of look, the code to paste, and Copy the code](../images/form-embed-code.png)

The form is drawn into the page itself, not in a frame, so it is as wide as
the space you give it and grows as people add rows. Entries arrive in
Mission Flow as they do from the form's link.

There are two looks:

- **Mission Flow's look** keeps the styling the form has at its own link,
  with your accent colour from Branding. It is sealed off from the page, so
  the page's styles do not change it and it does not change the page.
- **The site's own look** (`data-style="page"`) brings no fonts, colours or
  borders of its own, so the page's styles apply. It keeps only what the
  form needs to work: questions side by side where you set a width, and the
  lookup list and help bubbles floating over the form. Its inputs and
  buttons carry Bootstrap's class names (`form-control`, `form-select`,
  `btn`, `btn-primary`, `alert`), so a site built on Bootstrap styles it with
  no extra work; any other site can style those classes, or the whole form
  through `.mf-embed`.

![The same form on a venue's website, in Mission Flow's look and in the site's own look](../images/form-embed.png)

A few more settings go on the `div`:

| Setting | What it does |
| --- | --- |
| `data-prefill` | Fills the form in, with the same JSON as a [prefill link](#prefill-links). |
| `data-theme="dark"` | Draws Mission Flow's look in its dark colours. |

An `?entry=` on the page's own address fills the form in too, so prefill
links work on your site as well. The script can go anywhere on the page, once
for any number of forms. A page that adds a form after loading, such as a
single-page app, calls `MissionFlow.embedForms()` to draw it.

The form is open to every site: anyone can copy the code, as anyone can share
its link. To stop it, untick **Open**.

## Confirmation email

A form can email each person who fills it in, at the address they gave, once
their entry is saved. Under **Confirmation email**, tick **Email a confirmation
to the person who fills it in**, then choose:

| Setting | What it does |
| --- | --- |
| **Send from** | The [email account](email.md) it comes from |
| **Send to the answer to** | The form's Email question; it can be encrypted |
| **Subject** and **Message** | The email itself, in plain text |

Everyone gets the same message: answers are not merged into it. A person who
leaves the email question blank gets nothing. The confirmation appears in the
[send log](email.md#the-send-log), linked to the form's entries, and the entry
is saved even if the email later fails.

## Statuses

The steps an entry moves through, in order. A new entry takes the first. Up to
20, each up to 40 characters. A form with none gets *New*.

Renaming or removing a status does not change entries that already have it;
they keep showing it until moved.

## Entries

The **Entries** count on the Forms list, or the link on a form, opens its
entries, newest first.

![The Forms list with each form's link, whether it is open, and its entry count](../images/forms-list.png)

- Filter by status with the buttons along the top.
- Change an entry's status from its row.
- **View** shows every answer, repeating rows as a table. Answers to questions
  removed since are shown as text.
- **Delete entry** erases it for good, and is recorded in the
  [audit log](audit-log.md). Only administrators can delete entries.

![A form's entries with status buttons, a status per row, and Report on entries](../images/form-entries.png)

**Report on entries** builds a [view](views.md#views-over-form-entries) over
them: pick the questions to show, filter and total them, with a line per
repeating row if you like.

Each new entry, status change and deletion is also in the
[change feed](../integrations/events.md#form-entries), so an integration can
act on it.

## Who sees entries

Administrators see every form's entries. To let other people work through
a form's entries, tick their profiles under **Who sees entries** in the
form builder and save. People in those profiles then:

- find **Form entries** in their sidebar, listing the forms shared with
  them, and open each form's entries there;
- filter entries, open them and change their status;
- build and run [views](views.md#views-over-form-entries) over them.

They can't edit the form or delete entries. They see every answer,
including [encrypted answers](#encrypted-answers), so only
tick profiles you trust with them. Unticking a profile takes its access
away straight away.

## What people filling it in can do

Only answer the questions, and open the form from a [prefill link](#prefill-links). Anything else sent with an entry is ignored. Entries
are limited to 20 per address in 10 minutes, to slow down scripts.

## Deleting a form

Deleting a form deletes its entries with it. To stop taking entries but keep
them, untick **Open** instead. Creating, changing and deleting forms are
recorded in the [audit log](audit-log.md).

---

Next: [Email](email.md)
