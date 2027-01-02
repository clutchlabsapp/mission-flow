# Changelog

What changed in MissionFlow, newest first. Each heading says how far a change
has got:

- **Release:** finished, and what `latest` installs. The newest is v2027.1.1.
- **Pre-release:** out for testing, with `-rc` and a number in its version. You
  get one only by choosing it, so try it on a copy of your data first.
- **Unreleased:** in the code, but not in any version you can download yet.

A version is its date, such as v2026.12.21. The date doesn't say how much
changed, so read the notes before you upgrade.

## Unreleased

- Single sign-on: people can sign in with your organization's OpenID Connect identity provider, such as Microsoft Entra ID, Okta or Google Workspace, beside their password. Ordered rules give each person a profile from their groups at every sign-in, and new people get an account the first time. Set it up under **Setup › Single sign-on**, with the Users and access admin type. See [Single sign-on](docs/admin/single-sign-on.md).
- Removed: plugins can no longer add a way to sign in. Plugins with a `signIn` key or a `signin` connection no longer install. Updating removes the outside accounts people had connected, and the sign-in settings. Passwords and two-step sign-in are unchanged.
- Files can be kept outside the database, in a store a plugin reaches, such as SharePoint, Google Drive or an S3 bucket. Records' files, help page pictures and email attachments all go there. Pick it under **Setup › Overview** or **Setup › Plugins**, with the Plugins and payments admin type, and optionally encrypt files before they leave. Files already saved move there a few at a time, and are saved again when encryption is turned on or off. See [Setup overview](docs/admin/overview.md#where-files-are-kept).
- Plugins can use two new kinds of connection: `jwt`, for Google service accounts and others that sign in with a private key, and `sigv4`, for AWS and every S3-compatible store. `oauth2` connections can send extra values with their sign-in, as Box wants. See [Plugins](docs/admin/plugins.md#connections).
- A plugin's token that runs out early is replaced, and the request is sent again, instead of failing.
- Every admin can open the Setup overview, whatever their admin permission type. Changing the largest file size still needs Operations.

## v2027.1.1

- People can be linked to each other with the new **Relationship** object, such as a parent and child or an emergency contact. Saving one side saves the other, so Ana shows as Ben's Parent once Ben is saved as Ana's Child. See [The starter schema](docs/admin/starter-schema.md).
- A person's **Birthday** can't be in the future. Installs get this rule once, at the next start, and an admin can turn it off in Object Manager.
- People have **Gender** and **Race / Ethnicity** fields. Change their choices in Object Manager to match what your funders ask for.
- Fixed: a view grouped by **Owner** with its records kept on screen listed each owner's count but none of their records.
- Fixed: in the view builder, a long preview that scrolls can now be reached and scrolled with the keyboard.
- The email message box and the help page editor have buttons for bold, italic, links, headings and lists. Selected words are wrapped and stay selected, and a link puts the cursor where its address goes.
- An editable grid has a **New** button beside **Save all changes**. New at the top adds an empty row at the top, and on a long grid New at the bottom adds one at the bottom. Fill it in and save it like any other row to create the record.
- In a layout, move a related list up or down with its ↑ ↓ buttons, the same way you move a section, to choose the order they show on the detail page.
- Pin a view on any list with the pin beside the view picker, and that list opens on it every time, on any device you sign in on. See [Finding and summarizing](docs/guide/finding-and-summarizing.md).
- On a list, **Edit view** and **New view** now sit right beside the view picker, so the controls for views are together.
- The pronouns people choose on My account come from Person's Pronouns field even if an admin renames it.
- Plugins can name every subdomain of a site, such as `*.example.com`, in their web request permissions and connection hosts. See [Plugins](docs/admin/plugins.md).
- More words are translated: email send states, the lookup checklist, the sidebar builder's note, profile permission names, and Yes and No in the audit log.
- Fixed: errors from uploading a file, a picture or an import now come in your language.
- Fixed: on a phone, the Home pages and Sidebars tables in Setup now label each cell.
- Fixed: a chart's spec or your recovery codes could fail to download in some browsers.

## v2026.12.30

- Email from a record can go to several people at once, with **To**, **Cc**
  and **Bcc** boxes. Type a name or any email address and pick the person. You
  can choose which address it's sent **From**, and write it in markdown, with a
  preview. Sent emails show formatted on the record and in the send log.
- Setup › Email: administrators list the **From** addresses people may pick,
  each sent through an account and allowed for chosen profiles. An account can
  also let people send as themselves. Existing accounts' addresses are added
  for you. See [Email](docs/admin/email.md).
- People have new fields: **Birthday**, **Preferred First Name**, **Preferred
  Last Name** and **Alternate Email**. Existing installs get them at the next
  start. Email search finds people by either address.
- On groups, **Country** is now a list of countries, named in your language,
  and **State / Region** offers the states or provinces of the US, Canada,
  Mexico, the UK and Australia. Existing installs move over at the next start:
  countries typed as words, such as USA or Canada, become list choices. A value
  it doesn't recognize is kept, and a field you've changed yourself is left
  alone.
- A view filter on a picklist, multi-select or checkbox picks its value from a
  list of the field's choices, or Yes and No, instead of a box you type in.
- Views can group records by **Owner**. Each group is headed with the owner's
  name, in tables and charts.
- Setup › Profiles: a profile can have a description, shown in the list of
  profiles.
- The browser tab names the record or Setup page you're on, so several tabs are
  easier to tell apart.
- Setup › Plugins: the catalog has a search box and lists only plugins you
  haven't installed. When an installed plugin has a new release, a banner names
  it, with its old and new versions and an **Update** button.
- The example compose file and the guides now use Postgres 18. **If you run
  Postgres in Docker, don't just change the image to `postgres:18`**: version 18
  keeps its data in a different folder, `/var/lib/postgresql`. Move your data
  across with a dump and restore first, as for any major Postgres upgrade.

## v2026.12.28

- Plugins can offer public web pages, drawn in your organization's look or the plugin's own, each at an address an administrator turns on. One can be the front page that signed-out visitors see.
- Plugin screens can show a kanban board, a calendar and an editable grid, drawn like a view's. Moving a card or saving rows calls the screen's handler.
- Views can now show records as a **kanban board**, a **calendar** or an
  **editable grid** as well as a table. Pick one under **Layout** in the view
  builder. See [Views](docs/admin/views.md#layouts).
- The sign-in code box is now named the way password managers such as Bitwarden
  look for, so they can fill in the code from your authenticator. Bitwarden
  fills it only if the code's key is saved in your login item.
- Lists, views and dashboards say **Loading…** when they take more than a
  moment to fill, such as the first list after a big import, instead of
  sitting blank.
- Setup › Objects: once you Apply a change, a bar stays at the top of the screen
  saying it isn't saved yet, with **Save object** and **Discard changes**, so
  it's clear the change still needs saving.
- On a phone, the menu (☰) now starts with your name and a link to My account.
  The top bar has no room for it there, so there was no way to reach it.
- Setup › Groups: the first group you make no longer says "No other groups can
  go inside this one", which read like a rule. It says there are no other
  groups yet, and that you can put them inside once there are.
- Long editors have their Save button at the bottom as well as the top, so you
  don't have to scroll back up to save: profiles, objects, layouts, views,
  dashboards, forms, home pages, sidebars, groups, branding, languages,
  translations and the record edit page.
- Setup › Users asks before turning someone off, since they can't sign in
  until they're turned back on. Cancel leaves them active.
- Fixed: Copy buttons did nothing on an install opened over plain `http://`,
  such as the redirect address in Setup › Email for Office 365. Browsers allow
  the clipboard only on `https://`, so the app now copies the older way there.
  If the browser still won't copy, it says so.
- Fixed: on a phone, a help bubble (the **?** beside a heading or box) stayed
  open after you tapped elsewhere. It now closes on a tap anywhere outside it,
  or on Escape.
- A view's CSV export starts with each record's ID. Import the file back with
  that column mapped to **Record ID**, and each row updates the record it names.
  A row with a blank ID adds a new record. An ID that names no record of that
  object fails its row instead of adding a duplicate.
- Setup › Objects: the field you're editing opens beside the list of fields on a
  wide screen, so the list stays in view. The row being edited is marked.
- You can set the order of a picklist's choices with ↑ ↓ in the field editor.
  People choose from them in that order.
- The layout builder can move a whole section up or down the page with ↑ ↓.
- A new record's page starts with the cursor in its first box, so you can type
  straight away. For administrators, Owner now comes after the record's own
  fields instead of before them.
- Fixed: following a link from far down a page opened the next page partway
  down, out of sight of its title. A new page now opens at its top. Back and
  forward still return to where you were.
- You can give any plugin read, change, or delete access to any object, even
  ones it doesn't ask for. Click **Access** on its row in Setup › Plugins. It
  replaces **Deleting** there. The plugin's code sees what it has with
  `schema.access()`. Choices stay through updates and end when you remove the
  plugin.
- A plugin can put `"*"` in `beforeSave` or `events` to check saves, or hear
  changes, in every object it may use, including those you give it under
  **Access**. The install screen and the Access panel say when a plugin does
  this.
- Plugins can ask what links to a record's object, with `schema.linksTo`, and
  read an object's fields and their labels, with `schema.get`. Both include
  custom objects and fields, and say which ones the plugin may read or change.
  `schema.get` also says which fields are unique and which are encrypted.
  A plugin that merges duplicates can then move every link, or refuse when it
  can't.
- Changed: a password someone else gives you works for 48 hours, so change it on
  **My account** before then. That covers the first administrator's password when
  the server makes it up, new people's, and ones an administrator or the command
  line resets. Passwords people already have aren't affected.
- Fixed: a page on another address under your domain, such as
  `blog.example.org`, could make changes in MissionFlow as whoever was signed in.
  Those are now refused.
- The secret in each plugin's webhook address is now stored encrypted. The
  addresses stay the same.

## v2026.12.25

- Fixed: on a small server such as a Raspberry Pi, the first plugin to run after
  a restart could be stopped for taking too long. Getting the plugin engine ready
  no longer counts toward a plugin's time limit.
- Fixed: the audit log showed codes such as `data.imported` for imports, files
  attached or taken off, and records restored or deleted for good. It now names
  them in words.
- Corrected the guides where they no longer matched the app: which version
  `latest` installs, everything the audit log records, what is deleted along with
  a person, how to add a task to an initiative, and what a token sees in the event
  feed.

## v2026.12.24-rc10 (pre-release)

- Fixed: the link to download the desktop app, on its help page, opens the
  releases page. The old link found nothing, because every version so far is a
  pre-release.
- The Mac app is signed and checked by Apple, so it opens without the warning
  about malicious software.
- Fixed: outside UTC, a date-and-time field showed a different time on the record's
  page from the one typed. Dates with a time are now typed and shown in the
  organization's time zone, everywhere and for everyone. **Set the zone under
  Setup › Scheduled jobs, then check any times you already entered**: they were
  kept as UTC, so they may read a few hours off. An API call or import that gives
  a time with no zone now means the organization's too, not UTC.
- Security: behind nginx, a visitor could make up their network address. That
  got them past the limits on wrong passwords and form entries, and put the
  made-up address in the audit log. The app now believes only the address your
  own proxy adds. **If visitors pass through more than one proxy, such as
  Cloudflare and then nginx, set `TRUSTED_PROXY` to how many (`2`)**, or
  everyone appears to come from the same few addresses.
- Security: web pages now tell browsers not to show them inside another website,
  as the API's answers already did. Someone could have put your sign-in page
  inside theirs. Forms on your own website still work.
- Security: **Export CSV** on a view keeps text such as `=1+1` as text, by putting
  a `'` in front. A spreadsheet would have run it as a formula, and anyone can
  type one into a public form. Numbers and phone numbers don't change.
- Password emails are in the person's language, with words you can change under
  Setup › Translations. They were always in English.
- Fixed: on most Postgres installs, words you translated for your own objects,
  fields and forms didn't show.

## v2026.12.24-rc9 (pre-release)

- People can reset a forgotten password themselves. "Forgot your password?" on
  the sign-in page emails a code, and on a server a link too. It needs
  `ENCRYPTION_KEY` and an email account that can send. Setup › Overview says
  what's missing, and Setup › Email picks which account sends them. The emails
  are in English only for now.
- Change your password under My account. It signs you out everywhere else.
- `reset-password --email someone@example.org` gives someone locked out a new
  password from the server's command line. The desktop app comes with a small
  command for the same.
- Plugins update in place. Setup › Plugins says when one has a new release,
  shows what would change, and updates it with one button, keeping its records,
  keys and settings. If something is in the way, such as a field of yours with
  the same name, it says so and offers to rename or delete it.
- Plugins can ask to delete records. A red box warns you before you install one,
  and you select which objects it may delete in. You can change them at any time
  under Setup › Plugins. Deleted records go to the recycle bin.
- Plugins can receive webhooks for anything, not only payments, with files too. A
  call sent twice runs once. If a webhook address leaks, click **Replace
  address** under the plugin's Connections.
- Plugins can read and save files on records, each with its own permission that
  you see before installing. They can download files too.
- Setup › Overview sets the largest file, from 1 to 25 MB, for people and plugins
  alike. It was always 10 MB before.
- Plugins can add a way to sign in with Google Workspace or Microsoft Entra.
  People connect their account under My account, or you can have new people get
  an account by themselves, on a profile you choose. No plugin does this yet.
- The desktop app says **Not supported on desktop** instead of offering to install
  a plugin that needs sign-in with another service, or webhooks. It no longer
  shows a webhook address for PayPal and Square, which never worked there.
- **Setup › Support details** sums up your MissionFlow in a block you can copy when
  you ask for help. It leaves out names, addresses, passwords and keys.
- [SECURITY.md](SECURITY.md) says how to report a security problem privately, and
  [CONTRIBUTING.md](CONTRIBUTING.md) how to send in a change of your own.
- Changed: the sample `grants` plugin has its own repository, like the other two
  samples. If you work from a copy of the code, run
  `git submodule update --init` to fill in its folder.
- Plugins can run every minute, and can tell which record an email reply belongs
  to.
- Setup › Scheduled jobs has one simpler, more flexible schedule: every so many
  minutes, hours or days, starting at a date and time you choose.
- The fields, rules and object names that come with a plugin are locked, so
  nobody can break its screens by changing them. You can still add your own.
- Changed: removing a field now deletes its values from every record, after a
  warning. Before, they stayed in the database out of sight.
- A field's API name can be changed. Its values, and everything in MissionFlow
  that uses the field, move with it.
- Browse plugins opens straight away, from a list renewed each day, and sits
  below the plugins you have.
- Fixed: roll-ups on two objects that each take the other's record changed last
  could set each other off for ever. The save never finished, and nobody else
  could save until the server restarted. They now settle, and a save that a
  plugin keeps from settling is refused with the reason.
- Fixed: text typed in a lookup without picking a record was dropped on save
  with no word, or the record picked before was kept. Saving now stops, and the
  box asks to pick one or clear it. This includes lookups on public
  forms and a lookup's default value in Setup. Emptying a lookup's box now
  clears it.
- Links in lists on help pages are underlined, like those in paragraphs.
- More messages from the server, such as why a form or a plugin was refused, can
  now be translated under Setup › Translations. Spanish, French and Chinese
  don't have words for 247 of the 731 yet, so those show in English.
- Fixed in the desktop app: closing it signs everyone out, so opening it again
  always asks for a sign-in. It used to stay signed in for two weeks.

## v2026.12.22-rc7 (pre-release)

- Languages: people can read the app in another language, chosen under My
  account. Administrators switch languages on under Setup › Languages, add any
  left-to-right language, and write its words under Setup › Translations or in
  a spreadsheet. Spanish, French and Chinese come with every screen written,
  by machine, so have a fluent reader check them. Error messages follow the language too,
  and forms on other websites follow the visitor's.
  With English alone, nothing changes and nothing more is downloaded.
- Admin permission types: a profile can open parts of Setup without making its
  people administrators. There are nine, from Profiles down to a read-only
  Oversight, and the Admin profile always has them all. They give no access to
  records. Profiles that hold one follow the Admin profile's two-step sign-in
  setting.
- Text on buttons now has enough contrast on any accent color. In the dark
  theme it was white on a light accent, and is now dark.
- Links in comments are underlined, and a photo's name is no longer read twice
  by screen readers in a record's files.
- Fixed: a plugin that adds no objects can be installed. Checking what it adds
  broke the Plugins page, which stopped every plugin in the catalog.
- The browser tab shows your logo as its icon, fitted into a square, with a PNG
  copy of an SVG logo for older browsers. Until you
  upload a logo, the MissionFlow logo appears in the tab, the navigation bar,
  the sign-in page and public forms.
- Fixed: when the database fails partway through a change, the change is
  undone completely and reported. Before, some were left half made: a
  password reset could leave old sign-ins working, two-step sign-in could be
  on without its recovery codes being shown, and a plugin that failed to
  install could block trying again.
- Fixed: a payment service whose notice can't be saved is told so, and sends
  it again. A payment is no longer marked expired without asking the service,
  and a refund that went through but couldn't be saved can be tried again.
- Fixed: email whose result couldn't be saved is sent again after 10 minutes,
  not only after a restart.
- Fixed: an import could count one row as both imported and failed, and a
  sign-in that failed could still use up its two-step code or recovery code.
- Fixed: a form's formulas treated a record that couldn't be read as blank.
  The form now reports the problem. A formula answer too large for a number is
  left blank, as other formulas that fail are, instead of becoming infinity.
- Fixed: a password over 72 characters is refused with the reason, instead of
  a server error. Accented letters count as two or more.
- Fixed: changing the encryption key stops at a value it can't read, instead
  of skipping it, and saves everything or nothing.
- Fixed in the desktop app: a restore that fails always leaves your data where
  it was, an empty key file no longer means running without encryption, and a
  backup folder that can't be used doesn't replace the one that works.
- Versions are now dates, such as v2026.12.21, instead of 0.1.0. A plugin's
  `minMissionFlowVersion` is written the same way.
- Browse plugins: Setup › Plugins lists plugins from a public catalog, with
  the exact code that was reviewed. `PLUGIN_CATALOG_URL` changes or turns off
  the list.

## v2026.12.21-rc6 (pre-release)

- Plugin endpoints: a plugin can answer calls from other systems at its own web
  address. Callers use an API token, and the plugin does only what that token's
  user can, or an endpoint can be public and read-only. Each starts off, and
  an administrator turns it on under Setup › Plugins. Two new sample plugins
  use them: a public list of events, and tools for AI assistants over MCP. Both
  have their own repositories.
- Forms can charge a calculated total. Zero means nothing to pay.

## v2026.12.21-rc5v3 (pre-release)

- Form entries use access rules instead of profiles. A form's entries are
  private to administrators; its rules share them with groups, all of them
  or those matching filters on status, date or answers, read only or able
  to change their status. This adds a database migration (0020), which
  drops each form's old list of profiles.
- Forms can take payments through a payment plugin, a fixed amount or the
  amount the person enters. MissionFlow checks each payment with the service
  itself, holds mismatches for an administrator, and keeps only the
  service's id and amount. Staff with the new Refund payments permission can
  refund from the entry.
- PayPal and Square plugins come with MissionFlow, installed but turned off,
  and update with each release. Built-in plugins can't be removed.
- Plugins can be turned off and on under Setup › Plugins, keeping their
  records and keys. Plugins installed from a repository start on.
- Plugin connections: a plugin can reach an outside service, such as a
  payment processor, with keys an administrator saves under Setup › Plugins.
  Keys are encrypted and added by the server, saving them needs two-step
  sign-in, and every administrator is emailed. This adds a database
  migration (0019).
- First and Last roll-ups take any field from the related record with the
  earliest or latest date, such as the site of a household's latest visit.
- Fixed: a new record's count and sum roll-ups start at 0, not blank.
- Fixed: signing out no longer shows a "Not signed in" error.
- User groups: groups of people, which can hold other groups.
- Access rules share a private object's records with groups, read only or
  read and edit, chosen by filters on the record's fields. This adds a
  database migration (0017).
- Form lookups can pick from a private object again, for people signed in:
  they're offered the records they own or an access rule shares with them.
  Visitors who aren't signed in are offered none.
- Organization time zone: *today*, *this year* and other date filters, and
  `TODAY()`, now turn over at midnight in a time zone an admin sets, not UTC.
- Setup › Scheduled jobs: see MissionFlow's and plugins' background work,
  when it last ran and next runs, and pause, reschedule or run a job now.
  The nightly roll-up recount runs at 00:05 in the organization's time zone,
  and a plugin's daily schedule at 02:00. This adds a database migration
  (0018).

## v2026.12.19-rc4 (pre-release)

- Roll-up fields: count, sum, average, smallest or largest of related
  records, with filters. Saved on the record and recounted when a related
  record changes, and every night for date filters like *this year*.
- PDFs of form entries: download one, download several as one PDF, save one
  to a record's files, or attach it to the form's confirmation email.
- Email can carry attachments. This adds a database migration (0016).
- Fixed: editing a record no longer clears its auto-number.

## v0.1.0-rc.1 to v0.1.0-rc.3 (pre-releases)

The first numbered versions, from before versions were dates.

- Objects, fields, lookups, formulas, validation rules, page layouts, and
  permissions, all set up in the app.
- Records with history, comments, attachments, the recycle bin, and search.
- Views and dashboards, with totals and Summarize by.
- Forms anyone can fill in, on their own page or on another website, with
  reports on their entries.
- Email through SMTP, Office 365, Gmail, Amazon SES, or SendGrid: form
  confirmations and emails written from a record, each saved as an
  Interaction.
- Plugins installed from a git repository: objects in this release.
- Importing, the audit log, encryption of chosen fields, API tokens, and the
  event feed.
- In-app help built from these docs.
- Two-step sign-in with an authenticator app, with recovery codes for a lost
  phone. Anyone can turn it on for themselves, and a profile can require it.
- A built-in Admin profile. Being on it is what makes someone an
  administrator, and it requires two-step sign-in once the server has an
  encryption key.
- Pronouns and name pronunciation, on people and on users. Each user sets
  their own on My account, along with their name.
- Date filters that count from today: today, this week, month or year, the
  last or next so many days, and before or after today.
- Filters, sorts, Summarize by, and totals on formula fields.
- Adding a lookup puts a related list for it on the parent's page.
