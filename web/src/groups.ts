import type { ObjectDetail } from './types'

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
): string {
  return keys
    .map((key, level) => {
      const field = schema?.schema.fields.find((f) => f.apiName === summarizeBy[level])
      if (key === null || key === '') return '(blank)'
      if (field?.type === 'checkbox') return key === 'true' ? 'Yes' : 'No'
      return field?.picklistValues?.find((p) => p.value === key)?.label ?? key
    })
    .join(' · ')
}
