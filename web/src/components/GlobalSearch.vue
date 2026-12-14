<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { session } from '../session'
import { contextActions, destinations, rank } from '../navigator/destinations'
import type { Destination, Inputs, NavigationData } from '../navigator/destinations'
import { Recents } from '../navigator/recent'

interface Match { id: string; objectApiName: string; label: string; rank: number }
interface MatchGroup { objectApiName: string; label: string; labelPlural: string; matches: Match[]; more: boolean }
interface SearchResults { term: string; groups: MatchGroup[] }

/** One row the keyboard can land on. */
interface Row {
  key: string; to: string; label: string; detail?: string; tag?: string; more?: boolean; index: number
  /** The object a record belongs to, kept with it in the recent list, where no heading says so. */
  object?: string
}
interface Section { title: string; rows: Row[] }

/** Records need this many characters; pages match from the first. */
const MINIMUM = 3
/** The "go to" list is reloaded when the box is opened after this long. */
const NAVIGATION_FRESH_FOR = 60_000
const ID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

const router = useRouter()
const route = useRoute()
const input = ref<HTMLInputElement | null>(null)
const term = ref('')
const results = ref<SearchResults | null>(null)
const open = ref(false)
const loading = ref(false)
const error = ref('')
/** The row the keyboard is on, by key, so rows arriving later never move it. */
const activeKey = ref<string | null>(null)
const isMac = /Mac|iPhone|iPad/.test(navigator.platform)

const navigation = ref<NavigationData | null>(null)
let navigationLoaded = 0
const recents = ref(new Recents(safeStorage(), `mission-flow-navigator-${session.user?.id ?? ''}`))
/** Bumped when something is opened, so the recent list redraws. */
const recentsVersion = ref(0)

function safeStorage() {
  try {
    return window.localStorage
  } catch {
    return null
  }
}

const query = computed(() => term.value.trim())
const actionsOnly = computed(() => query.value.startsWith('>'))
const searchesRecords = computed(() => !actionsOnly.value && (query.value.length >= MINIMUM || ID.test(query.value)))

const inputs = computed<Inputs>(() => ({
  isAdmin: !!session.user?.isAdmin,
  objects: session.objects,
  screens: session.screens,
  navigation: navigation.value,
  here: typeof route.name === 'string'
    ? { name: route.name, params: Object.fromEntries(Object.entries(route.params).map(([k, v]) => [k, String(v)])) }
    : null,
}))

const sections = computed<Section[]>(() => {
  void recentsVersion.value
  const out: { title: string; rows: Omit<Row, 'index'>[] }[] = []
  const fromDestination = (d: Destination) => ({ key: d.key, to: d.to, label: d.label, detail: d.detail, tag: d.tag })

  if (!query.value) {
    out.push({ title: 'On this page', rows: contextActions(inputs.value).map(fromDestination) })
    // Only what can still be opened: a deleted view or a page no longer
    // allowed drops out. Records are checked when they are opened.
    const known = new Set(destinations(inputs.value).map((d) => d.key))
    const recent = recents.value.list().filter((r) => r.key.startsWith('record:') || known.has(r.key)).slice(0, 8)
    out.push({ title: 'Recent', rows: recent.map((r) => ({ key: `recent:${r.key}`, to: r.to, label: r.label, detail: r.detail, tag: r.tag })) })
  } else {
    const ranked = rank(term.value, inputs.value, (key) => recents.value.boost(key))
    out.push({ title: actionsOnly.value ? 'Actions' : 'Go to', rows: ranked.map((r) => fromDestination(r.destination)) })
    if (searchesRecords.value && results.value) {
      for (const group of results.value.groups) {
        const rows: Omit<Row, 'index'>[] = group.matches.map((m) => ({
          key: `record:${group.objectApiName}/${m.id}`, to: `/o/${group.objectApiName}/${m.id}`, label: m.label, object: group.label,
        }))
        if (group.more) {
          rows.push({
            key: `more:${group.objectApiName}`, more: true,
            to: `/o/${group.objectApiName}?search=${encodeURIComponent(results.value.term)}`,
            label: `See all ${group.labelPlural.toLowerCase()} matching “${results.value.term}”`,
          })
        }
        out.push({ title: group.labelPlural, rows })
      }
    }
  }
  let index = 0
  return out
    .filter((s) => s.rows.length)
    .map((s) => ({ title: s.title, rows: s.rows.map((r) => ({ ...r, index: index++ })) }))
})
const rows = computed(() => sections.value.flatMap((s) => s.rows))
const active = computed(() => Math.max(0, rows.value.findIndex((r) => r.key === activeKey.value)))

// Only the newest search's answer is shown; a slow earlier one that
// arrives late is dropped.
let sequence = 0
let timer: number | undefined
watch(term, () => {
  window.clearTimeout(timer)
  activeKey.value = null
  error.value = ''
  sequence++
  results.value = null
  loading.value = searchesRecords.value
  if (searchesRecords.value) timer = window.setTimeout(search, 250)
})

