import { t } from './i18n.ts'
import { choicesFor } from './places.ts'
import { shownAs, valueType, type FieldDef, type FilterOperator } from './types.ts'

// A filter on a field with set values offers those values to pick, rather
// than a box where a typo quietly matches nothing.

/** The operators that compare with one whole value, which a list can offer. */
const PICKS: FilterOperator[] = ['eq', 'ne', 'includes']

/** The values a filter on this field can pick from, or none to type one. */
export function filterChoices(field: FieldDef | undefined, op: FilterOperator): { value: string; label: string }[] | undefined {
  if (!field || !PICKS.includes(op)) return undefined
  const kind = valueType(field)
  if (kind === 'checkbox') return [{ value: 'true', label: t('common.yes') }, { value: 'false', label: t('common.no') }]
  if (kind === 'picklist' || kind === 'multipicklist') {
    const shown = shownAs(field)
    return shown.picklistValues?.length ? choicesFor(shown) : undefined
  }
  return undefined
}
