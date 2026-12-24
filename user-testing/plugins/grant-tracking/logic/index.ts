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

export const screens = { overview }
