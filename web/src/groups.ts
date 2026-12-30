import { shownAs, valueType, type ObjectDetail } from './types.ts'
import { t } from './i18n.ts'
import { showMoment } from './zone.ts'

/**
 * A group's heading, read the way the field itself reads: a picklist shows its
 * label rather than its stored value, a checkbox shows Yes or No, and an empty
 * group says so. Charts and tables share this, so a slice and its row never
 * disagree about what they are called.
 */
export function groupLabel(
  keys: (string | null)[],
  summarizeBy: string[],
  schema: ObjectDetail | null,
  /** Names of looked-up records by id, for a group by a lookup. */
  labels: Record<string, string> = {},
): string {
  return keys
    .map((key, level) => {
      const found = schema?.schema.fields.find((f) => f.apiName === summarizeBy[level])
      // A first or last roll-up groups as the field it took.
      const field = found && shownAs(found)
      if (key === null || key === '') return '(blank)'
      // A group by owner is headed by the user's name.
      if (summarizeBy[level] === 'ownerId') return labels[key] ?? key
      if (field?.type === 'checkbox') return key === 'true' ? t('common.yes') : t('common.no')
      if (valueType(field) === 'datetime') return showMoment(key)
      if (field?.type === 'reference' && labels[key]) return labels[key]
      return field?.picklistValues?.find((p) => p.value === key)?.label ?? key
    })
    .join(' · ')
}
