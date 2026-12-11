// The "Grants by funder" screen. render draws it from the state; the
// handlers named by onChange run in the background when a control changes,
// and return the new state, after which render runs again.
import { records } from "mission-flow"
import { today } from "./dates"

interface State {
  funder: string // a funder's id, or "" for all
  status: string // "", applied, awarded or declined
  search: string
}

const start: State = { funder: "", status: "", search: "" }

// Whole dollars with commas. The sandbox has no locale formatting, so this
// does it by hand.
const money = (n: number) => "$" + Math.round(n).toString().replace(/\B(?=(\d{3})+(?!\d))/g, ",")

export const overview = {
  render(saved: State | null) {
    const state = saved ?? start
    const funders = records.find("grants__funder", { sortField: "name", pageSize: 200 })

    const filters: { field: string; op: string; value: string }[] = []
    if (state.funder) filters.push({ field: "funder", op: "eq", value: state.funder })
    if (state.status) filters.push({ field: "status", op: "eq", value: state.status })
    const grants = records.find("grants__grant", {
      filters, search: state.search, sortField: "deadline", sortDirection: "asc", pageSize: 200,
    })

    const awarded = grants.records.filter((g: any) => g.data.status === "awarded")
    const total = awarded.reduce((sum: number, g: any) => sum + (g.data.amount ?? 0), 0)
    const next = grants.records.map((g: any) => g.data.deadline).filter((d: string) => d && d >= today()).sort()[0]

    return [
      { type: "text", tone: "muted", text: "Pick a funder or status to narrow the grants. The figures update as you go." },
      {
        type: "row",
        children: [
          {
            type: "select", name: "funder", label: "Funder", value: state.funder, onChange: "pickFunder",
            options: [{ value: "", label: "All funders" },
              ...funders.records.map((f: any) => ({ value: f.id, label: f.data.name }))],
          },
          {
            type: "select", name: "status", label: "Status", value: state.status, onChange: "pickStatus",
            options: [{ value: "", label: "Any status" }, { value: "applied", label: "Applied" },
              { value: "awarded", label: "Awarded" }, { value: "declined", label: "Declined" }],
          },
          { type: "input", name: "search", label: "Search", value: state.search, onChange: "searchFor" },
        ],
      },
      {
        type: "stats",
        items: [
          { label: "Grants", value: grants.total },
          { label: "Awarded", value: money(total) },
          { label: "Next report due", value: next ?? "None" },
        ],
      },
      {
        type: "table", object: "grants__grant", empty: "No grants match.",
        columns: [
          { key: "name", label: "Grant", link: true },
          { key: "funder", label: "Funder" },
          { key: "status", label: "Status" },
          { key: "amount", label: "Amount" },
          { key: "deadline", label: "Report deadline" },
        ],
        rows: grants.records.map((g: any) => ({
          id: g.id,
          name: g.data.name,
          funder: g.references.funder?.label ?? "",
          status: g.data.status ?? "",
          amount: g.data.amount == null ? "" : money(g.data.amount),
          deadline: g.data.deadline ?? "",
        })),
      },
      ...(state.funder || state.status || state.search
        ? [{ type: "button", label: "Clear", onClick: "clear" }]
        : []),
    ]
  },

  pickFunder: (state: State | null, event: { value: string }) => ({ ...(state ?? start), funder: event.value }),
  pickStatus: (state: State | null, event: { value: string }) => ({ ...(state ?? start), status: event.value }),
  searchFor: (state: State | null, event: { value: string }) => ({ ...(state ?? start), search: event.value }),
  clear: () => start,
}
