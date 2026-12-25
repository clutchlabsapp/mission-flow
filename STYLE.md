# Writing guide for MissionFlow

This guide is for anyone writing for MissionFlow, people and AI tools alike: the website, the docs, the README, screen text, and release notes.

It draws on three sources:

- **The rules** come from the [Federal plain language guidelines](https://github.com/GSA/plainlanguage.gov/tree/main/_pages/guidelines). They're public domain, so we quote them freely.
- **What to cut** comes from Wikipedia's [Signs of AI writing](https://en.wikipedia.org/wiki/Wikipedia:Signs_of_AI_writing).
- **How it should sound** comes from two posts by the project's author: [Coding Standards and Strong Suggestions](https://summerlin.co/coding-standards-and-strong-suggestions/) and [Diversity, or Seeing in 3D](https://summerlin.co/diversity-or-seeing-in-3d/).

If this guide and a source disagree, follow this guide. Then fix the guide, so the next writer doesn't hit the same question.

## Who we write for

People at nonprofits, foundations, and social enterprises. Most of them aren't technical, and many are doing data work on top of another job. Assume a beginner's mind. Write for the people who haven't joined yet as much as for the ones who are here now.

There are three kinds of reader. Write to one at a time ([address separate audiences separately](https://github.com/GSA/plainlanguage.gov/blob/main/_pages/guidelines/audience/address-separate-audiences-separately.md)):

- **Staff** use the app every day. They want to get a task done.
- **Administrators** set the app up. Their mistakes affect everyone, so they need to know what each choice changes.
- **Community** means the people and groups your organization serves and works with: volunteers, donors, families, event guests, applicants, and partner organizations. Some of them, such as regular volunteers, may also have an account. What makes them community is that the organization serves them or works with them, not whether they sign in.

### Writing about the community

Most organizations pick a CRM for what it does for the people they serve, not for the people at the desk. So when we describe a feature, say what it lets someone outside the organization do, then what staff do with it.

> A family signs up for the after-school program on a form on your website. Their entry lands in MissionFlow, where staff move it from *New* to *In review* to *Done*.

What MissionFlow does for the community today:

- **Forms anyone can fill in, with no account:** volunteer sign-ups, event registrations, and applications.
- **Forms on another website:** the organization's own site, or a partner's, such as a venue's.
- **Payments on a form,** such as for a ticket, through the organization's PayPal or Square account.
- **Forms in their own language,** for the buttons and messages, when the organization offers it. The questions stay as the organization wrote them.
- **A confirmation email** to each person who fills in a form.
- **Emails written from a record,** each one saved as an Interaction, so the next person to help them sees what was said.

Be just as clear about what it doesn't do. For example, there are no newsletters or bulk email. Don't hint at features that aren't there. If a reader would expect one, say it isn't there.

### Writing to the community

Some text is read by the community directly: form titles and questions, the message after sending, the closed-form message, and confirmation emails. That text represents the organization, not us. When we write examples or defaults for it:

- Write as the organization, to one person: "Thanks, Sam. We've saved your seat for the Spring Gala."
- Don't mention MissionFlow, records, entries, or any other word from inside the app.
- Assume the reader may be on a phone, in a hurry, or reading in a second language.

## How we sound

**Explain why.** A rule with no reason gets ignored or misapplied. Give the reason, then what happens if it's ignored.

> Specific record references should not be hard-coded into the project itself … Doing this prevents having to search code when record values change.

**Use a real example.** Pick one from our world: a family, a gift, a grant, a gala, a volunteer shift. Use the sample organization the docs already use, the Chen family, Bright Futures Foundation, and the Spring Gala, so examples connect across pages.

> If a child's parents give consent to be texted, the consent and the phone number should be stored separately, rather than relying on the presence of the phone number to imply consent.

**Use everyday comparisons, sparingly.** A comparison has to teach something. If it only sounds nice, cut it.

> Use comments like salt – sprinkle on to enhance, but don't overdo it.

**Say where it doesn't apply.** Don't oversell. If something has limits, say so plainly and say what to do instead.

> This is obviously not always possible, but as much as it is …

**Talk to the reader.** Say "you" for the reader and "we" for the project. Use contractions. It's fine to start a sentence with "And", "But" or "So".

**Let headings have some fun, but keep the text under them plain.** A heading like "On Error Cause Terror" works because the paragraph under it is a straight explanation. In the docs, headings must still say what the section is about (see [Headings](#headings)).

## Sentences and paragraphs

From [Be concise](https://github.com/GSA/plainlanguage.gov/tree/main/_pages/guidelines/concise) and [Keep it conversational](https://github.com/GSA/plainlanguage.gov/tree/main/_pages/guidelines/conversational):

- **One idea per sentence.** If a sentence has two "and"s and a "which", split it.
- **One topic per paragraph.** Start with a sentence that says what the paragraph is about. Keep paragraphs under about 150 words. A one-sentence paragraph is fine now and then.
- **Use the active voice.** Say who does what: "MissionFlow saves a copy of every change", not "A copy of every change is saved".
- **Use the present tense.** "The app shows an error", not "The app will show an error".
- **Put the main point first,** then the exceptions and conditions.
- **Say "must" for something required.** Don't use "shall".
- **Mix short sentences with longer ones.** A run of short ones is fine for a list of priorities ("Outcomes before inputs. Process before pages."). Don't use them to sound punchy.

## Words

From [Choose your words carefully](https://github.com/GSA/plainlanguage.gov/tree/main/_pages/guidelines/words):

- **Pick the common word.** Use "use" not "utilize", "help" not "assist", "start" not "commence", "about" not "approximately", "so" not "consequently". The guidelines include a [full list](https://github.com/GSA/plainlanguage.gov/blob/main/_pages/guidelines/words/use-simple-words-phrases.md).
- **Write out abbreviations.** No acronyms unless they're a national or international standard (CSV, HTTPS, API). Even then, spell them out the first time on a page if staff will read it. Letters are free.
- **Explain technical terms the first time you use them.** If you need a term for an admin, define it in a few words: "a lookup (a field that points to another record)".
- **Use the same word for the same thing every time.** Don't switch to a synonym to avoid repeating yourself. If a page says "person", it says "person" all the way down, not "contact" in one place and "constituent" in another.
- **Avoid noun strings.** "Record-level access control settings page" becomes "the page where you choose who can see each record".
- **Avoid slashes.** "Families or households", not "families/households".

### MissionFlow words

| Use | Don't use | Why |
| --- | --- | --- |
| MissionFlow | Mission Flow, Missionflow, MISSIONFLOW | The product name is one word with a capital F. Code names such as `mission-flow` keep their own form. |
| Group | (for anything else) | Group is a record type. The one other use is "user group". |
| user group | team, access group | A set of users that access rules share records with. Say "user group" in full wherever it could be mistaken for the Group record type. |
| profile | access group, team | Users who share the same access share a profile. A profile says what people can do. A user group says who an access rule shares records with. |
| Summarize by | Group by | A view buckets rows with Summarize by. "Group by" would clash with Group. |
| Object, field, record | entity, attribute, row | These are the words the app shows. |
| Setup › Branding | the branding settings | Give the path the reader will click. |
| click (a button) | press, hit, select | A button does something as soon as you click it: "Click **Save**." |
| select, deselect (a choice) | tick, untick, click | Checkboxes, lists and other choices are things you select: "Select **Encrypted**." |
| administrator, admin | power user, super user | |
| anyone with the link, people outside your organization | the public | In the app, a "Public read" object is one every signed-in user can see. Calling outside people "the public" mixes the two up. |

Object names (Person, Transaction, Initiative and so on) start with a capital letter when you mean the object, and are lowercase as ordinary words: "Add a Transaction for each gift."

## Headings

From [Organize the information](https://github.com/GSA/plainlanguage.gov/tree/main/_pages/guidelines/organize):

- **Headings should have a person or an action in them.** "Adding a field" or "Who can see a record?" work better than "Fields" or "Record visibility".
- **Start task headings with the verb,** not "How to". "Importing people", not "How to import people".
- **Keep headings at the same level parallel.** If one is a question, they're all questions.
- **Use sentence case.** "Changing a live schema", not "Changing A Live Schema".
- **A playful heading still has to say what's below it.** "Validation isn't just for feelings" is fine over a section on validation rules. A heading that could sit over any section is not.

## Links, lists, and tables

- **Link text names the page it goes to.** "See [Permissions](#)", never "click here" or "read more" ([Write effective links](https://github.com/GSA/plainlanguage.gov/blob/main/_pages/guidelines/web/write-effective-links.md)).
- **Use a list for steps or separate items,** not to chop up an argument. If the items need "because" between them, write a paragraph.
- **Use a table to compare things** across the same columns, such as field types, permissions, or settings.
- **Use bold for the term being defined or the word the reader is scanning for.** Don't bold whole sentences.

## Punctuation and spelling

- **Use US English:** organization, color, license, catalog.
- **Use a spaced en dash ( – ) for a break in a sentence.** Use one at most in a paragraph. Most of the time a full stop or a comma is better.
- **Use straight quotes and apostrophes in code.** Typographic quotes are fine in prose.
- **Use "and" in lists of things.** Use the serial comma: "people, groups, and money".
- **Write numbers as digits** for amounts, counts, and settings ("8 objects", "18 field types"). Spell them out in ordinary sentences when they're one to nine and not a measurement.

## What to cut

These patterns make text read as machine-written. People stop trusting it, and they stop reading.

One rule covers all of them: **a pattern is fine only when it names something specific.** "Accidents happen, accounts are subverted, and people get angry" is three items, but they're three real causes. "Simple, flexible, and powerful" is three items that say nothing.

| Pattern | Looks like | Do this instead |
| --- | --- | --- |
| Puffed-up words | "powerful", "seamless", "robust", "vibrant", "pivotal", "crucial", "game-changing", "testament to" | Say what it does. "Saves every change to a field, with who made it and when." |
| Slogans built on a contrast | "Run your mission, not your database." "Built in, not bolted on." | Say the plain fact. "Your admin can add fields without a programmer." |
| Empty groups of three | "simple, flexible, and powerful" | List only real, specific items, or name one thing and give an example. |
| Swapping in synonyms | record, then entry, then item | Use the same word every time. |
| Fake ranges | "from small charities to large foundations" | Name who it's for. |
| Signposting | "It's important to note that", "Let's dive in", "In today's world" | Delete it and start with the point. |
| Summing up what was just said | "In summary", "Overall", "Ultimately" | End when the content ends. |
| Tacked-on "-ing" comments | "…, making it easy to manage your data" | Cut it, or make it a sentence with a fact in it. |
| Vague authorities | "experts agree", "many organizations find" | Name the source or cut the claim. |
| Promises we can't check | "before lunch", "in minutes", "effortless" | Give a measured fact, or the steps. |
| Inventing features | "Volunteers" listed when there's no Volunteer object | Only describe what ships. Check the app. |
| Bold, emoji, and icons everywhere | 🚀 **Fast** ✨ | Plain text. Use bold only for terms. |
| Title Case Everywhere | "Getting Started With MissionFlow" | Sentence case. |
| Too many dashes | three dashes in a paragraph | A full stop. |
| Words AI overuses | delve, leverage, harness, foster, empower, elevate, unlock, journey, landscape, realm, tapestry, ever-evolving, navigate (meaning "deal with") | The plain word, or nothing. |

## Examples

Lines from the first website mockups, rewritten:

| Before | After |
| --- | --- |
| Run your mission, not your database. | Keep track of the people, groups, and money your organization works with. |
| An open-source CRM … that your own team can reshape without writing code. | Your admin adds objects and fields from the browser. The next page load uses them, with no programmer, no restart, and no deploy. |
| Built in, not bolted on | Also included |
| Up and running before lunch | Install with Docker |
| Everything a small team needs, out of the box | What comes with it |
| No per-seat bill | Free to use, with no charge per user. Licensed under the AGPL. |
| Make it yours | Use your own name, logo, and colors |

Notice that the "After" lines are longer. That's fine: too long is better than too vague.

## Before you publish

Read the page out loud, then check:

1. **Is every claim true in the app today?** Check field counts, object names, and the steps you click through.
2. **Does every rule say why?**
3. **Is there a real example** wherever a reader could get stuck?
4. **Can you delete the first sentence of each paragraph?** If you can, delete it.
5. **Does anything in the "What to cut" table appear?** If it does, is it naming something specific?
6. **Is each heading something a reader would scan for?**
7. **Do the links say where they go?**
8. **Would a new volunteer coordinator understand it on their first day?**

If you can, also ask someone outside the project to read it back to you in their own words ([paraphrase testing](https://github.com/GSA/plainlanguage.gov/blob/main/_pages/guidelines/test/paraphrase-testing.md)). Where they stumble is what to rewrite.
