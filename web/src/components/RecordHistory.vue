<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import HelpTip from './HelpTip.vue'
import { api, type ApiError } from '../api'
import { docs } from '../help'
import { t } from '../i18n'
import { isMoment, showMoment } from '../zone'

const props = defineProps<{ object: string; recordId: string }>()

interface HistoryEntry {
  id: number
  changedAt: string
  changeType: string
  field: string | null
  fieldLabel: string | null
  oldValue: unknown
  newValue: unknown
  oldLabel: string | null
  newLabel: string | null
  actorId: string | null
  actorName: string | null
  viaPlugin?: string | null
}

const entries = ref<HistoryEntry[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 20
const loaded = ref(false)
const error = ref('')

const pageCount = computed(() => Math.max(Math.ceil(total.value / pageSize), 1))

async function load() {
  error.value = ''
  try {
    const result = await api.get<{ entries: HistoryEntry[]; total: number }>(
      `/records/${props.object}/${props.recordId}/history?page=${page.value}&pageSize=${pageSize}`,
    )
    entries.value = result.entries
    total.value = result.total
  } catch (e) {
    error.value = (e as ApiError).message
  }
  loaded.value = true
}

/// Renders a stored value the way the audit trail should read it: a blank is
/// named rather than shown as empty, and a snapshot lists what was set.
function display(value: unknown): string {
  if (value === null || value === undefined || value === '') return '—'
  if (typeof value === 'boolean') return value ? t('common.yes') : t('common.no')
  // A repeating section's rows each read as (name: Ann, age: 7).
  if (Array.isArray(value)) {
    return value.map((v) => (v && typeof v === 'object' && !Array.isArray(v) ? `(${display(v)})` : display(v))).join('; ')
  }
  if (typeof value === 'object') {
    // Sorted: a snapshot comes back as a JSON object, whose key order is
    // arbitrary, and a list that reshuffles between entries is hard to read.
    const fields = Object.entries(value as Record<string, unknown>).sort(([a], [b]) => a.localeCompare(b))
    if (!fields.length) return '—'
    return fields.map(([key, v]) => `${key}: ${display(v)}`).join(', ')
  }
  return isMoment(String(value)) ? showMoment(String(value)) : String(value)
}

function describe(entry: HistoryEntry): string {
  switch (entry.changeType) {
    case 'created': return t('recordHistory.created')
    case 'deleted': return t('recordHistory.deleted')
    case 'ownerChanged': return t('recordHistory.ownerChanged')
    default: return entry.fieldLabel ?? entry.field ?? t('recordHistory.changed')
  }
}

function when(value: string) {
  return showMoment(value)
}

watch(() => [props.object, props.recordId], () => { page.value = 1; load() }, { immediate: true })
watch(page, load)
</script>

<template>
  <div class="card"><div class="card-body">
    <div class="section-title">
      {{ t('recordHistory.history') }}
      <HelpTip
        :text="t('recordHistory.everyTrackedFieldChange', { fieldHistory: docs.fieldHistory })"
        :label="t('recordHistory.helpForHistory')"
      />
    </div>

    <div v-if="error" class="alert alert-danger">{{ error }}</div>

    <div v-if="entries.length" class="table-wrap">
      <table class="table table-hover align-middle stack">
        <thead>
          <tr>
            <th style="width: 170px">{{ t('common.when') }}</th>
            <th style="width: 150px">{{ t('recordHistory.what') }}</th>
            <th>{{ t('recordHistory.from') }}</th>
            <th>{{ t('recordHistory.to') }}</th>
            <th style="width: 150px">{{ t('common.by') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="entry in entries" :key="entry.id">
            <td :data-label="t('common.when')" class="muted">{{ when(entry.changedAt) }}</td>
            <td :data-label="t('recordHistory.what')">{{ describe(entry) }}</td>
            <td :data-label="t('recordHistory.from')" class="muted">{{ entry.oldLabel ?? display(entry.oldValue) }}</td>
            <td :data-label="t('recordHistory.to')">{{ entry.newLabel ?? display(entry.newValue) }}</td>
            <td :data-label="t('common.by')" class="muted">
              {{ entry.actorName ?? '—' }}
              <div v-if="entry.viaPlugin" class="small">{{ t('recordHistory.viaThePlugin', { viaPlugin: entry.viaPlugin }) }}</div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-else-if="loaded" class="empty">{{ t('recordHistory.noChangesRecordedYet') }}</div>

    <div v-if="pageCount > 1" class="btn-row">
      <button class="btn btn-outline-secondary" :disabled="page <= 1" @click="page -= 1">{{ t('common.previous') }}</button>
      <span class="muted">{{ t('common.pageOf', { page, pages: pageCount }) }}</span>
      <button class="btn btn-outline-secondary" :disabled="page >= pageCount" @click="page += 1">{{ t('common.next') }}</button>
    </div>
  </div></div>
</template>
