import { valueType, type FieldDef, type FilterOperator } from './types.ts'
import { t } from './i18n.ts'

/// The operators any field can be filtered with.
export const OPERATORS: { value: FilterOperator; label: string }[] = [
  { value: 'eq', get label() { return t('dateFilters.equals') } },
  { value: 'ne', get label() { return t('dateFilters.notEqualTo') } },
  { value: 'lt', get label() { return t('dateFilters.lessThan') } },
  { value: 'lte', get label() { return t('dateFilters.atMost') } },
  { value: 'gt', get label() { return t('dateFilters.greaterThan') } },
  { value: 'gte', get label() { return t('dateFilters.atLeast') } },
  { value: 'contains', get label() { return t('dateFilters.contains') } },
  { value: 'startsWith', get label() { return t('dateFilters.startsWith') } },
  { value: 'includes', get label() { return t('dateFilters.includes') } },
  { value: 'isNull', get label() { return t('dateFilters.isBlank') } },
  { value: 'notNull', get label() { return t('dateFilters.isNotBlank') } },
]

/// Filters that compare a date with today, so a view keeps up by itself.
/// "Today" is the server's UTC date, the same one a formula's TODAY() gives.
export const DATE_OPERATORS: { value: FilterOperator; label: string }[] = [
  { value: 'today', get label() { return t('dateFilters.isToday') } },
  { value: 'lastDays', get label() { return t('dateFilters.isInTheLast') } },
  { value: 'nextDays', get label() { return t('dateFilters.isInTheNext') } },
  { value: 'thisWeek', get label() { return t('dateFilters.isThisWeek') } },
  { value: 'thisMonth', get label() { return t('dateFilters.isThisMonth') } },
  { value: 'thisYear', get label() { return t('dateFilters.isThisYear') } },
  { value: 'beforeToday', get label() { return t('dateFilters.isBeforeToday') } },
  { value: 'afterToday', get label() { return t('dateFilters.isAfterToday') } },
]

/** Whether the field holds a date or a moment, a formula's or roll-up's by what it gives. */
export function isDateField(field?: FieldDef | null): boolean {
  const type = valueType(field)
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
