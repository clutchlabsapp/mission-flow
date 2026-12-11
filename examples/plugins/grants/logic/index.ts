// Grant Tracking: the logic and screen of the sample plugin.
import { records, ValidationError } from "mission-flow"
import { addDays, today } from "./dates"
import { overview } from "./overview"

interface Grant {
  name: string
  amount?: number | null
  status?: string | null
  deadline?: string | null
}

// Runs before each grant is saved. It may refuse the save, or fill in values.
export function beforeSave(record: { data: Grant; isNew: boolean }) {
  const grant = record.data
  if (grant.amount != null && grant.amount <= 0) {
    throw new ValidationError([{ field: "amount", message: "A grant's amount must be more than zero" }])
  }
  if (grant.status === "awarded" && grant.amount == null) {
    return { errors: [{ field: "amount", message: "Enter the amount awarded" }] }
  }
  // An awarded grant with no report deadline gets one 90 days out.
  if (grant.status === "awarded" && !grant.deadline) {
    return { changes: { deadline: addDays(new Date(), 90) } }
  }
}

// Runs once a day: logs the reports due in the next two weeks.
export const schedules = {
  remindDeadlines() {
    const due = records.find("grants__grant", {
      filters: [
        { field: "deadline", op: "gte", value: today() },
        { field: "deadline", op: "lte", value: addDays(new Date(), 14) },
      ],
    })
    for (const grant of due.records) {
      console.log(`Report for "${grant.data.name}" is due ${grant.data.deadline}`)
    }
  },
}

// The screens this plugin draws, by the ids in its manifest.
export const screens = { overview }
