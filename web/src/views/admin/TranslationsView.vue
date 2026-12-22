<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { englishWords, offered, shipped, speakable, sync, t } from '../../i18n'
import type { TranslationRow, TranslationWords } from '../../types'

const route = useRoute()

/** The language being written. A link from the languages screen arrives with
 *  it; opened without one, the first language this install could be written
 *  in is picked here. English is not among the choices: it is the words the
 *  app is written in, and the fallback for every hole in every other language. */
const code = ref(String(route.params.code ?? '') || editable()[0] || '')

/** The languages this install could be written in: the ones this build has
 *  words for, and any an administrator has put on offer besides. */
function editable() {
  const codes = speakable().filter((one) => one !== 'en')
  for (const one of offered.languages) {
    if (one.code !== 'en' && !codes.includes(one.code)) codes.push(one.code)
  }
  return codes
}

/** One word as it is being written: the key it is filed under, and the text
 *  saved for it here. A blank text is not a translation: it is the app's own
 *  words showing through, which is what a hole looks like. */
interface Word {
  key: string
  text: string
  reviewed: boolean
}

const draft = ref<Word[]>([])
/** What the server holds, kept so leaving without saving undoes the live
 *  draft, and so saving can send only the rows this screen changed. Two
 *  administrators writing two different words of the same language then
 *  cannot overwrite each other. */
let stored: Record<string, TranslationRow> = {}
/** The English each key is written from: what this build says, and what the
 *  server says for the words it holds. */
let source: Record<string, string> = {}

const error = ref('')
const saved = ref(false)
const busy = ref(false)
const filter = reactive({
  text: '',
  missing: true,
  machine: true,
  outdated: true,
  reviewed: true,
  // Words this build already carries are not waiting for anyone, so they are
  // out of the way until someone wants to review them.
  included: false,
})

/** How a word stands: never written, written by a machine and not yet checked,
 *  written from an English that has since changed, checked by an administrator,
 *  or already carried by this build of the app. The draft being typed does not
 *  change it, so a row stays where it was while it is being written. */
function stateOf(key: string) {
  const kept = stored[key]
  if (!kept || !kept.text) return shipped(key, code.value) ? 'included' : 'missing'
  if (kept.source && kept.source !== (source[key] ?? '')) return 'outdated'
  return kept.reviewed ? 'reviewed' : 'machine'
}

const shown = computed(() =>
  draft.value.filter((one) => {
    if (!filter[stateOf(one.key)]) return false
    if (!filter.text) return true
    const needle = filter.text.toLowerCase()
    return (
      one.key.toLowerCase().includes(needle) ||
      (source[one.key] ?? '').toLowerCase().includes(needle) ||
      one.text.toLowerCase().includes(needle)
    )
  }),
)

/** How many of the words this language could speak have one, either way:
 *  written here, or carried by this build of the app. */
const written = computed(() => {
  const all = draft.value.length
  const done = draft.value.filter((one) => one.text || shipped(one.key, code.value)).length
  return { done, total: all }
})

async function load(to: string) {
  error.value = ''
  busy.value = true
  try {
    const read = await api.get<TranslationWords>(`/admin/translations/${to}`)
    source = {}
    // The server answers with the English of every word it can name, one
    // key to its text, so the screen reads it as a pair rather than a list.
    for (const [key, text] of Object.entries(read.source ?? {})) source[key] = text
    // The words this build wrote for itself: a plugin's text and an object's
    // labels come from the server, and the app's own labels only this browser
    // knows, so the list is both.
    for (const [key, text] of Object.entries(englishWords())) {
      if (!(key in source)) source[key] = text
    }
    stored = {}
    for (const one of read.saved ?? []) stored[one.key] = one
    draft.value = Object.keys(source)
      .sort()
      .map((key) => ({ key, text: stored[key]?.text ?? '', reviewed: stored[key]?.reviewed ?? false }))
  } catch (e) {
    error.value = (e as Error).message
    draft.value = []
    stored = {}
    source = {}
  } finally {
    busy.value = false
  }
}

