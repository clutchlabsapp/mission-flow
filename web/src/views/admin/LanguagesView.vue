<script setup lang="ts">
import { attempt } from '../../attempt'
import { computed, onMounted, reactive, ref } from 'vue'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { nameOf, refreshLanguages, shippedWords, t, wordsToWrite } from '../../i18n'
import { shipped } from '../../i18n/catalogs'
import { KNOWN } from '../../i18n/known'
import type { AdminLanguages, OfferedLanguage } from '../../types'
import { useUnsavedGuard } from '../../unsaved'
import SaveBar from '../../components/SaveBar.vue'

const draft = reactive<{ default: string; offered: OfferedLanguage[] }>({ default: '', offered: [] })
/** How many of its words each language has. */
const progress = reactive<Record<string, { done: number; total: number }>>({})
let stored: AdminLanguages | null = null

const error = ref('')
const saved = ref(false)
const busy = ref(false)
const { markSaved } = useUnsavedGuard(() => draft)

async function measure(code: string) {
  if (!stored) return
  const needed = Object.keys(await wordsToWrite(code))
  const total = needed.length + stored.orgWords
  if (code === 'en') {
    progress[code] = { done: total, total }
    return
  }
  const ours = await shippedWords(code)
  const theirs = new Set(stored.saved[code] ?? [])
  const org = [...theirs].filter((key) => key.startsWith('org.')).length
  progress[code] = { done: org + needed.filter((key) => ours[key] || theirs.has(key)).length, total }
}

/** Starts the draft from what the server holds, with every language that
 *  came with the app beside it, ready to be switched on. */
async function show(from: AdminLanguages) {
  stored = from
  draft.default = from.default
  draft.offered = [
    ...from.offered.map(({ code, label, enabled }) => ({ code, label, enabled })),
    ...Object.keys(shipped)
      .filter((code) => !from.offered.some((one) => one.code === code))
      .map((code) => ({ code, label: nameOf(code), enabled: false })),
  ]
  markSaved()
  await Promise.all(draft.offered.map((one) => measure(one.code)))
}

