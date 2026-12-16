import type { FieldDef, FilterOperator } from './types'

/// Filters that compare a date with today, so a view keeps up by itself.
/// "Today" is the server's UTC date, the same one a formula's TODAY() gives.
export const DATE_OPERATORS: { value: FilterOperator; label: string }[] = [
  { value: 'today', label: 'is today' },
  { value: 'lastDays', label: 'is in the last … days' },
  { value: 'nextDays', label: 'is in the next … days' },
  { value: 'thisWeek', label: 'is this week' },
  { value: 'thisMonth', label: 'is this month' },
  { value: 'thisYear', label: 'is this year' },
  { value: 'beforeToday', label: 'is before today' },
  { value: 'afterToday', label: 'is after today' },
]

/** Whether the field holds a date or a moment, a formula's by what it gives. */
export function isDateField(field?: FieldDef | null): boolean {
  const type = field?.type === 'formula' ? field.formulaReturnType : field?.type
  return type === 'date' || type === 'datetime'
}

/** The operators that take a number of days as their value. */
export function needsDays(op: FilterOperator): boolean {
  return op === 'lastDays' || op === 'nextDays'
}

/** Whether a filter with this operator has a value to type. */
export function takesValue(op: FilterOperator): boolean {
  if (op === 'isNull' || op === 'notNull') return false
  return needsDays(op) || !DATE_OPERATORS.some((d) => d.value === op)
}
