---
layout: "doc"
title: "Sidebars"
source: "docs/admin/sidebars.md"
---

[Documentation](../) › [Administrator guide](./) › Sidebars

# Sidebars

The sidebar is the list of links down the left of the app. Until you build
one, everyone has the standard sidebar: Home, Form entries (for those who
[see some form's entries](forms.html#who-sees-entries)), the objects they can
read, any plugin screens, then Views, Dashboards, and Help.

**Setup › Sidebars** builds others. Several profiles can share one sidebar, so
a team of coordinators and drivers can use the same one.

![Building a sidebar shared by the Volunteer Coordinator profile](../images/sidebar-builder.png)

## Building a sidebar

1. Click **New sidebar** and give it a name.
2. Under **Who sees it**, select the profiles that use it. Each profile has one
   sidebar, so selecting a profile moves it here from any other. You can also
   make it the default, for everyone whose profile has no sidebar of its own.
3. Arrange the sections and links, then click **Save**.

**Start from the standard sidebar** fills in the standard sections, leaving out
anything none of the selected profiles can open.

## Arranging sections and links

- **Sections:** the builder calls them groups, and **Add a group** adds one.
  Give each section a heading, or leave it blank for none. Use the arrows to
  reorder sections and the links in them, and **Move to…** to move a link to
  another section. Empty sections don't show.
- **Links:** **Add a link** adds an object, view, dashboard, form, help page,
  plugin screen, one of the app's own pages, or any web address. A web link and
  a form open in a new tab.
- **Hiding:** anything you leave out is hidden from the sidebar. **Not in the
  sidebar** lists everything its profiles could have but don't, with an
  **Add** button for each. People can still reach hidden pages in other ways,
  so hiding keeps the sidebar tidy but doesn't control access. Use
  [permissions](permissions.html) for that.

## What people see in a sidebar

- The builder only offers what at least one of the sidebar's profiles can open.
  It never offers an object none of them can read, and saving refuses one.
- When only some of the profiles can open a link, the builder says which can't,
  such as *Hidden from Drivers*. Those people don't see that link.
- If you take access away later, the link disappears from those people's
  sidebar.

## Changing and deleting a sidebar

Changes show from each person's next page. **Delete** gives the sidebar's
profiles the default sidebar, or the standard one if there's no default. The
[audit log](audit-log.html) records creating, changing, and deleting sidebars.

Everyone can also pin pages to the top of their own sidebar. See
[Getting started](../guide/getting-started.html#pin-the-pages-you-use-most).

---

Next: [Changing a live schema](changing-a-live-schema.html)