async function search() {
  const mine = ++sequence
  try {
    const found = await api.get<SearchResults>(`/search?q=${encodeURIComponent(query.value)}`)
    if (mine === sequence) results.value = found
  } catch (e) {
    if (mine === sequence) error.value = (e as Error).message
  } finally {
    if (mine === sequence) loading.value = false
  }
}

async function loadNavigation() {
  if (navigation.value && Date.now() - navigationLoaded < NAVIGATION_FRESH_FOR) return
  navigationLoaded = Date.now()
  try {
    navigation.value = await api.get<NavigationData>('/navigation')
  } catch {
    // Objects, pages and plugin screens still work without it.
  }
}

function go(row: Row | undefined) {
  if (!row) return
  const key = row.key.replace(/^recent:/, '')
  if (!row.more) {
    recents.value.opened({ key, label: row.label, to: row.to, tag: row.tag ?? 'Record', detail: row.detail ?? row.object })
    recentsVersion.value++
  }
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
    const next = (active.value + step + rows.value.length) % rows.value.length
    activeKey.value = rows.value[next].key
    document.getElementById(`search-row-${next}`)?.scrollIntoView({ block: 'nearest' })
  } else if (event.key === 'Enter') {
    event.preventDefault()
    go(rows.value[active.value])
  } else if (event.key === 'Escape') {
    close()
  }
}

function onFocus() {
  open.value = true
  loadNavigation()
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

const note = computed(() => {
  if (error.value) return ''
  if (!actionsOnly.value && query.value && !searchesRecords.value) return `Type ${MINIMUM} or more characters to search records too.`
  if (loading.value) return 'Searching records…'
  if (query.value && !rows.value.length) return actionsOnly.value ? 'No actions match.' : `Nothing matches “${query.value}”.`
  return ''
})
</script>

<template>
  <div class="global-search" @keydown="onKey">
    <input
      ref="input"
      v-model="term"
      class="form-control form-control-sm"
      type="search"
      role="combobox"
      aria-label="Search or jump to"
      aria-autocomplete="list"
      aria-controls="global-search-results"
      :aria-expanded="open"
      :aria-activedescendant="open && rows.length ? `search-row-${active}` : undefined"
      :placeholder="`Search or jump to… (${isMac ? '⌘' : 'Ctrl+'}K)`"
      maxlength="200"
      autocomplete="off"
      @focus="onFocus"
      @blur="onBlur"
    />
    <div v-if="open && (rows.length || note || error)" id="global-search-results" class="global-search-results" role="listbox">
      <div v-for="section in sections" :key="section.title" class="global-search-group">
        <div class="global-search-heading">{{ section.title }}</div>
        <a
          v-for="row in section.rows"
          :id="`search-row-${row.index}`"
          :key="row.key"
          :href="router.resolve(row.to).href"
          role="option"
          :aria-selected="row.index === active"
          class="global-search-row"
          :class="{ active: row.index === active, more: row.more }"
          @mousedown.prevent
          @mouseenter="activeKey = row.key"
          @click.prevent="go(row)"
        >
          <span class="global-search-label">
            {{ row.label }}
            <span v-if="row.detail" class="global-search-detail">{{ row.detail }}</span>
          </span>
          <span v-if="row.tag" class="global-search-tag">{{ row.tag }}</span>
        </a>
      </div>
      <div v-if="error" class="global-search-note text-danger">{{ error }}</div>
      <div v-if="note" class="global-search-note">{{ note }}</div>
      <div v-if="!query" class="global-search-note">Type to find pages and records. Start with <kbd>&gt;</kbd> for actions only.</div>
    </div>
  </div>
</template>

<style scoped>
.global-search { position: relative; flex: 1; max-width: 460px; margin: 0 16px; }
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
.global-search-note kbd { font-size: 11px; }
.global-search-heading {
  padding: 6px 12px 2px;
  font-size: 11px;
  font-weight: 600;
  text-transform: uppercase;
  color: var(--muted);
}
.global-search-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 12px;
  color: inherit;
  text-decoration: none;
}
.global-search-label { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.global-search-detail { margin-left: 6px; color: var(--muted); font-size: 12px; }
.global-search-tag {
  flex: none;
  font-size: 11px;
  padding: 1px 7px;
  border-radius: 999px;
  background: var(--bs-secondary-bg);
  color: var(--muted);
}
.global-search-row.more { font-size: 13px; color: var(--bs-link-color); }
.global-search-row.active { background: var(--bs-secondary-bg); }
.global-search-row.active .global-search-tag { background: var(--surface); }
/* With the drawer layout the top bar is crowded, so search takes a row of
   its own under it. */
@media (max-width: 860px) {
  .global-search { order: 10; flex-basis: 100%; max-width: none; margin: 4px 0 0; }
}
</style>
