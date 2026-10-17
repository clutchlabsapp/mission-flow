<script setup lang="ts">
import { computed } from 'vue'
import type { FieldDef } from '../types'

const props = defineProps<{ field: FieldDef; value: unknown; reference?: { id: string; label: string } | null }>()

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

const display = computed(() => {
  const v = props.value
  if (v === null || v === undefined || v === '') return '—'
  switch (props.field.type) {
    case 'checkbox':
      return v ? 'Yes' : 'No'
    case 'currency':
      return new Intl.NumberFormat(undefined, { style: 'currency', currency: 'USD' }).format(Number(v))
    case 'percent':
      return `${v}%`
    case 'multipicklist':
      return (Array.isArray(v) ? v : String(v).split(';'))
        .map((s) => props.field.picklistValues?.find((p) => p.value === s)?.label ?? s)
        .join(', ')
    case 'picklist':
      return props.field.picklistValues?.find((p) => p.value === v)?.label ?? String(v)
    case 'datetime':
      return new Date(String(v)).toLocaleString()
    default:
      return props.field.type === 'reference' ? (props.reference?.label ?? String(v)) : String(v)
  }
})
</script>

<template>
  <router-link v-if="field.type === 'reference' && value" :to="`/o/${field.referenceTo}/${value}`">
    {{ reference?.label ?? display }}
  </router-link>
  <a v-else-if="field.type === 'email' && value" :href="`mailto:${value}`">{{ display }}</a>
  <a v-else-if="field.type === 'url' && value && href" :href="href" target="_blank" rel="noreferrer">{{ display }}</a>
  <span v-else>{{ display }}</span>
</template>
