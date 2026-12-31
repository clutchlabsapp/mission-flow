<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { api, type ApiError } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { docs } from '../../help'
import { actionLabel, auditLabel as label, type AuditEntry } from '../../audit'
import { t } from '../../i18n'
import { showMoment } from '../../zone'


const entries = ref<AuditEntry[]>([])
const actions = ref<string[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 50
const action = ref('')
const search = ref('')
const error = ref('')

const pageCount = computed(() => Math.max(Math.ceil(total.value / pageSize), 1))

/// The families a bare prefix filters, offered above the exact actions.
const families = computed(() => [...new Set(actions.value.map((a) => a.split('.')[0]))].sort())

async function load() {
  error.value = ''
  try {
    const params = new URLSearchParams({ page: String(page.value), pageSize: String(pageSize) })
    if (action.value) params.set('action', action.value)
    if (search.value) params.set('search', search.value)
    const result = await api.get<{ entries: AuditEntry[]; total: number }>(`/admin/audit?${params}`)
    entries.value = result.entries
    total.value = result.total
  } catch (e) {
    error.value = (e as ApiError).message
  }
}


function describe(value: unknown): string {
  if (value === null || value === undefined) return '—'
  if (typeof value === 'boolean') return value ? t('common.yes') : t('common.no')
  if (Array.isArray(value)) return value.map(describe).join(', ')
  if (typeof value === 'object') {
    return Object.entries(value as Record<string, unknown>)
      .map(([k, v]) => `${k}: ${describe(v)}`)
      .join('; ')
  }
  return String(value)
}

/// Names first, then alphabetical: JSON object order is arbitrary, and a log
/// whose columns reshuffle between rows is hard to scan.
const DETAIL_ORDER = ['name', 'label', 'email', 'object']

function detailText(entry: AuditEntry) {
  const rank = (key: string) => {
    const index = DETAIL_ORDER.indexOf(key)
    return index === -1 ? DETAIL_ORDER.length : index
  }
  const parts = Object.entries(entry.detail)
    .sort(([a], [b]) => rank(a) - rank(b) || a.localeCompare(b))
    .map(([key, value]) => `${key}: ${describe(value)}`)
  // The id is only worth showing when nothing more readable names the target.
  const named = ['name', 'label', 'email'].some((key) => entry.detail[key])
  if (entry.targetId && !named) {
    parts.unshift(`${entry.targetType ?? 'target'}: ${entry.targetId}`)
  }
  return parts.join(' · ') || '—'
}

function when(value: string) {
  return showMoment(value)
}

watch([action, search], () => { page.value = 1; load() })
watch(page, load)

onMounted(async () => {
  actions.value = await api.get<string[]>('/admin/audit/actions')
  await load()
})
</script>

<template>
  <div class="page-header">
    <div>
      <h1>{{ t('nav.admin.audit') }}</h1>
      <div class="sub">{{ t('auditLog.schemaChangesPermissionChanges') }}</div>
    </div>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>

  <div class="card"><div class="card-body">
    <div class="grid cols-3">
      <div class="field">
        <label for="audit-action">
          {{ t('common.action') }}
          <HelpTip
            :text="t('auditLog.aFamilySuchAs')"
            :label="t('auditLog.helpForAction')"
          />
        </label>
        <select id="audit-action" class="form-select" v-model="action">
          <option value="">{{ t('common.everything') }}</option>
          <optgroup :label="t('auditLog.families')">
            <option v-for="family in families" :key="family" :value="family">{{ family }}</option>
          </optgroup>
          <optgroup :label="t('auditLog.exact')">
            <option v-for="a in actions" :key="a" :value="a">{{ actionLabel(a) }}</option>
          </optgroup>
        </select>
      </div>
      <div class="field">
        <label for="audit-who-or-what">
          {{ t('auditLog.whoOrWhat') }}
          <HelpTip
            :text="t('auditLog.matchesTheEmailOf')"
            :label="t('auditLog.helpForWhoOr')"
          />
        </label>
        <input id="audit-who-or-what" class="form-control" v-model="search" :placeholder="t('auditLog.emailOrId')" />
      </div>
    </div>
  </div></div>

  <div class="card"><div class="card-body">
    <div v-if="entries.length" class="table-wrap">
      <table class="table table-hover align-middle stack">
        <thead>
          <tr>
            <th style="width: 170px">{{ t('common.when') }}</th>
            <th style="width: 150px">{{ t('common.action') }}</th>
            <th style="width: 190px">{{ t('auditLog.who') }}</th>
            <th>{{ t('auditLog.detail') }}</th>
            <th style="width: 120px">
              {{ t('auditLog.from') }}
              <HelpTip
                :text="t('auditLog.theAddressTheRequest')"
                :label="t('auditLog.helpForFrom')"
              />
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="entry in entries" :key="entry.id">
            <td :data-label="t('common.when')" class="muted">{{ when(entry.at) }}</td>
            <td :data-label="t('common.action')">{{ label(entry) }}</td>
            <td :data-label="t('auditLog.who')">
              {{ entry.actorName ?? entry.actorEmail ?? t('auditLog.unknown') }}
              <div v-if="entry.actorName && entry.actorEmail" class="muted" style="font-size: 12px">
                {{ entry.actorEmail }}
              </div>
            </td>
            <td :data-label="t('auditLog.detail')" class="muted">{{ detailText(entry) }}</td>
            <td :data-label="t('auditLog.from')" class="muted">{{ entry.ip ?? '—' }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-else class="empty">{{ t('auditLog.nothingRecordedYet') }}</div>

    <div v-if="pageCount > 1" class="btn-row">
      <button class="btn btn-outline-secondary" :disabled="page <= 1" @click="page -= 1">{{ t('common.previous') }}</button>
      <span class="muted">{{ t('auditLog.pageOfEntries', { page, pageCount, count: total }) }}</span>
      <button class="btn btn-outline-secondary" :disabled="page >= pageCount" @click="page += 1">{{ t('common.next') }}</button>
    </div>
  </div></div>
</template>
