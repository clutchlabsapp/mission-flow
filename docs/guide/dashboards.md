[Documentation](../README.md) › [User Guide](README.md)

# Dashboards

A **dashboard** is a page of figures. Each tile names a [view](finding-and-summarizing.md)
and draws one number from it — a total, a chart, a bar against a target.

Dashboards hold no data of their own. Every tile is the view behind it, run
fresh each time the page is opened.

![A dashboard with a column chart, a donut, a gauge and a big number](../images/dashboard.png)

## Make one

1. Select **Dashboards** in the left nav, then **New Dashboard**.
2. Name it, and choose who can see it — only you, everyone, or chosen profiles.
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

Charts plot groups, so a chart tile needs a view with a **Summarize by** on it.
If a view is not summarized, only the tiles that don't need groups are offered:

| Tile | Needs a summarized view |
| --- | --- |
| Big number | No — it uses the view's total |
| Progress to a target | No |
| Column, bar, line, pie, donut | Yes — one mark per group |
| The view's own table | No |

A **progress to a target** tile asks for the target to measure against — this
year's goal, say — and shows the figure as a percentage of it.

Pie and donut charts show at most eight slices; anything past that is gathered
into a single **Other**, because a ninth colour is one nobody can reliably tell
from the others.

## Sharing, and what other people see

Sharing a dashboard does not share the views on it. Each tile is run as whoever
is looking, so:

- Someone who can't see a tile's view gets a short message on that tile instead
  of a number, and the rest of the page still works.
- Two people can open the same dashboard and see different figures, because each
  one counts only the records they're allowed to see.

That is deliberate. A dashboard is never a way around permissions.

## Exporting a chart's definition

Administrators see **Export spec** on each chart tile. It downloads the chart as
a Vega-Lite JSON file — the same definition the tile draws, with the fields named
after your data (`stage`, `sum_of_amount`) and the current rows carried along
under their own name.

The file opens as-is in the Vega editor, and works in Deneb for Power BI: point
its `data` at your own source in place of the rows it came with.

## Keeping it current

Tiles are worked out when the page loads. **Refresh** runs them all again
without reloading the page.

Dashboards follow the app's light and dark themes, and work at phone width —
tiles stack into one column.

![The same dashboard in the dark theme](../images/dashboard-dark.png)

---

Next: [When something goes wrong](when-something-goes-wrong.md)
