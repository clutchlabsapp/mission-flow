import { records } from "mission-flow"

const money = (n: number) => "$" + n.toString().replace(/\B(?=(\d{3})+$)/g, ",")

const overview = {
  render(state: any) {
    const funder = state?.funder ?? ""
    const funders = records.find("grants__funder", { sortField: "name" }).records
    const grants = records.find("grants__grant", { filters: funder ? [{ field: "funder", op: "eq", value: funder }] : [] })
    const awarded = grants.records.filter((g: any) => g.data.status === "awarded")
    return [
      { type: "row", children: [{ type: "select", name: "funder", label: "Funder", value: funder, onChange: "pickFunder",
        options: [{ value: "", label: "All funders" }, ...funders.map((f: any) => ({ value: f.id, label: f.data.name }))] }] },
      { type: "stats", items: [
        { label: "Grants", value: grants.total },
        { label: "Awarded", value: money(awarded.reduce((sum: number, g: any) => sum + (g.data.amount ?? 0), 0)) },
      ] },
      { type: "table", object: "grants__grant", empty: "No grants match.",
        columns: [{ key: "name", label: "Grant", link: true }, { key: "funder", label: "Funder" }],
        rows: grants.records.map((g: any) => ({ id: g.id, name: g.data.name, funder: g.references.funder?.label ?? "" })) },
      ...(funder ? [{ type: "button", label: "Clear", onClick: "clear" }] : []),
    ]
  },
  pickFunder: (_: any, event: any) => ({ funder: event.value }),
  clear: () => ({ funder: "" }),
}

const STATUSES = [{ value: "applied", label: "Applied" }, { value: "awarded", label: "Awarded" }, { value: "declined", label: "Declined" }]

/** The grants as a board by status, a calendar of report deadlines, and a
 *  grid to change amounts. A save keeps the rows it refused, with why. */
const pipeline = {
  render(state: any) {
    const grants = records.find("grants__grant", { sortField: "name" }).records
    const rows = grants.map((g: any) => ({ id: g.id, name: g.data.name, status: g.data.status ?? null,
      amount: g.data.amount ?? null, deadline: g.data.deadline ?? null }))
    return [
      { type: "heading", level: 1, text: "By status" },
      { type: "kanban", name: "board", object: "grants__grant", field: "status", lanes: STATUSES, onMove: "move",
        columns: [{ key: "name", label: "Grant" }, { key: "amount", label: "Amount" }], rows },
      { type: "heading", level: 1, text: "Report deadlines" },
      { type: "calendar", object: "grants__grant", field: "deadline",
        columns: [{ key: "name", label: "Grant" }], rows: rows.filter((r: any) => r.deadline) },
      { type: "heading", level: 1, text: "Amounts" },
      { type: "grid", name: "amounts", object: "grants__grant", onSave: "save", errors: state?.errors ?? {},
        columns: [{ key: "name", label: "Grant" }, { key: "amount", label: "Amount", edit: true, inputType: "number" },
          { key: "status", label: "Status", edit: true, options: STATUSES }], rows },
    ]
  },
  move: (state: any, event: any) => {
    records.update("grants__grant", event.value.id, { status: event.value.to })
    return state
  },
  save: (_: any, event: any) => {
    const errors: Record<string, string> = {}
    for (const row of event.value) {
      if (typeof row.values.amount === "number" && row.values.amount < 0) {
        errors[row.id] = "An amount can't be below zero"
        continue
      }
      try { records.update("grants__grant", row.id, row.values) } catch (e: any) { errors[row.id] = String(e.message || e) }
    }
    return { errors }
  },
}

export const screens = { overview, pipeline }

// Public pages. One lists the funders in MissionFlow's look. The other is
// the plugin's own HTML with a script that tries to read the app's data as
// whoever opens it, which the page's sandbox must stop.
export const pages = {
  funders() {
    const found = records.find("grants__funder", { pageSize: 100 })
    return {
      title: "Our funders",
      parts: [
        { type: "heading", text: "Thank you to our funders" },
        { type: "table", columns: [{ key: "name", label: "Funder" }], rows: found.records.map((r: any) => ({ name: r.data.name })) },
      ],
    }
  },
  news() {
    return {
      title: "Grant news",
      html: '<main><h1>{{.title}}</h1><p id="script">The script did not run.</p><p id="reach">Not tried yet.</p></main>',
      data: { title: "Grant news" },
      script: `
        document.getElementById("script").textContent = "The script ran."
        const reach = document.getElementById("reach")
        fetch("/api/auth/me", { credentials: "include" })
          .then((r) => r.text().then((body) => { reach.textContent = "The app answered " + r.status + ": " + body }))
          .catch(() => { reach.textContent = "The app's data stayed out of reach." })
      `,
    }
  },
}
