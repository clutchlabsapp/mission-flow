---
layout: "doc"
title: "Dashboards"
source: "docs/guide/dashboards.md"
---

[Documentation](../) › [User guide](./)

# Dashboards

A **dashboard** is a page of figures. Each tile names a [view](finding-and-summarizing.html)
and draws one figure from it: a total, a chart, or a bar against a target.

Dashboards hold no data of their own. Each time you open the page, every tile
runs the view behind it again.

![A dashboard with a column chart, a donut, a gauge and a big number](../images/dashboard.png)

## Make a dashboard

1. Select **Dashboards** in the left nav, then **New Dashboard**.
2. Name it, and choose who can see it: only you, everyone, or the profiles you
   pick.
3. Select **Add tile** for each figure you want.

For each tile:

| Setting | What it does |
| --- | --- |
| **View** | Which view the tile draws |
| **Draw it as** | Big number, progress to a target, or a chart |
| **Figure** | Which number: the record count, or one of the view's totals |
| **Title** | Overrides the view's name on the tile |
| **Width** | A quarter, a half, three quarters, or the full width |

Use ↑ and ↓ to reorder tiles, and **Save** when you're done.

![The dashboard builder with four tiles](../images/dashboard-builder.png)

## Which tiles need a summarized view

A chart draws one mark for each row of a summary, so a chart tile needs a view
with a **Summarize by** on it. If a view isn't summarized, Mission Flow offers
only the tiles that don't need one:

| Tile | Needs a summarized view |
| --- | --- |
| Big number | No. It uses the view's total. |
| Progress to a target | No |
| Column, bar, line, pie, donut | Yes. It draws one mark per row of the summary. |
| The view's own table | No |

A **progress to a target** tile asks for the target to measure against, such as
this year's goal, and shows the figure as a percentage of it.

Pie and donut charts show at most 8 slices. Anything past that goes into a
single **Other** slice, because nobody can reliably tell a ninth color from the
others.

## Share a dashboard

Sharing a dashboard doesn't share the views on it. Each tile runs as whoever is
looking, so:

- Someone who can't see a tile's view gets a short message on that tile instead
  of a number, and the rest of the page still works.
- Two people can open the same dashboard and see different figures, because each
  one counts only the records they're allowed to see.

We built it that way on purpose. A dashboard is never a way around permissions.

## Export a chart's definition

Administrators see **Export spec** on each chart tile. It downloads the chart as
a Vega-Lite JSON file. That's the same definition the tile draws, with the
fields named after your data (`stage`, `sum_of_amount`) and the current rows
carried along under their own name.

The file opens as it is in the Vega editor, and works in Deneb for Power BI.
Point its `data` at your own source in place of the rows it came with.

## Keep the figures current

Mission Flow works out the tiles when the page loads. **Refresh** runs them all
again without reloading the page.

Dashboards follow the app's light and dark themes, and work at phone width,
where the tiles stack into one column.

![The same dashboard in the dark theme](../images/dashboard-dark.png)

---

Next: [When something goes wrong](when-something-goes-wrong.html)
