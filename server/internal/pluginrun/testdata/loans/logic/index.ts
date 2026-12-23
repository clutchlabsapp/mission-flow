// A small plugin for the tests, with objects, a check and a screen.
import { ValidationError } from "mission-flow"
import { overview } from "./overview"

export function beforeSave(record: any) {
  const loan = record.data
  if (loan.deposit < 0) throw new ValidationError([{ field: "deposit", message: "A deposit can't be negative" }])
  if (loan.status === "out" && !loan.dueDate) {
    return { changes: { dueDate: new Date(Date.now() + 14 * 86_400_000).toISOString().slice(0, 10) } }
  }
}

export const screens = { overview }
