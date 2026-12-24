import { records } from "mission-flow"

export const overview = {
  render(state: any) {
    const status = state?.status ?? ""
    const loans = records.find("loans__loan", { filters: status ? [{ field: "status", op: "eq", value: status }] : [] })
    const deposits = loans.records.reduce((sum: number, l: any) => sum + (l.data.deposit ?? 0), 0)
    return [
      { type: "row", children: [{ type: "select", name: "status", label: "Status", value: status, onChange: "pickStatus",
        options: [{ value: "", label: "Any" }, { value: "reserved", label: "Reserved" }, { value: "out", label: "Out" }] }] },
      { type: "stats", items: [{ label: "Loans", value: loans.total }, { label: "Deposits", value: "$" + deposits }] },
      { type: "table", object: "loans__loan", columns: [{ key: "name", label: "Loan", link: true }, { key: "item", label: "Item" }],
        rows: loans.records.map((l: any) => ({ id: l.id, name: l.data.name, item: l.references.item?.label ?? "" })) },
      ...(status ? [{ type: "button", label: "Clear", onClick: "clear" }] : []),
    ]
  },
  pickStatus: (_: any, event: any) => ({ status: event.value }),
  clear: () => ({ status: "" }),
}