async function save() {
  error.value = ''
  busy.value = true
  try {
    await show(await api.put<AdminLanguages>('/admin/languages', draft))
    await refreshLanguages()
    saved.value = true
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

function revert() {
  saved.value = false
  if (stored) void show(stored)
}

const startable = computed(() => draft.offered.filter((one) => one.enabled))
/** A language switched off can't be the one people start in. */
function switched(one: OfferedLanguage) {
  saved.value = false
  if (!one.enabled && draft.default === one.code) draft.default = ''
}

function remove(code: string) {
  saved.value = false
  draft.offered = draft.offered.filter((one) => one.code !== code)
  if (draft.default === code) draft.default = ''
}

const picked = ref('')
const typed = ref('')
const addError = ref('')
const choices = computed(() =>
  KNOWN.filter((code) => !draft.offered.some((one) => one.code === code))
    .map((code) => ({ code, name: nameOf(code) }))
    .sort((a, b) => a.name.localeCompare(b.name)),
)

function add() {
  addError.value = ''
  const code = picked.value === 'other' ? typed.value.trim().toLowerCase().replace(/_/g, '-') : picked.value
  if (!/^[a-z]{2,3}(-[a-z0-9]+)*$/.test(code)) {
    addError.value = t('languages.badCode')
    return
  }
  if (draft.offered.some((one) => one.code === code)) {
    addError.value = t('languages.already', { name: nameOf(code) })
    return
  }
  saved.value = false
  draft.offered.push({ code, label: nameOf(code), enabled: false })
  void measure(code)
  picked.value = ''
  typed.value = ''
}

const percent = (code: string) => {
  const soFar = progress[code]
  return soFar?.total ? Math.floor((soFar.done / soFar.total) * 100) : 0
}

onMounted(async () => {
  await attempt(error, async () => {
    await show(await api.get<AdminLanguages>('/admin/languages'))
  })
})
</script>

<template>
  <div class="page-header">
    <div>
      <h1>{{ t('nav.admin.languages') }}</h1>
      <div class="sub">{{ t('languages.sub') }}</div>
    </div>
    <div class="btn-row">
      <button class="btn btn-outline-secondary" @click="revert">{{ t('common.undoChanges') }}</button>
      <button class="btn btn-primary" :disabled="busy" @click="save">{{ t('common.save') }}</button>
    </div>
  </div>

  <div v-if="error" class="alert alert-danger" role="alert">{{ error }}</div>
  <div v-if="saved" class="alert alert-success" role="status">{{ t('languages.saved') }}</div>

  <div class="card mb-3"><div class="card-body">
    <div class="field">
      <label for="languages-default">
        {{ t('languages.startIn') }}
        <HelpTip :text="t('languages.startInWhy')" :label="t('common.helpFor', { label: t('languages.startIn') })" />
      </label>
      <select id="languages-default" class="form-select" v-model="draft.default" @change="saved = false">
        <option value="">{{ t('common.theirBrowserDecides') }}</option>
        <option v-for="one in startable" :key="one.code" :value="one.code">{{ one.label }}</option>
      </select>
    </div>
  </div></div>

  <div class="card mb-3"><div class="card-body">
    <h2 class="section-title">{{ t('languages.rows') }}</h2>
    <div v-for="one in draft.offered" :key="one.code" class="field language-row" role="group" :aria-label="nameOf(one.code)">
      <div class="coverage flex-wrap">
        <div class="name">{{ nameOf(one.code) }} <span class="muted">({{ one.code }})</span></div>
        <div class="bar" aria-hidden="true"><div class="fill" :style="{ width: `${percent(one.code)}%` }"></div></div>
        <div v-if="progress[one.code]" class="count">{{ t('languages.wordsOf', progress[one.code]) }}</div>
      </div>
      <div class="grid cols-2">
        <div class="field">
          <label :for="`languages-name-${one.code}`">
            {{ t('common.name') }}
            <HelpTip :text="t('languages.nameWhy')" :label="t('common.helpFor', { label: t('common.name') })" />
          </label>
          <input :id="`languages-name-${one.code}`" class="form-control" v-model="one.label" maxlength="60" @input="saved = false" />
        </div>
        <div class="field">
          <div class="form-check">
            <input :id="`languages-on-${one.code}`" class="form-check-input" v-model="one.enabled" type="checkbox" :disabled="one.code === 'en'" @change="switched(one)" />
            <label class="form-check-label" :for="`languages-on-${one.code}`">{{ t('languages.onOffer') }}</label>
            <HelpTip :text="t('languages.onOfferWhy')" :label="t('common.helpFor', { label: t('languages.onOffer') })" />
          </div>
          <div v-if="one.code === 'en'" class="muted">{{ t('languages.englishLocked') }}</div>
          <div v-else class="btn-row">
            <router-link class="btn btn-sm btn-outline-secondary" :to="`/admin/translations/${one.code}`" :aria-label="t('languages.writeWordsOf', { name: one.label })">{{ t('languages.writeWords') }}</router-link>
            <button v-if="!shipped[one.code]" type="button" class="btn btn-sm btn-outline-danger" :aria-label="t('common.removeOf', { name: one.label })" @click="remove(one.code)">{{ t('common.remove') }}</button>
          </div>
        </div>
      </div>
    </div>
    <p class="muted mb-0">{{ t('languages.footer') }}</p>
  </div></div>

  <SaveBar :disabled="busy" :done="saved ? t('languages.saved') : ''" @save="save" />

  <form class="card" @submit.prevent="add"><div class="card-body">
    <h2 class="section-title">{{ t('languages.add') }}</h2>
    <p class="muted">{{ t('languages.addWhy') }}</p>
    <div class="grid cols-2">
      <div class="field">
        <label for="languages-pick">{{ t('common.language') }}</label>
        <select id="languages-pick" class="form-select" v-model="picked" required @change="addError = ''">
          <option value="" disabled>{{ t('languages.pickOne') }}</option>
          <option v-for="one in choices" :key="one.code" :value="one.code">{{ one.name }}</option>
          <option value="other">{{ t('languages.byCode') }}</option>
        </select>
      </div>
      <div v-if="picked === 'other'" class="field">
        <label for="languages-code">
          {{ t('languages.code') }}
          <HelpTip :text="t('languages.codeWhy')" :label="t('common.helpFor', { label: t('languages.code') })" />
        </label>
        <input id="languages-code" class="form-control" v-model="typed" required maxlength="35" autocapitalize="off" spellcheck="false" />
      </div>
    </div>
    <div v-if="addError" class="alert alert-danger" role="alert">{{ addError }}</div>
    <button class="btn btn-outline-secondary">{{ t('common.add') }}</button>
  </div></form>
</template>
