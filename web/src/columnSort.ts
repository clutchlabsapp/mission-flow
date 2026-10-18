import type { ColumnSort } from './types'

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
