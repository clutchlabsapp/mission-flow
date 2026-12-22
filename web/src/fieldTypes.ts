import { t } from './i18n.ts'
import type { FieldType } from './types'

/** What people call a kind of field. */
export const typeLabel = (type: FieldType) => t(`fieldType.${type}`)
