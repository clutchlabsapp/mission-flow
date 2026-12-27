import type { FieldDef, RecordDTO } from './types.ts'

/** One column of a kanban board: a picklist choice and its records. A
 *  value of null is the column for records with no choice. */
export interface KanbanColumn {
  value: string | null
  label: string
  records: RecordDTO[]
}

/**
 * The columns of a kanban board over a picklist: one for each active
 * choice, in the picklist's order, then any retired choice or stray value
 * a record still holds, then one for records with none. Records keep the
 * view's order within their column.
 */
export function kanbanColumns(field: FieldDef, records: RecordDTO[], noneLabel: string): KanbanColumn[] {
  const columns = new Map<string, KanbanColumn>()
  for (const choice of field.picklistValues ?? []) {
    if (choice.active) columns.set(choice.value, { value: choice.value, label: choice.label, records: [] })
  }
  const none: KanbanColumn = { value: null, label: noneLabel, records: [] }
  for (const record of records) {
    const raw = record.data[field.apiName]
    const value = raw === null || raw === undefined || raw === '' ? null : String(raw)
    if (value === null) {
      none.records.push(record)
      continue
    }
    if (!columns.has(value)) {
      const retired = field.picklistValues?.find((c) => c.value === value)
      columns.set(value, { value, label: retired?.label ?? value, records: [] })
    }
    columns.get(value)!.records.push(record)
  }
  return [...columns.values(), none]
}

/** The board after a card moves to a column, for showing the move before
 *  the server has answered. The record is changed in a copy. */
export function moveCard(columns: KanbanColumn[], field: string, id: string, to: string | null): KanbanColumn[] {
  let moved: RecordDTO | undefined
  const without = columns.map((column) => {
    const found = column.records.find((r) => r.id === id)
    if (found) moved = found
    return found ? { ...column, records: column.records.filter((r) => r.id !== id) } : column
  })
  if (!moved) return columns
  const changed = { ...moved, data: { ...moved.data, [field]: to } }
  return without.map((column) => (column.value === to ? { ...column, records: [changed, ...column.records] } : column))
}