async function save() {
  error.value = ''
  const changed = draft.value.filter((one) => {
    const kept = stored[one.key]
    // A word with no text and nothing stored is not a change: checking a
    // word that has no wording says nothing about it.
    if (!kept) return !!one.text
    return kept.text !== one.text || kept.reviewed !== one.reviewed
  })
  if (!changed.length) {
    saved.value = true
    return
  }
  busy.value = true
  try {
    const next = await api.patch<TranslationRow[]>(`/admin/translations/${code.value}`, {
      rows: changed.map((one) => ({
        key: one.key,
        text: one.text,
        source: source[one.key] ?? '',
        reviewed: one.reviewed,
      })),
    })
    // The server answers with every word it now holds for this language, so
    // the screen can tell which of them are still waiting.
    stored = {}
    for (const one of next) stored[one.key] = one
    saved.value = true
    // The words an administrator has just written are the ones this screen
    // should now be reading in, so the language list is read again and the
    // app's own labels change under their eyes.
    await sync()
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

function revert() {
  draft.value = draft.value.map((one) => ({
    key: one.key,
    text: stored[one.key]?.text ?? '',
    reviewed: stored[one.key]?.reviewed ?? false,
  }))
  saved.value = false
}

watch(code, async (to) => {
  if (to) await load(to)
})
onMounted(() => {
  if (code.value) void load(code.value)
})
</script>

<template>
  <div class="page-header">
    <div>
      <h1>{{ t('shell.translations') }}</h1>
      <div class="sub">{{ t('translations.sub') }}</div>
    </div>
    <div class="btn-row">
      <button class="btn btn-outline-secondary" @click="revert">{{ t('languages.revert') }}</button>
      <button class="btn btn-primary" :disabled="busy" @click="save">{{ t('shell.save') }}</button>
    </div>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <div v-if="saved" class="alert alert-primary">{{ t('translations.saved') }}</div>

  <div class="card"><div class="card-body">
    <h2 class="section-title">{{ t('translations.rows') }}</h2>

    <div class="grid cols-2">
      <div class="field">
        <label :for="`translations-language-${code}`">
          {{ t('translations.language') }}
          <HelpTip
            :text="t('translations.languageWhy')"
            :label="t('shell.helpFor', { label: t('translations.language') })"
          />
        </label>
        <select :id="`translations-language-${code}`" class="form-select" v-model="code">
          <option v-for="one in editable()" :key="one" :value="one">{{ one }}</option>
        </select>
      </div>

      <div class="field">
        <label :for="`translations-search-${code}`">
          {{ t('translations.search') }}
          <HelpTip
            :text="t('translations.searchWhy')"
            :label="t('shell.helpFor', { label: t('translations.search') })"
          />
        </label>
        <input :id="`translations-search-${code}`" class="form-control form-control-sm" v-model="filter.text" @change="saved = false" />
      </div>
    </div>

    <div class="field">
      <label :for="`translations-missing-${code}`">
        {{ t('translations.missing') }}
        <HelpTip
          :text="t('translations.missingWhy')"
          :label="t('shell.helpFor', { label: t('translations.missing') })"
        />
      </label>
      <input :id="`translations-missing-${code}`" class="form-check-input" type="checkbox" v-model="filter.missing" />
    </div>
    <div class="field">
      <label :for="`translations-machine-${code}`">
        {{ t('translations.machine') }}
        <HelpTip
          :text="t('translations.machineWhy')"
          :label="t('shell.helpFor', { label: t('translations.machine') })"
        />
      </label>
      <input :id="`translations-machine-${code}`" class="form-check-input" type="checkbox" v-model="filter.machine" />
    </div>
    <div class="field">
      <label :for="`translations-outdated-${code}`">
        {{ t('translations.outdated') }}
        <HelpTip
          :text="t('translations.outdatedWhy')"
          :label="t('shell.helpFor', { label: t('translations.outdated') })"
        />
      </label>
      <input :id="`translations-outdated-${code}`" class="form-check-input" type="checkbox" v-model="filter.outdated" />
    </div>
    <div class="field">
      <label :for="`translations-checked-${code}`">
        {{ t('translations.checked') }}
        <HelpTip
          :text="t('translations.checkedWhy')"
          :label="t('shell.helpFor', { label: t('translations.checked') })"
        />
      </label>
      <input :id="`translations-checked-${code}`" class="form-check-input" type="checkbox" v-model="filter.reviewed" />
    </div>

    <div class="field">
      <label :for="`translations-included-${code}`">
        {{ t('translations.included') }}
        <HelpTip
          :text="t('translations.includedWhy')"
          :label="t('shell.helpFor', { label: t('translations.included') })"
        />
      </label>
      <input :id="`translations-included-${code}`" class="form-check-input" type="checkbox" v-model="filter.included" />
    </div>

    <p class="muted">{{ t('translations.count', written) }}</p>

    <table class="table table-hover align-middle">
      <thead>
        <tr>
          <th>{{ t('translations.colWord') }}</th>
          <th>{{ t('translations.colEnglish') }}</th>
          <th>{{ t('translations.colHere') }}</th>
          <th>{{ t('translations.colState') }}</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="one in shown" :key="one.key">
          <td class="muted">{{ one.key }}</td>
          <td>{{ source[one.key] }}</td>
          <td>
            <input
              :id="`translations-word-${one.key}`"
              class="form-control form-control-sm"
              :aria-label="t('translations.colHere')"
              v-model="one.text"
              @change="saved = false"
            />
          </td>
          <td>
            <span class="muted">{{ t(`translations.state.${stateOf(one.key)}`) }}</span>
            <label :for="`translations-review-${one.key}`" class="muted">
              {{ t('translations.review') }}
              <HelpTip
                :text="t('translations.reviewWhy')"
                :label="t('shell.helpFor', { label: t('translations.review') })"
              />
            </label>
            <input
              :id="`translations-review-${one.key}`"
              class="form-check-input"
              type="checkbox"
              v-model="one.reviewed"
              @change="saved = false"
            />
          </td>
        </tr>
      </tbody>
    </table>

    <p class="muted" style="font-size: 13px">
      {{ t('translations.footer') }}
    </p>
  </div></div>
</template>
