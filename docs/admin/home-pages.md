---
layout: "doc"
title: "Home pages"
source: "docs/admin/home-pages.md"
---

[Documentation](../) › [Administrator guide](./) › Home pages

# Home pages

The home page is the first screen people see after signing in. You can build
different home pages for different profiles. For example, staff might see a form
to add a task, the fundraising dashboard, and the tasks due next, while
volunteers see only their own list.

**Setup › Home pages** builds them.

![A staff home page with a new-task form, a dashboard, and two lists](../images/home-page.png)

## Building a home page

1. Click **New home page** and give it a name.
2. Pick a layout. This sets how many columns the page has and how wide each
   one is.
3. Under **Who sees it**, select the profiles that get this page. You can also
   make it the default.
4. Under **Columns**, click **Add to this column** and choose what goes there.
   Use the arrows to move things up, down, or into the next column.
5. Click **Save**, then **Preview** to see the page.

![Building the staff home page](../images/home-page-builder.png)

### Choosing a layout

| Layout | Column widths |
| --- | --- |
| One column | 100% |
| Two columns | 50 / 50 |
| Three columns | 33 / 33 / 33 |
| Four columns | 25 / 25 / 25 / 25 |
| Narrow left | 20 / 80 |
| Narrow right | 80 / 20 |
| Left third | 30 / 70 |
| Right third | 70 / 30 |
| Wide middle | 20 / 60 / 20 |
| Half in the middle | 25 / 50 / 25 |

If you change to a layout with fewer columns, everything in the extra columns
moves into the last one, so nothing is lost.

On a screen narrower than a small laptop, the columns stack: the left column
comes first, then the next one below it, and so on. A narrow column also puts
forms and dashboard tiles in a single column so they fit.

### What a page can hold

| Item | What it shows |
| --- | --- |
| View | The first rows of a [view](views.html), with a link to open the whole view. You choose how many rows, from 1 to 50 (10 if you don't). |
| Dashboard | A whole [dashboard](../guide/dashboards.html), with all its tiles. |
| Form | A [form](forms.html) from **Setup › Forms**, ready to fill in. MissionFlow saves its entries the same way as entries from the form's own link. It uses the form's own title. |
| New record | A blank record for an object, such as Task, laid out like that object's edit page. Saving it creates the record, then clears the form for the next one. |

Every item except a form can have its own title. Leave it blank to use the
item's own name.

## Who sees which page

Each profile gets at most one home page. Selecting a profile that already has a
page moves it to this one, and the builder says so next to the profile's name.

The **default** page is for everyone whose profile has no page of its own.
Only one page can be the default. If there's no default, people without a
page see the plain list of objects that a new install shows.

## What each person sees on a page

A home page never shows anyone something they couldn't open elsewhere. Mission
Flow checks each item for each person, each time the page loads:

- **A view** shows only if the person can see that view and read its object.
  The rows also follow their record access, just as when they open the view.
- **A dashboard** shows only if it's shared with them.
- **A form** shows only while it is open. A closed form disappears from every
  home page.
- **A new record** item shows only if their profile can create that kind of
  record.

MissionFlow leaves out the items the person can't see, and the rest of the
page moves up. If nothing is left, the page says "Nothing here for you yet."

The builder warns you when an item is private to its owner, or shared with only
some profiles, so you can spot this before saving.

**Preview shows the page as you see it**, as an administrator. To check what
someone else sees, sign in as a user with that profile.

## Deleting things a page uses

If someone deletes a view, dashboard, or form on a home page, the page leaves
it out. The builder shows it as "Missing: it was deleted" so you can remove it.

Deleting a profile removes it from its home page. Deleting a home page sends
its profiles to the default page.

The [audit log](audit-log.html) records creating, changing, and deleting home
pages.

---

Next: [Sidebars](sidebars.html)
