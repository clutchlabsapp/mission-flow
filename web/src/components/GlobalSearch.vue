<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'

interface Match { id: string; objectApiName: string; label: string; rank: number }
interface MatchGroup { objectApiName: string; label: string; labelPlural: string; matches: Match[]; more: boolean }
interface SearchResults { term: string; groups: MatchGroup[] }

/** One row the keyboard can land on: a record, or an object's "see all". */
interface Row { key: string; to: string; group: MatchGroup; match?: Match }

const MINIMUM = 3

const router = useRouter()
const route = useRoute()
const input = ref<HTMLInputElement | null>(null)
const term = ref('')
const results = ref<SearchResults | null>(null)
const open = ref(false)
const loading = ref(false)
const error = ref('')
const active = ref(0)
const isMac = /Mac|iPhone|iPad/.test(navigator.platform)

const rows = computed<Row[]>(() => {
  const out: Row[] = []
  for (const group of results.value?.groups ?? []) {
    for (const match of group.matches) {
      out.push({ key: `${group.objectApiName}/${match.id}`, to: `/o/${group.objectApiName}/${match.id}`, group, match })
    }
    if (group.more) {
      const search = encodeURIComponent(results.value!.term)
      out.push({ key: `${group.objectApiName}/more`, to: `/o/${group.objectApiName}?search=${search}`, group })
    }
  }
  return out
})
const rowsByGroup = computed(() => {
  const map = new Map<string, { row: Row; index: number }[]>()
  rows.value.forEach((row, index) => {
    const list = map.get(row.group.objectApiName) ?? []
    list.push({ row, index })
    map.set(row.group.objectApiName, list)
  })
  return map
})
const tooShort = computed(() => term.value.trim().length < MINIMUM)

// Only the newest search's answer is shown; a slow earlier one that
// arrives late is dropped.
let sequence = 0
let timer: number | undefined
watch(term, () => {
  window.clearTimeout(timer)
  error.value = ''
  if (tooShort.value) {
    sequence++
    results.value = null
    loading.value = false
    return
  }
  loading.value = true
  timer = window.setTimeout(search, 250)
})

async function search() {
  const mine = ++sequence
  try {
    const found = await api.get<SearchResults>(`/search?q=${encodeURIComponent(term.value.trim())}`)
    if (mine !== sequence) return
    results.value = found
    active.value = 0
  } catch (e) {
    if (mine !== sequence) return
    results.value = null
    error.value = (e as Error).message
  } finally {
    if (mine === sequence) loading.value = false
  }
}

function go(row: Row | undefined) {
  if (!row) return
  close()
  term.value = ''
  router.push(row.to)
}

function close() {
  open.value = false
  input.value?.blur()
}

function onKey(event: KeyboardEvent) {
  if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
    event.preventDefault()
    if (!rows.value.length) return
    const step = event.key === 'ArrowDown' ? 1 : -1
    active.value = (active.value + step + rows.value.length) % rows.value.length
    document.getElementById(`search-row-${active.value}`)?.scrollIntoView({ block: 'nearest' })
  } else if (event.key === 'Enter') {
    event.preventDefault()
    go(rows.value[active.value])
  } else if (event.key === 'Escape') {
    close()
  }
}

// Ctrl+K, or ⌘K on a Mac, jumps to search from anywhere.
function onShortcut(event: KeyboardEvent) {
  if (event.key.toLowerCase() === 'k' && (isMac ? event.metaKey : event.ctrlKey) && !event.altKey && !event.shiftKey) {
    event.preventDefault()
    input.value?.focus()
    input.value?.select()
  }
}
onMounted(() => window.addEventListener('keydown', onShortcut))
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onShortcut)
  window.clearTimeout(timer)
})
watch(() => route.fullPath, () => (open.value = false))

// A click on a result lands before the box loses focus, so closing waits.
function onBlur() {
  window.setTimeout(() => (open.value = false), 150)
}
</script>

<template>
  <div class="global-search" @keydown="onKey">
    <input
      ref="input"
      v-model="term"
      class="form-control form-control-sm"
      type="search"
      role="combobox"
      aria-label="Search all records"
      aria-autocomplete="list"
      aria-controls="global-search-results"
      :aria-expanded="open"
      :aria-activedescendant="open && rows.length ? `search-row-${active}` : undefined"
      :placeholder="`Search everything (${isMac ? '⌘' : 'Ctrl+'}K)`"
      maxlength="200"
      autocomplete="off"
      @focus="open = true"
      @blur="onBlur"
    />
    <div v-if="open && term.trim()" id="global-search-results" class="global-search-results" role="listbox">
      <div v-if="tooShort" class="global-search-note">Type at least {{ MINIMUM }} characters.</div>
      <div v-else-if="error" class="global-search-note text-danger">{{ error }}</div>
      <div v-else-if="loading && !results" class="global-search-note">Searching…</div>
      <div v-else-if="results && !results.groups.length" class="global-search-note">Nothing matches “{{ results.term }}”.</div>
      <template v-else-if="results">
        <div v-for="group in results.groups" :key="group.objectApiName" class="global-search-group">
          <div class="global-search-heading">{{ group.labelPlural }}</div>
          <a
            v-for="{ row, index } in rowsByGroup.get(group.objectApiName)"
            :id="`search-row-${index}`"
            :key="row.key"
            :href="router.resolve(row.to).href"
            role="option"
            :aria-selected="index === active"
            class="global-search-row"
            :class="{ active: index === active, more: !row.match }"
            @mousedown.prevent
            @mouseenter="active = index"
            @click.prevent="go(row)"
          >{{ row.match ? row.match.label : `See all ${group.labelPlural.toLowerCase()} matching “${results.term}”` }}</a>
        </div>
      </template>
    </div>
  </div>
</template>

<style scoped>
.global-search { position: relative; flex: 1; max-width: 420px; margin: 0 16px; }
.global-search-results {
  position: absolute;
  top: calc(100% + 4px);
  left: 0;
  right: 0;
  z-index: 1050;
  max-height: 70vh;
  overflow-y: auto;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 6px;
  box-shadow: var(--shadow);
  padding: 4px 0;
}
.global-search-note { padding: 8px 12px; color: var(--muted); font-size: 13px; }
.global-search-heading {
  padding: 6px 12px 2px;
  font-size: 11px;
  font-weight: 600;
  text-transform: uppercase;
  color: var(--muted);
}
.global-search-row {
  display: block;
  padding: 6px 12px;
  color: inherit;
  text-decoration: none;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.global-search-row.more { font-size: 13px; color: var(--bs-link-color); }
.global-search-row.active { background: var(--bs-secondary-bg); }
/* With the drawer layout the top bar is crowded, so search takes a row of
   its own under it. */
@media (max-width: 860px) {
  .global-search { order: 10; flex-basis: 100%; max-width: none; margin: 4px 0 0; }
}
</style>
