<script setup lang="ts">
import { TYPING_PAUSE } from '../typing'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { desktop } from '../desktop'
import { session } from '../session'
import { contextActions, destinations, rank, tagLabel } from '../navigator/destinations'
import type { Destination, Inputs, NavigationData, Tag } from '../navigator/destinations'
import { Recents, recentsKey } from '../navigator/recent'
import T from './T.vue'
import { t } from '../i18n'

interface Match { id: string; objectApiName: string; label: string; rank: number }
interface MatchGroup { objectApiName: string; label: string; labelPlural: string; matches: Match[]; more: boolean }
interface SearchResults { term: string; groups: MatchGroup[] }

/** One row the keyboard can land on. */
interface Row {
  key: string; to: string; label: string; detail?: string; tag?: string; more?: boolean; index: number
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
const recents = ref(new Recents(safeStorage(), recentsKey(session.user?.id ?? '')))
/** Names of recent records, looked up fresh each time the box opens, so
 *  none is kept in the browser and one no longer allowed drops out. */
const recordNames = ref(new Map<string, string>())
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
  adminTypes: session.permissions?.adminTypes ?? [],
  desktop: desktop.on,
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
    out.push({ title: t('globalSearch.onThisPage'), rows: contextActions(inputs.value).map(fromDestination) })
    // Only what can still be opened: a deleted view or a page no longer
    // allowed drops out. Records are checked when they are opened.
    const known = new Map(destinations(inputs.value).map((d) => [d.key, d]))
    const rows: Omit<Row, 'index'>[] = []
    for (const r of recents.value.list()) {
      if (rows.length >= 8) break
      const record = recordOf(r.key)
      if (record) {
        const name = recordNames.value.get(r.key)
        if (name !== undefined) rows.push({ key: `recent:${r.key}`, to: r.to, label: name, detail: objectLabel(record.object), tag: t('globalSearch.record') })
        continue
      }
      const d = known.get(r.key)
      if (d) rows.push({ key: `recent:${r.key}`, to: d.to, label: d.label, detail: d.detail, tag: d.tag })
    }
    out.push({ title: t('globalSearch.recent'), rows })
  } else {
    const ranked = rank(term.value, inputs.value, (key) => recents.value.boost(key))
    out.push({ title: actionsOnly.value ? t('globalSearch.actions') : t('globalSearch.goTo'), rows: ranked.map((r) => fromDestination(r.destination)) })
    if (searchesRecords.value && results.value) {
      for (const group of results.value.groups) {
        const rows: Omit<Row, 'index'>[] = group.matches.map((m) => ({
          key: `record:${group.objectApiName}/${m.id}`, to: `/o/${group.objectApiName}/${m.id}`, label: m.label,
        }))
        if (group.more) {
          rows.push({
            key: `more:${group.objectApiName}`, more: true,
            to: `/o/${group.objectApiName}?search=${encodeURIComponent(results.value.term)}`,
            label: t('globalSearch.seeAllMatching', { toLowerCase: group.labelPlural.toLowerCase(), term: results.value.term }),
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
  if (searchesRecords.value) timer = window.setTimeout(search, TYPING_PAUSE)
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
  // "See all" and this page's actions are not worth remembering: the first
  // is a search, the others mean something else on the next page.
  if (!row.more && !key.startsWith('here:')) {
    recents.value.opened({ key, to: row.to, tag: row.tag ?? 'Record' }) // not words: a code
    if (key.startsWith('record:')) recordNames.value.set(key, row.label)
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
  nameRecentRecords()
}

function recordOf(key: string) {
  const match = /^record:([^/]+)\/(.+)$/.exec(key)
  return match ? { object: match[1], id: match[2] } : null
}

function objectLabel(apiName: string) {
  return session.objects.find((o) => o.apiName === apiName)?.label ?? apiName
}

/** Looks up the names of the recent records the empty box will show, with
 *  the same checks as opening them: one that is gone or no longer allowed
 *  is forgotten. */
async function nameRecentRecords() {
  const names = new Map<string, string>()
  const wanted = recents.value.list().filter((r) => recordOf(r.key)).slice(0, 8)
  await Promise.all(wanted.map(async (r) => {
    const record = recordOf(r.key)!
    try {
      const [found] = await api.get<{ id: string; label: string }[]>(
        `/lookup/${encodeURIComponent(record.object)}?id=${encodeURIComponent(record.id)}`)
      names.set(r.key, found?.label || t('globalSearch.untitled', { toLowerCase: objectLabel(record.object).toLowerCase() }))
    } catch (e) {
      const status = (e as { status?: number }).status
      if (status === 403 || status === 404) recents.value.forget(r.key)
    }
  }))
  recordNames.value = names
  recentsVersion.value++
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
  if (!actionsOnly.value && query.value && !searchesRecords.value) return t('globalSearch.typeOrMoreCharacters', { MINIMUM })
  if (loading.value) return t('globalSearch.searchingRecords')
  if (query.value && !rows.value.length) return actionsOnly.value ? t('globalSearch.noActionsMatch') : t('globalSearch.nothingMatches', { query: query.value })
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
      :aria-label="t('globalSearch.searchOrJumpTo')"
      aria-autocomplete="list"
      aria-controls="global-search-results"
      :aria-expanded="open"
      :aria-activedescendant="open && rows.length ? `search-row-${active}` : undefined"
      :placeholder="t('globalSearch.searchOrJumpToK', { isMac: isMac ? '⌘' : 'Ctrl+' })"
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
          <span v-if="row.tag" class="global-search-tag">{{ tagLabel(row.tag as Tag) }}</span>
        </a>
      </div>
      <div v-if="error" class="global-search-note text-danger">{{ error }}</div>
      <div v-if="note" class="global-search-note">{{ note }}</div>
      <div v-if="!query" class="global-search-note"><T k="globalSearch.typeToFindPages"><template #key><kbd>&gt;</kbd></template></T></div>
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
