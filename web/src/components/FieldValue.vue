<script setup lang="ts">
import { computed } from 'vue'
import { shownAs, valueType, type FieldDef } from '../types'
import FieldValue from './FieldValue.vue'
import { t } from '../i18n'
import { showMoment } from '../zone'
import { choiceLabel } from '../places'

const props = defineProps<{
  field: FieldDef
  value: unknown
  reference?: { id: string; label: string } | null
  /** Show a repeating section's rows in full, rather than counting them. */
  full?: boolean
  /** Names of looked-up records by id, for lookups in a repeating section's rows. */
  labels?: Record<string, string>
}>()

const rows = computed(() => (Array.isArray(props.value) ? (props.value as Record<string, unknown>[]) : []))

const rowReference = (column: FieldDef, value: unknown) =>
  column.type === 'reference' && typeof value === 'string' && props.labels ? { id: value, label: props.labels[value] ?? value } : null

/** Schemes a URL field may link to; `javascript:` and the like would run as script. */
const LINK_SCHEMES = new Set(['http', 'https', 'mailto'])

/**
 * The link for a URL field, or null when it is unsafe to follow. Mirrors the
 * server's check, for values stored before it existed.
 */
const href = computed(() => {
  const text = String(props.value ?? '')
  // Browsers ignore tabs and newlines inside a scheme, so strip them first.
  const scheme = /^([a-z][a-z0-9+.-]*):/i.exec(text.replace(/[\u0000- \u007f]/g, ''))?.[1]
  return !scheme || LINK_SCHEMES.has(scheme.toLowerCase()) ? text : null
})

/** A roll-up shows as the field it gives: its picklist labels, or a link
 *  to the record a first or last lookup names. */
const shown = computed(() => shownAs(props.field))

/** A formula or roll-up shows as the kind of answer it gives. */
const kind = computed(() => (props.field.type === 'formula' ? (props.field.formulaReturnType ?? 'formula') : valueType(props.field)))

const display = computed(() => {
  const v = props.value
  if (v === null || v === undefined || v === '') return '—'
  switch (kind.value) {
    case 'checkbox':
      return v ? t('common.yes') : t('common.no')
    case 'currency':
      return new Intl.NumberFormat(undefined, { style: 'currency', currency: 'USD' }).format(Number(v))
    case 'percent':
      return `${v}%`
    case 'multipicklist':
      return (Array.isArray(v) ? v : String(v).split(';'))
        .map((s) => shown.value.picklistValues?.find((p) => p.value === s)?.label ?? s)
        .join(', ')
    case 'picklist': {
      const choice = shown.value.picklistValues?.find((p) => p.value === v)
      return choice ? choiceLabel(shown.value, choice) : String(v)
    }
    case 'repeat':
      return t('fieldValue.rows', { count: rows.value.length })
    case 'datetime':
      return showMoment(String(v))
    default:
      return shown.value.type === 'reference' ? (props.reference?.label ?? String(v)) : String(v)
  }
})
</script>

<template>
  <router-link v-if="shown.type === 'reference' && shown.referenceTo && value" :to="`/o/${shown.referenceTo}/${value}`">
    {{ reference?.label ?? display }}
  </router-link>
  <a v-else-if="shown.type === 'email' && value" :href="`mailto:${value}`">{{ display }}</a>
  <a v-else-if="shown.type === 'url' && value && href" :href="href" target="_blank" rel="noreferrer">{{ display }}</a>
  <table v-else-if="field.type === 'repeat' && full && rows.length" class="table table-sm repeat-rows">
    <thead>
      <tr><th v-for="column in field.fields ?? []" :key="column.apiName">{{ column.label }}</th></tr>
    </thead>
    <tbody>
      <tr v-for="(row, index) in rows" :key="index">
        <td v-for="column in field.fields ?? []" :key="column.apiName" :data-label="column.label">
          <FieldValue :field="column" :value="row[column.apiName]" :reference="rowReference(column, row[column.apiName])" />
        </td>
      </tr>
    </tbody>
  </table>
  <span v-else>{{ display }}</span>
</template>
