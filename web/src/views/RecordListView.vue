<script setup lang="ts">
import { TYPING_PAUSE } from '../typing'
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import HelpTip from '../components/HelpTip.vue'
import ViewBody from '../components/ViewBody.vue'
import { addSortParams, nextSort } from '../columnSort'
import type { ColumnSort, ObjectDetail, SavedView, ViewResult } from '../types'
import { t } from '../i18n'
import { slowness } from '../slow'

const route = useRoute()
const router = useRouter()

const detail = ref<ObjectDetail | null>(null)
const views = ref<SavedView[]>([])
const current = ref<SavedView | null>(null)
const result = ref<ViewResult | null>(null)
const search = ref('')
/// A column header clicked: reorders the list without changing the view.
const sort = ref<ColumnSort | null>(null)
const page = ref(1)
const error = ref('')
/** "Loading…" once a load takes longer than a moment. */
const loading = ref(false)
const track = slowness((on) => (loading.value = on))

const objectApiName = computed(() => route.params.object as string)
const rowLimit = computed(() => result.value?.definition.rowLimit ?? 50)
const pageCount = computed(() => Math.ceil((result.value?.page.total ?? 0) / rowLimit.value))

/// Which view each object was last left on, so coming back lands where you were.
const remembered = (object: string) => {
  try { return localStorage.getItem(`mission-flow-view-${object}`) } catch { return null }
}
const remember = (object: string, id: string) => {
  try { localStorage.setItem(`mission-flow-view-${object}`, id) } catch { /* storage may be blocked */ }
}

function load() {
  return track(loadNow)
}

async function loadNow() {
  error.value = ''
  page.value = 1
  // App-wide search's "see all" arrives with its term already filled in.
  search.value = typeof route.query.search === 'string' ? route.query.search : ''
  sort.value = null
  try {
    detail.value = await api.get<ObjectDetail>(`/metadata/objects/${objectApiName.value}`)
    views.value = await api.get<SavedView[]>(`/views?object=${objectApiName.value}`)
    // A link naming a view wins, then the view this person pinned, then the
    // one they left the list on, then the object's default.
    const wanted = (route.query.view as string) || views.value.find((v) => v.pinned)?.id || remembered(objectApiName.value)
    current.value = views.value.find((v) => v.id === wanted)
      ?? views.value.find((v) => v.isDefault)
      ?? views.value[0]
      ?? null
    await run()
  } catch (e) {
    error.value = (e as Error).message
  }
}

/** The view run with more of the query, such as a calendar's days. */
function runWith(extra: URLSearchParams) {
  const params = new URLSearchParams(extra)
  if (search.value) params.set('search', search.value)
  return api.get<ViewResult>(`/views/${current.value!.id}/run?${params}`)
}

/** Pages of a table or grid. A board or a calendar shows its records whole. */
const paged = computed(() => ['table', 'grid', undefined].includes(result.value?.definition.layout))

async function run() {
  if (!current.value) return
  const params = new URLSearchParams({ page: String(page.value) })
  if (search.value) params.set('search', search.value)
  addSortParams(params, sort.value)
  result.value = await track(api.get<ViewResult>(`/views/${current.value.id}/run?${params}`))
}

function chooseView(id: string) {
  current.value = views.value.find((v) => v.id === id) ?? current.value
  if (current.value) remember(objectApiName.value, current.value.id)
  page.value = 1
  sort.value = null
  router.replace({ query: { ...route.query, view: id } })
  run()
}

/// Pinning a view makes the list open on it, on any device, until another
/// is pinned or this one is unpinned.
const pinError = ref('')
const pinBusy = ref(false)
async function togglePin() {
  const view = current.value
  if (!view || pinBusy.value) return
  pinBusy.value = true
  pinError.value = ''
  try {
    const on = !view.pinned
    if (on) await api.put(`/views/${view.id}/pin`, {})
    else await api.del(`/views/${view.id}/pin`)
    for (const v of views.value) v.pinned = on && v.id === view.id
  } catch (e) {
    pinError.value = e instanceof Error ? e.message : t('recordList.couldNotPin')
  } finally {
    pinBusy.value = false
  }
}

function sortBy(field: string) {
  sort.value = nextSort(field, sort.value ?? result.value?.definition.sorts[0])
  page.value = 1
  run()
}

function turnPage(delta: number) {
  page.value += delta
  run()
}

let searchTimer: number | undefined
function onSearch() {
  window.clearTimeout(searchTimer)
  searchTimer = window.setTimeout(() => { page.value = 1; run() }, TYPING_PAUSE)
}

watch(() => [route.params.object, route.query.search], load, { immediate: true })
</script>

<template>
  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <p v-if="loading" class="loading-note" role="status">{{ t('common.loading') }}</p>
  <template v-if="detail">
    <div class="page-header">
      <div>
        <h1>{{ detail.schema.labelPlural }}</h1>
        <div class="sub">{{ t('common.recordCount', { count: result?.page.total ?? 0 }) }}</div>
      </div>
      <router-link v-if="detail.permission.create" class="btn btn-primary" :to="`/o/${detail.schema.apiName}/new`">
        {{ t('common.newOf', { label: detail.schema.label }) }}
      </router-link>
    </div>

    <div class="card"><div class="card-body">
      <div class="toolbar">
        <div class="view-picker">
          <select v-if="views.length > 1" class="form-select" :aria-label="t('common.view')" :value="current?.id" @change="chooseView(($event.target as HTMLSelectElement).value)">
            <option v-for="view in views" :key="view.id" :value="view.id">{{ view.name }}</option>
          </select>
          <strong v-else-if="current">{{ current.name }}</strong>
          <button
            v-if="current && views.length > 1" type="button" class="btn btn-outline-secondary icon-button pin-toggle view-pin" :class="{ on: current.pinned }"
            :aria-pressed="!!current.pinned" :disabled="pinBusy"
            :title="pinError || (current.pinned ? t('recordList.unpinView') : t('recordList.pinView'))"
            :aria-label="current.pinned ? t('recordList.unpinView') : t('recordList.pinView')" @click="togglePin"
          >📌</button>
          <HelpTip
            :text="t('recordList.aViewDecidesWhich')"
            :label="t('recordList.helpForViews')"
          />
          <router-link v-if="current?.canEdit" class="btn btn-outline-secondary" :to="`/views/${current.id}/edit`">{{ t('recordList.editView') }}</router-link>
          <router-link class="btn btn-outline-secondary" :to="`/views/new?object=${objectApiName}`">{{ t('common.newView') }}</router-link>
        </div>
        <input class="form-control" v-model="search" type="search" :placeholder="t('common.search')" @input="onSearch" />
      </div>

      <ViewBody v-if="result" :result="result" :schema="detail" sortable :sort="sort" :fetch="runWith" @sort="sortBy" />

      <div v-if="result && paged && pageCount > 1 && result.definition.showRows" class="btn-row" style="margin-top: 14px">
        <button class="btn btn-outline-secondary" :disabled="page === 1" @click="turnPage(-1)">{{ t('common.previous') }}</button>
        <span class="muted">{{ t('common.pageOf', { page, pages: pageCount }) }}</span>
        <button class="btn btn-outline-secondary" :disabled="page >= pageCount" @click="turnPage(1)">{{ t('common.next') }}</button>
      </div>
    </div></div>
  </template>
</template>
