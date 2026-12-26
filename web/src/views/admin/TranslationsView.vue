<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { fromCsv, saveText, toCsv } from '../../csv'
import { placeholderSlips, refreshLanguages, shippedWords, t, wordsToWrite } from '../../i18n'
import type { AdminLanguages, OfferedLanguage, TranslationRow, TranslationWords, Words } from '../../types'
import { useUnsavedGuard } from '../../unsaved'
import SaveBar from '../../components/SaveBar.vue'

const PAGE = 50

const route = useRoute()
const router = useRouter()
const code = computed(() => String(route.params.code ?? ''))
const languages = ref<OfferedLanguage[]>([])
const label = computed(() => languages.value.find((one) => one.code === code.value)?.label ?? code.value)

/** Every word there is to write, in English. */
const source = ref<Words>({})
/** What came with the app in this language. */
const ours = ref<Words>({})
const stored = ref<Record<string, TranslationRow>>({})
/** What has been typed and not saved yet. Only these are sent, so people
 *  writing different words never undo each other's. */
const edits = reactive<Record<string, { text: string; reviewed: boolean }>>({})
const { markSaved, confirmLeave } = useUnsavedGuard(() => edits)

const error = ref('')
const notice = ref('')
const busy = ref(false)
const saving = ref(false)

type State = 'missing' | 'unchecked' | 'outdated' | 'reviewed' | 'included'
const SHOWING = ['work', 'missing', 'unchecked', 'outdated', 'reviewed', 'included', 'all'] as const
/** A choice that is a state reads as the state does; the rest have words of their own. */
const showing = (one: (typeof SHOWING)[number]) => t(one === 'work' || one === 'all' || one === 'outdated' ? `translations.showing.${one}` : `translations.state.${one}`)
const filter = reactive<{ text: string; show: (typeof SHOWING)[number]; page: number }>({ text: '', show: 'work', page: 1 })

/** How a word stands on the server. Typing doesn't change it, so a row stays
 *  put while it is being written. */
function stateOf(key: string): State {
  const kept = stored.value[key]
  if (!kept) return ours.value[key] ? 'included' : 'missing'
  if (kept.source && kept.source !== source.value[key]) return 'outdated'
  return kept.reviewed ? 'reviewed' : 'unchecked'
}

const textOf = (key: string) => edits[key]?.text ?? stored.value[key]?.text ?? ''
const reviewedOf = (key: string) => edits[key]?.reviewed ?? stored.value[key]?.reviewed ?? false

function edit(key: string, change: Partial<{ text: string; reviewed: boolean }>) {
  notice.value = ''
  const next = { text: textOf(key), reviewed: reviewedOf(key), ...change }
  const kept = stored.value[key]
  if (next.text === (kept?.text ?? '') && next.reviewed === (kept?.reviewed ?? false)) delete edits[key]
  else edits[key] = next
}

const keys = computed(() => Object.keys(source.value).sort())
const shown = computed(() => {
  const needle = filter.text.trim().toLowerCase()
  return keys.value.filter((key) => {
    const state = stateOf(key)
    if (filter.show === 'work' ? state === 'reviewed' || state === 'included' : filter.show !== 'all' && filter.show !== state) return false
    return !needle || [source.value[key], textOf(key), ours.value[key] ?? ''].some((one) => one.toLowerCase().includes(needle))
  })
})
const pages = computed(() => Math.max(1, Math.ceil(shown.value.length / PAGE)))
const page = computed(() => shown.value.slice((filter.page - 1) * PAGE, filter.page * PAGE))
watch(() => [filter.text, filter.show, code.value], () => { filter.page = 1 })
watch(pages, (now) => { filter.page = Math.min(filter.page, now) })

const written = computed(() => ({
  done: keys.value.filter((key) => textOf(key) || ours.value[key]).length,
  total: keys.value.length,
}))

function forget() {
  for (const key of Object.keys(edits)) delete edits[key]
  markSaved()
}

function keep(rows: TranslationRow[]) {
  stored.value = Object.fromEntries(rows.map((one) => [one.key, one]))
}

