<script setup lang="ts">
import { onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { applyLanguage, language, offered, progress, speakable, t } from '../../i18n'
import type { OfferedLanguage } from '../../types'

/// What was stored when the screen opened, so leaving without saving undoes
/// the live preview, exactly as the branding screen remembers its colours.
const original = {
  default: offered.default,
  languages: offered.languages.map((one) => ({ ...one })),
}

/** The name of a language in the words this screen is using, so the Spanish
 *  row is called Spanish here and Español once the app is read in Spanish. */
function nameOf(code: string) {
  try {
    return new Intl.DisplayNames([language.inUse], { type: 'language' }).of(code) ?? code
  } catch {
    // A browser without the names data gets the code, which is at least short.
    return code
  }
}

/** The list being edited. Saving replaces the stored one whole, so the draft
 *  starts as what is stored, plus every language this build has words for that
 *  nobody has put on offer yet: a language with no catalog here is not something
 *  an administrator can turn on, so it is not missing from the list. */
const draft = reactive<{ default: string; offered: OfferedLanguage[] }>({
  default: offered.default,
  offered: [
    ...offered.languages.map((one) => ({ ...one })),
    ...speakable()
      .filter((code) => !offered.languages.some((one) => one.code === code))
      .map((code) => ({ code, label: nameOf(code), enabled: false })),
  ],
})

const error = ref('')
const saved = ref(false)
const busy = ref(false)

/** How full the bar is for a language: its words found, out of all of them. */
const barWidth = (one: OfferedLanguage) => {
  const soFar = progress(one.code)
  return `${soFar.total === 0 ? 0 : Math.round((soFar.done / soFar.total) * 100)}%`
}

/** The draft is previewed live, so an administrator can see the app in the
 *  language they are trying out. A language only partly translated keeps its
 *  missing words in English, so nothing goes blank while it is being written. */
function preview() {
  saved.value = false
  offered.default = draft.default
  offered.languages = draft.offered.map((one) => ({ ...one }))
  applyLanguage()
}

async function save() {
  error.value = ''
  busy.value = true
  try {
    const next = await api.put<{ default: string; offered: OfferedLanguage[] }>('/admin/languages', {
      default: draft.default,
      offered: draft.offered,
    })
    offered.default = next.default ?? ''
    offered.languages = next.offered ?? []
    original.default = offered.default
    original.languages = offered.languages.map((one) => ({ ...one }))
    saved.value = true
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

function revert() {
  draft.default = original.default
  draft.offered = original.languages.map((one) => ({ ...one }))
  preview()
}

onMounted(preview)
// A language previewed but never saved should not follow the admin around.
onBeforeUnmount(() => {
  offered.default = original.default
  offered.languages = original.languages.map((one) => ({ ...one }))
  applyLanguage()
})
</script>

<template>
  <div class="page-header">
    <div>
      <h1>{{ t('shell.languages') }}</h1>
      <div class="sub">{{ t('languages.sub') }}</div>
    </div>
    <div class="btn-row">
      <button class="btn btn-outline-secondary" @click="revert">{{ t('languages.revert') }}</button>
      <button class="btn btn-primary" :disabled="busy" @click="save">{{ t('shell.save') }}</button>
    </div>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <div v-if="saved" class="alert alert-primary">{{ t('languages.saved') }}</div>

  <div class="card"><div class="card-body">
    <h2 class="section-title">{{ t('languages.rows') }}</h2>

    <div class="field">
      <label for="languages-default">
        {{ t('languages.startIn') }}
        <HelpTip
          :text="t('languages.startInWhy')"
          :label="t('shell.helpFor', { label: t('languages.startIn') })"
        />
      </label>
      <select id="languages-default" class="form-select" v-model="draft.default" @change="preview">
        <option value="">{{ t('languages.browser') }}</option>
        <option v-for="one in draft.offered" :key="one.code" :value="one.code">{{ one.label }}</option>
      </select>
    </div>

    <div class="field" v-for="one in draft.offered" :key="one.code">
      <div class="coverage">
        <div class="name">{{ one.label }} <span class="muted">({{ one.code }})</span></div>
        <div class="bar"><div class="fill" :style="{ width: barWidth(one) }"></div></div>
        <div class="count">{{ t('languages.wordsOf', progress(one.code)) }}</div>
        <div v-if="one.code !== 'en'" class="muted">
          <router-link :to="`/admin/translations/${one.code}`">{{ t('languages.writeWords') }}</router-link>
        </div>
      </div>

      <div class="grid cols-2">
        <div class="field">
          <label :for="`languages-name-${one.code}`">
            {{ t('languages.name') }}
            <HelpTip
              :text="t('languages.nameWhy')"
              :label="t('shell.helpFor', { label: t('languages.name') })"
            />
          </label>
          <input :id="`languages-name-${one.code}`" class="form-control form-control-sm" v-model="one.label" maxlength="60" @change="preview" />
        </div>
        <div class="field">
          <label :for="`languages-on-${one.code}`">
            {{ t('languages.onOffer') }}
            <HelpTip
              :text="t('languages.onOfferWhy')"
              :label="t('shell.helpFor', { label: t('languages.onOffer') })"
            />
          </label>
          <input :id="`languages-on-${one.code}`" class="form-check-input" v-model="one.enabled" type="checkbox" :disabled="one.code === 'en'" @change="preview" />
          <div v-if="one.code === 'en'" class="muted">{{ t('languages.englishLocked') }}</div>
        </div>
      </div>
    </div>

    <p class="muted" style="font-size: 13px">
      {{ t('languages.footer') }}
    </p>
  </div></div>
</template>
