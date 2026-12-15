[Documentation](../README.md) › [Administrator Guide](README.md) › Sidebars

# Sidebars

The sidebar is the list of links down the left of the app. Until you build
one, everyone has the standard sidebar: Home, Form entries (for those who
[see some form's entries](forms.md#who-sees-entries)), the objects they can
read, any plugin screens, then Views, Dashboards and Help.

**Setup → Sidebars** builds others. One sidebar can be shared by several
profiles, so a team of coordinators and drivers can use the same one.

![Building a sidebar shared by the Volunteer Coordinator profile](../images/sidebar-builder.png)

## Building a sidebar

1. Click **New sidebar** and give it a name.
2. Under **Who sees it**, tick the profiles that use it. Each profile has one
   sidebar, so ticking a profile moves it here from any other. You can also
   make it the default, for everyone whose profile has no sidebar of its own.
3. Arrange the groups and links, then click **Save**.

**Start from the standard sidebar** fills in the standard groups, leaving out
anything none of the ticked profiles can open.

## Groups and links

- **Groups:** give each group a heading, or leave it blank for none. Use the
  arrows to reorder groups and the links in them, and **Move to…** to move a
  link to another group. Empty groups don't show.
- **Links:** **Add a link** adds an object, view, dashboard, form, help page,
  plugin screen, one of the app's own pages, or any web address. A web link and
  a form open in a new tab.
- **Hiding:** anything you leave out is hidden from the sidebar. **Not in the
  sidebar** lists everything its profiles could have but don't, with an
  **Add** button for each. People can still reach hidden pages in other ways,
  so hiding is about a tidy sidebar, not access; use permissions for that.

## Only what people can open

- The builder only offers what at least one of the sidebar's profiles can open.
  An object none of them can read is never offered, and saving refuses one.
- When only some of the profiles can open a link, the builder says which can't,
  such as *Hidden from Drivers*. Those people simply don't see that link.
- If access is taken away later, the link disappears from those people's
  sidebar.

## Changing and deleting

Changes show from each person's next page. **Delete** gives the sidebar's
profiles the default sidebar, or the standard one if there is no default.
Creating, changing and deleting sidebars are recorded in the
[audit log](audit-log.md).

Everyone can also pin pages to the top of their own sidebar; see
[Getting started](../guide/getting-started.md#pin-the-pages-you-use-most).

---

Next: [Changing a live schema](changing-a-live-schema.md)
