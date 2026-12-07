import type { ColumnSort, FieldDef, RecordDTO } from './types'

/**
 * The order after clicking a column header: the column already sorting flips
 * direction, any other starts ascending. `current` is whatever order is in
 * effect — a header clicked earlier, or the view's own first sort.
 */
export function nextSort(field: string, current: ColumnSort | null | undefined): ColumnSort {
  if (current?.field === field) return { field, direction: current.direction === 'asc' ? 'desc' : 'asc' }
  return { field, direction: 'asc' }
}

/** Adds a clicked sort to a view run's query string. */
export function addSortParams(params: URLSearchParams, sort: ColumnSort | null) {
  if (!sort) return
  params.set('sortField', sort.field)
  params.set('sortDirection', sort.direction)
}

/// Numbers inside text sort as numbers ("Item 2" before "Item 10"), and case
/// and accents do not split otherwise equal words apart.
const collator = new Intl.Collator(undefined, { numeric: true, sensitivity: 'base' })

/** What a value sorts by: what the reader sees, or null for a blank. */
function sortKey(column: FieldDef, record: RecordDTO): string | number | null {
  const value = record.data[column.apiName]
  if (value === null || value === undefined || value === '') return null
  if (column.type === 'reference') return record.references[column.apiName]?.label ?? String(value)
  if (column.type === 'picklist') return column.picklistValues?.find((p) => p.value === value)?.label ?? String(value)
  if (Array.isArray(value)) return value.join(', ')
  if (typeof value === 'boolean') return value ? 1 : 0
  if (typeof value === 'number') return value
  return String(value)
}

/**
 * Sorts records already on the page by a column the database cannot order —
 * a formula, an encrypted field, a related record's field. Only these rows
 * move, so the result is the page's order, not the whole list's. Blanks go
 * last either way, and ties keep the order they arrived in.
 */
export function sortShown(records: RecordDTO[], column: FieldDef, direction: ColumnSort['direction']): RecordDTO[] {
  const factor = direction === 'asc' ? 1 : -1
  return records
    .map((record) => ({ record, key: sortKey(column, record) }))
    .sort((a, b) => {
      if (a.key === null || b.key === null) return a.key === b.key ? 0 : a.key === null ? 1 : -1
      if (typeof a.key === 'number' && typeof b.key === 'number') return (a.key - b.key) * factor
      return collator.compare(String(a.key), String(b.key)) * factor
    })
    .map(({ record }) => record)
}