async function load() {
  error.value = ''
  notice.value = ''
  forget()
  source.value = {}
  const to = code.value
  if (!to) return
  busy.value = true
  try {
    const [read, shippedHere, needed] = await Promise.all([api.get<TranslationWords>(`/admin/translations/${to}`), shippedWords(to), wordsToWrite(to)])
    if (to !== code.value) return
    ours.value = shippedHere
    keep(read.saved)
    source.value = { ...needed, ...read.source }
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

/** Saves what has been typed. Nothing on the screen can be changed until the
 *  answer is back, as the save then clears what was typed. */
async function save() {
  error.value = ''
  notice.value = ''
  busy.value = saving.value = true
  const to = code.value
  try {
    const rows = Object.entries(edits).map(([key, one]) => ({ key, ...one, source: source.value[key] }))
    if (rows.length) {
      const saved = await api.patch<TranslationRow[]>(`/admin/translations/${to}`, { rows })
      // The back button may have gone to another language, whose words these aren't.
      if (to === code.value) {
        keep(saved)
        forget()
      }
      await refreshLanguages()
      if (to !== code.value) return
    }
    notice.value = t('common.saved')
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = saving.value = false
  }
}

function open(event: Event) {
  const picker = event.target as HTMLSelectElement
  const to = picker.value
  // The guard on leaving asks about unsaved words; a no puts the picker back.
  picker.value = code.value
  if (confirmLeave()) {
    forget()
    void router.push(`/admin/translations/${to}`)
  }
}

const HEAD = ['Key', 'English', 'Translation', 'Checked'] // not words: the file's headings, the same in every language

function exportFile() {
  saveText(`words-${code.value}.csv`, toCsv([
    HEAD,
    ...keys.value.map((key) => [key, source.value[key], textOf(key) || (ours.value[key] ?? ''), reviewedOf(key) ? 'yes' : '']),
  ]))
}

/** Reads a file into the words being typed, for someone to look over and
 *  save. An empty translation is one nobody has written yet, not a wish to
 *  clear the word. */
async function importFile(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  error.value = ''
  notice.value = ''
  // No saving until the file is read, or its words would arrive mid-save.
  busy.value = true
  const text = await file.text().finally(() => { busy.value = false })
  const [head = [], ...rows] = fromCsv(text)
  const column = (name: string) => head.findIndex((one) => one.trim().toLowerCase() === name.toLowerCase())
  const [atKey, atText, atChecked] = [column('Key'), column('Translation'), column('Checked')] // not words: as above
  if (atKey < 0 || atText < 0) {
    error.value = t('translations.notAFile')
    return
  }
  let count = 0
  let skipped = 0
  for (const row of rows) {
    const key = row[atKey]?.trim() ?? ''
    const text = row[atText]?.trim() ?? ''
    if (!(key in source.value)) skipped++
    // A word that came with the app and was sent back as it was isn't news.
    else if (text && (text !== (ours.value[key] ?? '') || stored.value[key])) {
      const before = JSON.stringify(edits[key])
      edit(key, { text, reviewed: /^(yes|y|true|1|x)$/i.test(row[atChecked]?.trim() ?? '') })
      if (edits[key] && JSON.stringify(edits[key]) !== before) count++
    }
  }
  notice.value = [t('translations.imported', { count }), skipped ? t('translations.skipped', { count: skipped }) : ''].join(' ').trim()
}

const slips = (key: string) => (textOf(key) ? placeholderSlips(source.value[key], textOf(key)) : [])

watch(code, load)
onMounted(async () => {
  try {
    languages.value = (await api.get<AdminLanguages>('/admin/languages')).offered.filter((one) => one.code !== 'en')
  } catch (e) {
    error.value = (e as Error).message
    return
  }
  if (!code.value && languages.value.length) await router.replace(`/admin/translations/${languages.value[0].code}`)
  else await load()
})
</script>

<template>
  <div class="page-header">
    <div>
      <h1>{{ t('nav.admin.translations') }}</h1>
      <div class="sub">{{ t('translations.sub') }}</div>
    </div>
    <div v-if="code" class="btn-row">
      <button class="btn btn-outline-secondary" :disabled="saving" @click="forget">{{ t('common.undoChanges') }}</button>
      <button class="btn btn-primary" :disabled="busy" @click="save">{{ t('common.save') }}</button>
    </div>
  </div>

  <div v-if="error" class="alert alert-danger" role="alert">{{ error }}</div>
  <div v-if="notice" class="alert alert-success" role="status">{{ notice }}</div>

  <div v-if="!code" class="card"><div class="card-body">
    <router-link to="/admin/languages">{{ t('translations.none') }}</router-link>
  </div></div>

  <div v-else class="card"><fieldset class="card-body" :disabled="saving" :aria-busy="saving">
    <div class="grid cols-3">
      <div class="field">
        <label for="translations-language">{{ t('common.language') }}</label>
        <select id="translations-language" class="form-select" :value="code" @change="open">
          <option v-if="!languages.some((one) => one.code === code)" :value="code">{{ code }}</option>
          <option v-for="one in languages" :key="one.code" :value="one.code">{{ one.label }}</option>
        </select>
      </div>
      <div class="field">
        <label for="translations-show">{{ t('common.show') }}</label>
        <select id="translations-show" class="form-select" v-model="filter.show">
          <option v-for="one in SHOWING" :key="one" :value="one">{{ showing(one) }}</option>
        </select>
      </div>
      <div class="field">
        <label for="translations-search">
          {{ t('translations.search') }}
          <HelpTip :text="t('translations.searchWhy')" :label="t('common.helpFor', { label: t('translations.search') })" />
        </label>
        <input id="translations-search" type="search" class="form-control" v-model="filter.text" />
      </div>
    </div>

    <div class="btn-row mb-3">
      <button type="button" class="btn btn-sm btn-outline-secondary" :disabled="busy" @click="exportFile">{{ t('translations.export') }}</button>
      <label class="btn btn-sm btn-outline-secondary mb-0 file-button" :class="{ disabled: saving }">
        {{ t('translations.import') }}
        <input type="file" class="visually-hidden" accept=".csv,text/csv" @change="importFile" />
      </label>
      <HelpTip :text="t('translations.fileWhy')" :label="t('common.helpFor', { label: t('translations.import') })" />
    </div>

    <p class="muted" role="status">{{ t('translations.count', written) }}</p>
    <p v-if="!busy && !page.length">{{ t('translations.empty') }}</p>

    <div v-if="page.length" class="table-responsive">
      <table class="table align-middle">
        <thead>
          <tr><th>{{ t('translations.colEnglish') }}</th><th>{{ label }}</th><th>{{ t('translations.colState') }}</th></tr>
        </thead>
        <tbody>
          <tr v-for="key in page" :key="key" :data-key="key">
            <td class="words-cell">{{ source[key] }}</td>
            <td class="words-cell">
              <component
                :is="source[key].length > 60 ? 'textarea' : 'input'"
                class="form-control form-control-sm"
                :rows="source[key].length > 60 ? 3 : undefined"
                :lang="code"
                :aria-label="t('translations.inLanguage', { language: label, english: source[key] })"
                :placeholder="ours[key] ?? ''"
                :value="textOf(key)"
                @input="edit(key, { text: ($event.target as HTMLInputElement).value })"
              />
              <div v-if="slips(key).length" class="text-danger-emphasis small">{{ t('translations.slips', { names: slips(key).join(' ') }) }}</div>
            </td>
            <td>
              <div class="muted">{{ t(`translations.state.${stateOf(key)}`) }}</div>
              <label v-if="textOf(key)" class="form-check">
                <input
                  class="form-check-input"
                  type="checkbox"
                  :aria-label="t('translations.reviewOf', { english: source[key] })"
                  :checked="reviewedOf(key)"
                  @change="edit(key, { reviewed: ($event.target as HTMLInputElement).checked })"
                />
                {{ t('translations.state.reviewed') }}
              </label>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="pages > 1" class="btn-row">
      <button type="button" class="btn btn-sm btn-outline-secondary" :disabled="filter.page <= 1" @click="filter.page--">{{ t('common.previous') }}</button>
      <span class="muted">{{ t('common.pageOf', { page: filter.page, pages }) }}</span>
      <button type="button" class="btn btn-sm btn-outline-secondary" :disabled="filter.page >= pages" @click="filter.page++">{{ t('common.next') }}</button>
    </div>
    <p class="muted mb-0">{{ t('translations.footer') }}</p>
  </fieldset></div>
  <SaveBar v-if="code" :disabled="busy" :done="notice" @save="save" />
</template>
