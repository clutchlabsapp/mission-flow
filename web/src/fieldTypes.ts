import { t } from './i18n.ts'
import type { FieldType } from './types'

/** What people call a kind of field. */
export const typeLabel = (type: FieldType) => t(`fieldType.${type}`)

/** A currency field's value as money. Every amount is in US dollars. */
export const formatMoney = (value: number) =>
  new Intl.NumberFormat(undefined, { style: 'currency', currency: 'USD' }).format(value)
