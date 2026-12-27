import type { ScreenColumn, ScreenNode } from './pluginScreens.ts'
import type { FieldDef, FieldType, ObjectDetail, RecordDTO, ViewResult } from './types.ts'

// A plugin screen's kanban, calendar or grid, put the way a view's records
// are, so the view's own components draw it. Its rows are records, its
// columns fields, and what may change is what the plugin has a handler for.

const BOX_TYPES: Record<string, FieldType> = { number: 'number', date: 'date', email: 'email', checkbox: 'checkbox', textarea: 'textarea' }

function fieldOf(column: ScreenColumn): FieldDef {
  const type: FieldType = column.options?.length ? 'picklist' : BOX_TYPES[column.inputType ?? ''] ?? 'text'
  return {
    apiName: column.key, label: column.label, type,
    picklistValues: column.options?.map((o) => ({ value: o.value, label: o.label, active: true })),
  } as FieldDef
}

/** The view result and schema a layout component takes for a screen's piece. */
export function asView(node: ScreenNode): { result: ViewResult; schema: ObjectDetail } {
  const columns = (node.columns ?? []).map(fieldOf)
  const fields = [...columns]
  const access: Record<string, 'edit' | 'read'> = {}
  for (const c of node.columns ?? []) access[c.key] = node.type === 'grid' && c.edit && node.onSave ? 'edit' : 'read'
  const rows = node.rows ?? []
  if (node.type === 'kanban' && node.field) {
    const lane = { apiName: node.field, label: node.field, type: 'picklist', picklistValues: (node.lanes ?? []).map((l) => ({ ...l, active: true })) } as FieldDef
    const at = fields.findIndex((f) => f.apiName === node.field)
    if (at >= 0) fields[at] = { ...lane, label: fields[at].label }
    else fields.push(lane)
    access[node.field] = node.onMove ? 'edit' : 'read'
  }
  if (node.type === 'calendar') {
    // A moment has a time; a day alone is a date.
    const timed = rows.some((r) => typeof r[node.field ?? ''] === 'string' && String(r[node.field!]).includes('T'))
    for (const key of [node.field, node.end]) {
      if (!key) continue
      const def = { apiName: key, label: key, type: timed ? 'datetime' : 'date' } as FieldDef
      const at = fields.findIndex((f) => f.apiName === key)
      if (at >= 0) fields[at] = { ...def, label: fields[at].label }
      else fields.push(def)
    }
  }
  const records: RecordDTO[] = rows.map((row) => ({
    id: String(row.id), objectApiName: node.object ?? '', data: { ...row }, references: {}, canEdit: true, canDelete: false,
  }) as unknown as RecordDTO)
  const result = {
    definition: {
      objectApiName: node.object ?? '', columns: columns.map((c) => c.apiName), filters: [], sorts: [], rowLimit: rows.length,
      summarizeBy: [], aggregates: [], showRows: true, layout: node.type as 'kanban' | 'calendar' | 'grid',
      layoutField: node.field, endField: node.end,
    },
    columns: columns.map((c) => fields.find((f) => f.apiName === c.apiName)!),
    page: { records, total: records.length },
    summary: null,
  } as unknown as ViewResult
  const schema = { schema: { apiName: node.object ?? '', fields }, permission: {}, fieldAccess: access } as unknown as ObjectDetail
  return { result, schema }
}
