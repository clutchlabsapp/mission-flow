<script setup lang="ts">
import { base } from '../../base'
import { computed, reactive, ref, toRaw, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../../api'
import AccessRulesEditor from '../../components/AccessRulesEditor.vue'
import FieldRulesEditor from '../../components/FieldRulesEditor.vue'
import FormFields from '../../components/FormFields.vue'
import HelpTip from '../../components/HelpTip.vue'
import LookupEditor from '../../components/LookupEditor.vue'
import { workForm, type Related } from '../../forms'
import { followRelated } from '../../related'
import { apiNameFromLabel } from '../../labels'
import { docs } from '../../help'
import { useUnsavedGuard } from '../../unsaved'
import {
  ENCRYPTABLE, type AccessRule, type EncryptionStatus, type FieldDef, type FieldType, type FormColumn, type FormDefinition, type FormQuestion,
  type FormSummary, type LookupChoices, type PaymentPlugin,
} from '../../types'
import T from '../../components/T.vue'
import { lookupsPicked } from '../../lookups'
import { t } from '../../i18n'
import { copyText } from '../../copyText'
import SaveBar from '../../components/SaveBar.vue'

const route = useRoute()
const router = useRouter()

const name = ref('')
const slug = ref('')
const slugTouched = ref(false)
const isActive = ref(true)
const entries = ref(0)
/** The rules that share the entries with groups. */
const accessRules = ref<AccessRule[]>([])
const definition = ref<FormDefinition>(blankDefinition())
const error = ref('')
const saved = ref(false)
// Names already saved are what entries are stored under, so they stay put:
// each question's, and each row field's as rows.field.
const savedNames = ref(new Set<string>())
const encryption = ref<EncryptionStatus | null>(null)
api.get<EncryptionStatus>('/admin/encryption')
  .then((status) => { encryption.value = status })
  .catch(() => { /* the save will say so */ })
// Questions and columns whose name still follows their wording.
// Vue hands out proxies, so the plain objects are what is remembered.
const autoNamed = new WeakSet<object>()
const isAutoNamed = (field: object) => autoNamed.has(toRaw(field))
const nameTyped = (field: object) => autoNamed.delete(toRaw(field))

const isNew = computed(() => !route.params.id)

/** The code another site pastes to show the form, in the look picked: the
 *  form's own, or the site's. */
const embedLook = ref<'app' | 'page'>('app')
const embedCopied = ref(false)
const embedCode = computed(() => [
  `<div data-mission-flow-form="${slug.value}"${embedLook.value === 'page' ? ' data-style="page"' : ''}></div>`,
  `<script src="${location.origin}/embed/form.js" async></` + 'script>',
].join('\n'))

async function copyEmbed() {
  // If it can't be copied, the code can still be selected and copied by hand.
  if (!(await copyText(embedCode.value))) return
  embedCopied.value = true
  window.setTimeout(() => (embedCopied.value = false), 2000)
}

const { markSaved } = useUnsavedGuard(() => ({
  name: name.value, slug: slug.value, isActive: isActive.value, definition: definition.value,
  accessRules: accessRules.value,
}))

/** What an access rule can filter entries on: their status, when they
 *  were sent, and each question but repeating ones, a calculation as the
 *  kind of value it gives. */
const ruleFields = computed<FieldDef[]>(() => [
  {
    apiName: 'status', label: t('common.status'), type: 'picklist',
    picklistValues: definition.value.statuses.filter((v) => v.trim()).map((v) => ({ value: v, label: v, active: true })),
  } as FieldDef,
  { apiName: 'submittedAt', label: t('formBuilder.submitted'), type: 'datetime' } as FieldDef,
  ...definition.value.sections.flatMap((s) => s.fields)
    .filter((q) => q.type !== 'repeat' && q.apiName)
    .map((q) => ({
      ...q,
      label: q.label || q.apiName,
      type: q.type === 'formula' ? (q.formulaReturnType ?? 'number') : q.type,
    }) as FieldDef),
])

const namesOf = (d: FormDefinition) =>
  new Set(d.sections.flatMap((s) => s.fields.flatMap((q) => [q.apiName, ...(q.fields ?? []).map((c) => `${q.apiName}.${c.apiName}`)])))

function blankDefinition(): FormDefinition {
  return { title: '', sections: [{ label: '', fields: [] }], statuses: [t('formBuilder.new'), t('formBuilder.inReview'), t('formBuilder.done')] }
}

const questionTypes: { value: FieldType; label: string }[] = [
  { value: 'text', label: t('formBuilder.shortAnswer') },
  { value: 'textarea', label: t('formBuilder.paragraph') },
  { value: 'email', label: t('fieldType.email') },
  { value: 'phone', label: t('fieldType.phone') },
  { value: 'url', label: t('fieldType.url') },
  { value: 'number', label: t('fieldType.number') },
  { value: 'currency', label: t('formBuilder.amountOfMoney') },
  { value: 'percent', label: t('fieldType.percent') },
  { value: 'checkbox', label: t('fieldType.checkbox') },
  { value: 'date', label: t('fieldType.date') },
  { value: 'datetime', label: t('fieldType.datetime') },
  { value: 'picklist', label: t('formBuilder.pickOne') },
  { value: 'multipicklist', label: t('formBuilder.pickSeveral') },
  { value: 'repeat', label: t('formBuilder.repeatingRows') },
  { value: 'formula', label: t('common.calculated') },
  { value: 'reference', label: t('formBuilder.recordLookup') },
]
const columnTypes = questionTypes.filter((t) => t.value !== 'repeat')

/** What a calculation's answer is shown as. */
const resultTypes: { value: FieldType; label: string }[] = [
  { value: 'number', label: t('fieldType.number') },
  { value: 'currency', label: t('formBuilder.amountOfMoney') },
  { value: 'percent', label: t('fieldType.percent') },
  { value: 'text', label: t('fieldType.text') },
  { value: 'checkbox', label: t('formBuilder.yesOrNo') },
  { value: 'date', label: t('fieldType.date') },
]

/** The answers a lookup's rules can compare with: the row's other fields
 *  for a lookup in rows, and the form's other questions that hold one value. */
function answersFor(q: FormQuestion, column?: FormColumn) {
  const row = column ? (q.fields ?? []).filter((c) => c !== column && c.apiName)
    .map((c) => ({ value: `$Row.${c.apiName}`, label: t('formBuilder.thisRows', { apiName: c.label || c.apiName }) })) : []
  const form = questions.value.filter((o) => o !== q && o.type !== 'repeat' && o.apiName)
    .map((o) => ({ value: `$Form.${o.apiName}`, label: o.label || o.apiName }))
  return [...row, ...form]
}

/** An id for one of a question's inputs, so its label names it. */
const qid = (section: number, index: number, part: string) => `q-${section}-${index}-${part}`

const questions = computed(() => definition.value.sections.flatMap((s) => s.fields))

/** Accounts a confirmation can be sent from, and the questions it can go to. */
const emailAccounts = ref<{ id: string; name: string; fromAddress: string; isActive: boolean }[]>([])
api.get<{ accounts: typeof emailAccounts.value }>('/admin/email/accounts')
  .then((list) => { emailAccounts.value = list.accounts })
  .catch(() => {})
const emailQuestions = computed(() => questions.value.filter((q) => q.type === 'email'))
const confirming = computed({
  get: () => !!definition.value.confirmationEmail,
  set: (on: boolean) => {
    definition.value.confirmationEmail = on
      ? {
          accountId: emailAccounts.value.length === 1 ? emailAccounts.value[0].id : '',
          toQuestion: emailQuestions.value.length === 1 ? emailQuestions.value[0].apiName : '',
          subject: t('formBuilder.weReceivedYourEntry'),
          body: t('formBuilder.thankYouWeHave'),
        }
      : undefined
  },
})

/** Plugins a form can take payments through, and the questions an amount can come from. */
const paymentPlugins = ref<PaymentPlugin[]>([])
api.get<PaymentPlugin[]>('/admin/payment-plugins')
  .then((list) => { paymentPlugins.value = list })
  .catch(() => {})
const amountQuestions = computed(() => questions.value.filter((q) =>
  q.type === 'number' || q.type === 'currency' || (q.type === 'formula' && q.formulaReturnType === 'currency')))
const paymentPlugin = computed(() => paymentPlugins.value.find((p) => p.id === definition.value.payment?.pluginId))
const paying = computed({
  get: () => !!definition.value.payment,
  set: (on: boolean) => {
    const only = paymentPlugins.value.length === 1 ? paymentPlugins.value[0] : undefined
    definition.value.payment = on
      ? { pluginId: only?.id ?? '', currency: only?.currencies[0] ?? '', amount: '', description: definition.value.title }
      : undefined
  },
})
/** Whether the amount is fixed or comes from a question. */
const amountFrom = computed({
  get: () => (definition.value.payment?.amountQuestion !== undefined ? 'question' : 'fixed'),
  set: (from: string) => {
    const p = definition.value.payment
    if (!p) return
    if (from === 'question') {
      p.amountQuestion = amountQuestions.value.length === 1 ? amountQuestions.value[0].apiName : ''
      delete p.amount
    } else {
      p.amount = ''
      delete p.amountQuestion
      delete p.minimum
      delete p.maximum
    }
  },
})

const toSlug = (text: string) =>
  text.toLowerCase().normalize('NFKD').replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '').slice(0, 60)

watch(name, (value) => {
  if (isNew.value && !slugTouched.value) slug.value = toSlug(value)
})

async function load() {
  error.value = ''
  if (isNew.value) {
    definition.value = blankDefinition()
    accessRules.value = []
    savedNames.value = new Set()
  } else {
    const form = await api.get<FormSummary>(`/admin/forms/${route.params.id}`)
    name.value = form.name
    slug.value = form.slug
    slugTouched.value = true
    isActive.value = form.isActive
    entries.value = form.entries
    accessRules.value = JSON.parse(JSON.stringify(form.accessRules ?? []))
    definition.value = JSON.parse(JSON.stringify(form.definition))
    savedNames.value = namesOf(form.definition)
  }
  markSaved()
}

function addQuestion(sectionIndex: number) {
  const label = t('formBuilder.question2', { questions: questions.value.length + 1 })
  const question: FormQuestion = {
    apiName: apiNameFromLabel(label, questions.value.map((q) => q.apiName)),
    label, type: 'text', required: false,
  }
  autoNamed.add(question)
  definition.value.sections[sectionIndex].fields.push(question)
}

/** A new question's name follows its wording until someone types a name. */
function renamed(question: FormQuestion) {
  if (!isAutoNamed(question) || savedNames.value.has(question.apiName)) return
  const others = questions.value.filter((q) => q !== question).map((q) => q.apiName)
  question.apiName = apiNameFromLabel(question.label, others)
}

function changedType(field: FormQuestion | FormColumn) {
  // A fixed default would not fit the new kind; calculations and rows have none.
  delete field.defaultValue
  if (field.type === 'formula' || field.type === 'repeat') delete field.defaultFormula
  if (!ENCRYPTABLE.includes(field.type)) delete field.encrypted
  if (field.type === 'reference') {
    field.lookup ??= {}
  } else {
    delete field.referenceTo
    delete field.lookup
  }
  if (field.type !== 'picklist' && field.type !== 'multipicklist') delete field.picklistValues
  if (field.type === 'formula') {
    field.required = false
    delete field.requiredWhen
    field.formulaReturnType ??= 'number'
  } else {
    delete field.formula
    delete field.formulaReturnType
  }
  if (field.type === 'repeat') {
    if (!field.fields?.length) addColumn(field)
  } else {
    delete field.fields
    delete field.maxRows
  }
}

function addColumn(field: FormQuestion | FormColumn) {
  const column: FormColumn = { apiName: '', label: '', type: 'text', required: false }
  autoNamed.add(column)
  field.fields = [...(field.fields ?? []), column]
}

function renamedColumn(field: FormQuestion, column: FormColumn) {
  if (!isAutoNamed(column)) return
  const others = (field.fields ?? []).filter((c) => c !== column).map((c) => c.apiName)
  column.apiName = apiNameFromLabel(column.label, others)
}

/** Choices are typed as a comma-separated list; each is stored as written. */
const choices = (field: FieldDef) => (field.picklistValues ?? []).map((p) => p.label).join(', ')
function setChoices(field: FieldDef, text: string) {
  field.picklistValues = text.split(',').map((s) => s.trim()).filter(Boolean)
    .map((value) => ({ value, label: value, active: true }))
}

function move<T>(list: T[], index: number, delta: number) {
  const to = index + delta
  if (to < 0 || to >= list.length) return
  const [item] = list.splice(index, 1)
  list.splice(to, 0, item)
}

/** Money works out to the cent unless told otherwise. */
function places(field: FieldDef): { scale?: number } {
  if (field.type !== 'formula') return {}
  if (typeof field.scale === 'number') return { scale: field.scale }
  return { scale: field.formulaReturnType === 'currency' ? 2 : undefined }
}

// The preview draws the form as saved would, from what is on screen now.
const previewValues = ref<Record<string, unknown>>({})
const preview = computed(() => cleaned())
const previewQuestions = computed(() => preview.value.sections.flatMap((s) => s.fields))
const previewRelated = reactive<Related>({})
const previewWorked = computed(() => workForm(previewQuestions.value, previewValues.value, {}, previewRelated))
const previewFind = followRelated(previewRelated, () => previewQuestions.value, () => previewWorked.value, (question, search, row = 0, id) =>
  api.post<LookupChoices>('/admin/forms/lookup', { definition: preview.value, question, values: previewValues.value, search, row, id }))

const blankDefault = (value: unknown) =>
  value === undefined || value === null || value === '' || (Array.isArray(value) && value.length === 0)

/** Blank wording is left out, so the defaults apply. */
function cleaned(): FormDefinition {
  const text = (v?: string) => (v && v.trim() ? v.trim() : undefined)
  const d = definition.value
  return {
    ...d,
    description: text(d.description),
    submitLabel: text(d.submitLabel),
    successMessage: text(d.successMessage),
    statuses: d.statuses.map((s) => s.trim()).filter(Boolean),
    sections: d.sections.map((s) => ({
      label: text(s.label),
      fields: s.fields.map((q) => ({
        ...q,
        helpText: text(q.helpText),
        hiddenWhen: text(q.hiddenWhen),
        requiredWhen: text(q.requiredWhen),
        defaultFormula: text(q.defaultFormula),
        defaultValue: blankDefault(q.defaultValue) ? undefined : q.defaultValue,
        lookup: q.type === 'reference' ? { ...q.lookup, logic: text(q.lookup?.logic) } : undefined,
        maxRows: typeof q.maxRows === 'number' ? q.maxRows : undefined,
        ...places(q),
        fields: q.fields?.map((c) => ({
          ...c, hiddenWhen: text(c.hiddenWhen), requiredWhen: text(c.requiredWhen), ...places(c),
          defaultFormula: text(c.defaultFormula), defaultValue: blankDefault(c.defaultValue) ? undefined : c.defaultValue,
          lookup: c.type === 'reference' ? { ...c.lookup, logic: text(c.lookup?.logic) } : undefined,
        })),
      })),
    })),
  }
}

const editor = ref<HTMLElement | null>(null)
async function save() {
  error.value = ''
  saved.value = false
  // Default answers only: what is typed in the preview isn't saved.
  if (!lookupsPicked(editor.value)) return
  try {
    const body = { name: name.value, slug: slug.value, isActive: isActive.value, accessRules: accessRules.value, definition: cleaned() }
    const form = isNew.value
      ? await api.post<FormSummary>('/admin/forms', body)
      : await api.put<FormSummary>(`/admin/forms/${route.params.id}`, body)
    savedNames.value = namesOf(form.definition)
    markSaved()
    saved.value = true
    if (isNew.value) {
      justCreated = true
      router.replace(`/admin/forms/${form.id}`)
    }
  } catch (e) {
    error.value = (e as Error).message
  }
}

// A form just created is already on screen as saved; any other is loaded.
let justCreated = false
watch(() => route.params.id, () => {
  if (justCreated) justCreated = false
  else load()
}, { immediate: true })
</script>

<template>
  <div class="page-header">
    <div>
      <h1>{{ isNew ? t('common.newFormTitle') : name || t('formBuilder.editForm') }}</h1>
      <div v-if="!isNew" class="sub btn-row">
        <a :href="`${base}f/${slug}`" target="_blank" rel="noopener">{{ t('common.openTheForm') }}</a>
        <router-link :to="`/entries/${route.params.id}`">{{ t('common.entryCount', { count: entries }) }}</router-link>
      </div>
    </div>
    <div class="btn-row">
      <router-link class="btn btn-outline-secondary" to="/admin/forms">{{ t('formBuilder.backToForms') }}</router-link>
      <button class="btn btn-primary" :disabled="!name || !slug" @click="save">{{ t('common.save') }}</button>
    </div>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <div v-else-if="saved" class="alert alert-success">{{ t('common.saved') }}</div>

  <!-- On a wide screen the preview sits beside the editor and stays in view;
       otherwise it follows it. -->
  <div class="builder"><div ref="editor" class="builder-edit">
  <div class="card"><div class="card-body">
    <div class="grid cols-2">
      <div class="field">
        <label for="form-name">{{ t('common.name') }} <span class="req">*</span></label>
        <input id="form-name" class="form-control" v-model="name" type="text" maxlength="80" />
      </div>
      <div class="field">
        <label for="form-slug">
          {{ t('common.link') }} <span class="req">*</span>
          <HelpTip :text="t('formBuilder.theFormIsAt')" :label="t('formBuilder.helpForTheLink')" />
        </label>
        <input id="form-slug" class="form-control" v-model="slug" type="text" maxlength="60" @input="slugTouched = true" />
      </div>
    </div>
    <label class="check">
      <input class="form-check-input" type="checkbox" v-model="isActive" />
      {{ t('formBuilder.openTakingEntries') }}
    </label>
  </div></div>

  <div v-if="!isNew" class="card"><div class="card-body">
    <div class="section-title">{{ t('formBuilder.putItOnAnother') }}</div>
    <p class="muted embed-intro">{{ t('formBuilder.pasteThisIntoAny') }}</p>
    <div class="embed-looks">
      <label class="check">
        <input class="form-check-input" type="radio" name="embed-look" value="app" v-model="embedLook" />
        {{ t('formBuilder.missionflowsLook') }}
        <HelpTip :text="t('formBuilder.theFormKeepsThe')" :label="t('formBuilder.helpForMissionflowsLook')" />
      </label>
      <label class="check">
        <input class="form-check-input" type="radio" name="embed-look" value="page" v-model="embedLook" />
        {{ t('formBuilder.theSitesOwnLook') }}
        <HelpTip :text="t('formBuilder.theFormBringsNo')" :label="t('formBuilder.helpForTheSites')" />
      </label>
    </div>
    <textarea class="form-control mono embed-code" readonly rows="2" :value="embedCode" :aria-label="t('formBuilder.codeToPutThe')" @focus="($event.target as HTMLTextAreaElement).select()" />
    <button class="btn btn-outline-secondary btn-sm" type="button" @click="copyEmbed">{{ embedCopied ? t('common.copied') : t('formBuilder.copyTheCode') }}</button>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="section-title">{{ t('formBuilder.whatPeopleSee') }}</div>
    <div class="field">
      <label for="form-title">{{ t('common.title') }} <span class="req">*</span></label>
      <input id="form-title" class="form-control" v-model="definition.title" type="text" />
    </div>
    <div class="field">
      <label for="form-description">{{ t('formBuilder.introduction') }}</label>
      <textarea id="form-description" class="form-control" v-model="definition.description" rows="2" />
    </div>
    <div class="grid cols-2">
      <div class="field">
        <label for="form-submit">{{ t('formBuilder.buttonWording') }}</label>
        <input id="form-submit" class="form-control" v-model="definition.submitLabel" type="text" :placeholder="t('common.submit')" />
      </div>
      <div class="field">
        <label for="form-thanks">{{ t('formBuilder.messageAfterSending') }}</label>
        <input id="form-thanks" class="form-control" v-model="definition.successMessage" type="text" :placeholder="t('formBuilder.thankYouYourEntry')" />
      </div>
    </div>
  </div></div>

  <div v-for="(section, s) in definition.sections" :key="s" class="card"><div class="card-body">
    <div class="section-head">
      <input class="form-control" v-model="section.label" type="text" :placeholder="t('formBuilder.sectionHeadingOptional')" :aria-label="t('formBuilder.sectionHeading')" />
      <button class="btn btn-outline-danger" :disabled="definition.sections.length === 1" @click="definition.sections.splice(s, 1)">{{ t('common.removeSection') }}</button>
    </div>

    <div v-for="(q, i) in section.fields" :key="i" class="question">
      <div class="grid cols-3">
        <div class="field">
          <label :for="qid(s, i, 'label')">{{ t('formBuilder.question') }}</label>
          <input :id="qid(s, i, 'label')" class="form-control" v-model="q.label" type="text" @input="renamed(q)" />
        </div>
        <div class="field">
          <label :for="qid(s, i, 'type')">{{ t('formBuilder.kindOfAnswer') }}</label>
          <select :id="qid(s, i, 'type')" class="form-select" v-model="q.type" :disabled="savedNames.has(q.apiName) && entries > 0" @change="changedType(q)">
            <option v-for="t in questionTypes" :key="t.value" :value="t.value">{{ t.label }}</option>
          </select>
        </div>
        <div class="field">
          <label :for="qid(s, i, 'name')">
            {{ t('common.name') }}
            <HelpTip :text="t('formBuilder.whatConditionsCallThis')" :label="t('formBuilder.helpForTheName')" />
          </label>
          <input :id="qid(s, i, 'name')" class="form-control mono" v-model="q.apiName" type="text" :disabled="savedNames.has(q.apiName)" @input="nameTyped(q)" />
        </div>
        <div class="field">
          <label :for="qid(s, i, 'help')">{{ t('common.helpText') }}</label>
          <input :id="qid(s, i, 'help')" class="form-control" v-model="q.helpText" type="text" />
        </div>
        <template v-if="q.type === 'formula'">
          <div class="field" style="grid-column: span 2">
            <label :for="qid(s, i, 'formula')">
              {{ t('formBuilder.workItOutAs') }}
              <HelpTip
                :text="t('formBuilder.aFormulaOverThe')"
                :label="t('formBuilder.helpForCalculations')"
              />
            </label>
            <input :id="qid(s, i, 'formula')" class="form-control mono" v-model="q.formula" type="text" :placeholder="t('formBuilder.sumItemsAmount')" />
          </div>
          <div class="field">
            <label :for="qid(s, i, 'result')">{{ t('formBuilder.shownAs') }}</label>
            <select :id="qid(s, i, 'result')" class="form-select" v-model="q.formulaReturnType">
              <option v-for="t in resultTypes" :key="t.value" :value="t.value">{{ t.label }}</option>
            </select>
          </div>
        </template>
        <LookupEditor
          v-if="q.type === 'reference'" class="span-all" :field="q" :id-prefix="qid(s, i, 'lookup')" :answers="answersFor(q)"
          :locked="savedNames.has(q.apiName) && entries > 0"
        />
        <div v-if="q.type === 'picklist' || q.type === 'multipicklist'" class="field span-all">
          <label :for="qid(s, i, 'choices')">{{ t('common.choicesSeparatedByCommas') }}</label>
          <input :id="qid(s, i, 'choices')" class="form-control" :value="choices(q)" type="text" @change="setChoices(q, ($event.target as HTMLInputElement).value)" />
        </div>
      </div>

      <FieldRulesEditor :field="q" :id-prefix="qid(s, i, 'rules')" :encryption="encryption" class="question-rules" />

      <div v-if="q.type === 'repeat'" class="columns">
        <div class="muted">{{ t('formBuilder.eachRowAsksOr') }}</div>
        <div v-for="(c, ci) in q.fields" :key="ci" class="column">
        <div class="column-row">
          <input class="form-control" v-model="c.label" type="text" :placeholder="t('common.label')" :aria-label="t('formBuilder.rowFieldLabel')" @input="renamedColumn(q, c)" />
          <input
            class="form-control mono" v-model="c.apiName" type="text" :placeholder="t('formBuilder.name2')" :aria-label="t('formBuilder.rowFieldName')"
            :title="t('formBuilder.whatFormulasCallThis')"
            :disabled="savedNames.has(`${q.apiName}.${c.apiName}`)" @input="nameTyped(c)"
          />
          <select class="form-select" v-model="c.type" :aria-label="t('formBuilder.rowFieldKind')" @change="changedType(c)">
            <option v-for="t in columnTypes" :key="t.value" :value="t.value">{{ t.label }}</option>
          </select>
          <input
            v-if="c.type === 'picklist' || c.type === 'multipicklist'"
            class="form-control" :value="choices(c)" type="text" :placeholder="t('formBuilder.choicesCommaSeparated')" :aria-label="t('formBuilder.choices')"
            @change="setChoices(c, ($event.target as HTMLInputElement).value)"
          />
          <input
            v-else-if="c.type === 'formula'"
            class="form-control mono" v-model="c.formula" type="text" placeholder="qty * price" :aria-label="t('formBuilder.workItOutAs')"
          />
          <span v-else></span>
          <select v-if="c.type === 'formula'" class="form-select" v-model="c.formulaReturnType" :aria-label="t('formBuilder.shownAs')">
            <option v-for="t in resultTypes" :key="t.value" :value="t.value">{{ t.label }}</option>
          </select>
          <span v-else></span>
          <button class="btn btn-outline-danger" :disabled="(q.fields?.length ?? 0) === 1" @click="q.fields!.splice(ci, 1)">{{ t('common.remove') }}</button>
        </div>
        <LookupEditor
          v-if="c.type === 'reference'" :field="c" :id-prefix="qid(s, i, `c${ci}-lookup`)" :answers="answersFor(q, c)"
          :locked="savedNames.has(`${q.apiName}.${c.apiName}`) && entries > 0"
        />
        <FieldRulesEditor :field="c" :id-prefix="qid(s, i, `c${ci}`)" :encryption="encryption" in-row />
        </div>
        <div class="btn-row">
          <button class="btn btn-outline-secondary" @click="addColumn(q)">{{ t('formBuilder.addToEachRow') }}</button>
          <label class="check">
            {{ t('common.atMost') }}
            <input class="form-control rows" v-model.number="q.maxRows" type="number" min="1" max="200" placeholder="200" :aria-label="t('formBuilder.mostRows')" />
            {{ t('common.rows') }}
          </label>
        </div>
      </div>

      <div class="btn-row">
        <button class="btn btn-outline-secondary" :disabled="i === 0" :aria-label="t('common.moveUp')" @click="move(section.fields, i, -1)">↑</button>
        <button class="btn btn-outline-secondary" :disabled="i === section.fields.length - 1" :aria-label="t('common.moveDown')" @click="move(section.fields, i, 1)">↓</button>
        <button class="btn btn-outline-danger" @click="section.fields.splice(i, 1)">{{ t('common.remove') }}</button>
      </div>
    </div>

    <button class="btn btn-outline-secondary" @click="addQuestion(s)">{{ t('formBuilder.addAQuestion') }}</button>
  </div></div>

  <div class="btn-row" style="margin-bottom: 16px">
    <button class="btn btn-outline-secondary" @click="definition.sections.push({ label: '', fields: [] })">{{ t('formBuilder.addASection') }}</button>
  </div>

  <div class="card"><div class="card-body">
    <div class="section-title">
      {{ t('formBuilder.statuses') }}
      <HelpTip :text="t('formBuilder.theStepsAnEntry')" :label="t('formBuilder.helpForStatuses')" />
    </div>
    <div v-for="(_, i) in definition.statuses" :key="i" class="status-row">
      <input class="form-control" v-model="definition.statuses[i]" type="text" maxlength="40" :aria-label="t('formBuilder.status', { i: i + 1 })" />
      <button class="btn btn-outline-secondary" :disabled="i === 0" :aria-label="t('common.moveUp')" @click="move(definition.statuses, i, -1)">↑</button>
      <button class="btn btn-outline-secondary" :disabled="i === definition.statuses.length - 1" :aria-label="t('common.moveDown')" @click="move(definition.statuses, i, 1)">↓</button>
      <button class="btn btn-outline-danger" :disabled="definition.statuses.length === 1" @click="definition.statuses.splice(i, 1)">{{ t('common.remove') }}</button>
    </div>
    <button class="btn btn-outline-secondary" @click="definition.statuses.push('')">{{ t('formBuilder.addAStatus') }}</button>
  </div></div>

  <AccessRulesEditor v-model="accessRules" :fields="ruleFields" />

  <div class="card"><div class="card-body">
    <div class="section-title">
      {{ t('formBuilder.confirmationEmail') }}
      <HelpTip :text="t('formBuilder.emailsThePersonWho', { email: docs.email })" :label="t('formBuilder.helpForTheConfirmation')" />
    </div>
    <label class="form-check">
      <input class="form-check-input" type="checkbox" v-model="confirming" />
      {{ t('formBuilder.emailAConfirmationTo') }}
    </label>
    <template v-if="definition.confirmationEmail">
      <div v-if="!emailAccounts.length" class="alert alert-warning">
        <T k="formBuilder.thereAreNoEmail"><template #link><router-link to="/admin/email">{{ t('formBuilder.setupEmail') }}</router-link></template></T>
      </div>
      <div v-if="!emailQuestions.length" class="alert alert-warning">
        {{ t('formBuilder.addAnEmailQuestion') }}
      </div>
      <div class="grid cols-2">
        <div class="field">
          <label for="confirm-from">{{ t('formBuilder.sendFrom') }} <span class="req">*</span></label>
          <select id="confirm-from" class="form-select" v-model="definition.confirmationEmail.accountId">
            <option value="">{{ t('common.chooseAnAccount') }}</option>
            <option v-for="a in emailAccounts" :key="a.id" :value="a.id">{{ a.name }} ({{ a.fromAddress }}){{ a.isActive ? '' : ' — off' }}</option>
          </select>
        </div>
        <div class="field">
          <label for="confirm-to">{{ t('formBuilder.sendToTheAnswer') }} <span class="req">*</span></label>
          <select id="confirm-to" class="form-select" v-model="definition.confirmationEmail.toQuestion">
            <option value="">{{ t('formBuilder.chooseAQuestion') }}</option>
            <option v-for="q in emailQuestions" :key="q.apiName" :value="q.apiName">{{ q.label }}</option>
          </select>
        </div>
      </div>
      <div class="field">
        <label for="confirm-subject">{{ t('common.subject') }} <span class="req">*</span></label>
        <input id="confirm-subject" class="form-control" v-model="definition.confirmationEmail.subject" type="text" maxlength="300" />
      </div>
      <div class="field">
        <label for="confirm-body">{{ t('common.message') }} <span class="req">*</span></label>
        <textarea id="confirm-body" class="form-control" v-model="definition.confirmationEmail.body" rows="5" />
      </div>
      <label class="form-check">
        <input class="form-check-input" type="checkbox" v-model="definition.confirmationEmail.attachPdf" />
        {{ t('formBuilder.attachAPdfOf') }}
      </label>
    </template>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="section-title">
      {{ t('formBuilder.payment') }}
      <HelpTip :text="t('formBuilder.onceTheirEntryIs', { payments: docs.payments })" :label="t('formBuilder.helpForPayments')" />
    </div>
    <div v-if="!paymentPlugins.length" class="muted">
      <T k="formBuilder.noPluginThatTakes"><template #link><router-link to="/admin/plugins">{{ t('formBuilder.setupPlugins') }}</router-link></template></T>
    </div>
    <label v-else class="form-check">
      <input class="form-check-input" type="checkbox" v-model="paying" />
      {{ t('formBuilder.askEachPersonTo') }}
    </label>
    <template v-if="definition.payment">
      <div v-if="paymentPlugin && !paymentPlugin.enabled" class="alert alert-warning">
        <T k="formBuilder.isTurnedOffTurn" :args="{ name: paymentPlugin.name }"><template #link><router-link to="/admin/plugins">{{ t('formBuilder.setupPlugins') }}</router-link></template></T>
      </div>
      <div v-else-if="paymentPlugin && !paymentPlugin.ready" class="alert alert-warning">
        <T k="formBuilder.hasNoKeysSaved" :args="{ name: paymentPlugin.name }"><template #link><router-link to="/admin/plugins">{{ t('formBuilder.setupPlugins') }}</router-link></template></T>
      </div>
      <div class="grid cols-2">
        <div class="field">
          <label for="pay-plugin">{{ t('formBuilder.takePaymentsThrough') }} <span class="req">*</span></label>
          <select id="pay-plugin" class="form-select" v-model="definition.payment.pluginId"
            @change="definition.payment.currency = paymentPlugin?.currencies[0] ?? ''">
            <option value="">{{ t('formBuilder.chooseAPlugin') }}</option>
            <option v-for="p in paymentPlugins" :key="p.id" :value="p.id">{{ p.name }}{{ p.enabled ? '' : ' (off)' }}</option>
          </select>
        </div>
        <div class="field">
          <label for="pay-currency">{{ t('fieldType.currency') }} <span class="req">*</span></label>
          <select id="pay-currency" class="form-select" v-model="definition.payment.currency">
            <option v-for="c in paymentPlugin?.currencies ?? []" :key="c" :value="c">{{ c }}</option>
          </select>
        </div>
      </div>
      <div class="field">
        <label for="pay-description">{{ t('formBuilder.whatTheyrePayingFor') }} <span class="req">*</span></label>
        <input id="pay-description" class="form-control" v-model="definition.payment.description" type="text" maxlength="120" />
        <div class="muted small">{{ t('formBuilder.shownOnThePayment') }}</div>
      </div>
      <label class="form-check">
        <input class="form-check-input" type="radio" value="fixed" v-model="amountFrom" />
        {{ t('formBuilder.aFixedAmount') }}
      </label>
      <label class="form-check">
        <input class="form-check-input" type="radio" value="question" v-model="amountFrom" />
        {{ t('formBuilder.theAmountInA') }}
      </label>
      <div v-if="amountFrom === 'fixed'" class="field amount-field">
        <label for="pay-amount">{{ t('formBuilder.amount') }} <span class="req">*</span></label>
        <input id="pay-amount" class="form-control" v-model="definition.payment.amount" inputmode="decimal" placeholder="25.00" />
      </div>
      <template v-else>
        <div v-if="!amountQuestions.length" class="alert alert-warning">
          {{ t('formBuilder.addANumberOr') }}
        </div>
        <div class="grid cols-3">
          <div class="field">
            <label for="pay-question">{{ t('formBuilder.amountFrom') }} <span class="req">*</span></label>
            <select id="pay-question" class="form-select" v-model="definition.payment.amountQuestion">
              <option value="">{{ t('formBuilder.chooseAQuestion') }}</option>
              <option v-for="q in amountQuestions" :key="q.apiName" :value="q.apiName">{{ q.label }}</option>
            </select>
          </div>
          <div class="field">
            <label for="pay-min">{{ t('formBuilder.atLeast') }}</label>
            <input id="pay-min" class="form-control" v-model="definition.payment.minimum" inputmode="decimal" />
          </div>
          <div class="field">
            <label for="pay-max">{{ t('common.atMost') }}</label>
            <input id="pay-max" class="form-control" v-model="definition.payment.maximum" inputmode="decimal" />
          </div>
        </div>
      </template>
    </template>
  </div></div>
  <SaveBar :disabled="!name || !slug" :done="saved ? t('common.saved') : ''" @save="save" />
  </div>

  <aside class="builder-preview"><div class="card"><div class="card-body">
    <div class="section-title">
      {{ t('common.preview') }}
      <HelpTip :text="t('formBuilder.theFormAsPeople')" :label="t('formBuilder.helpForThePreview')" />
      <button class="btn btn-sm btn-outline-secondary preview-clear" @click="previewValues = {}">{{ t('formBuilder.clearAnswers') }}</button>
    </div>
    <div class="preview">
      <h2>{{ definition.title || t('formBuilder.untitledForm') }}</h2>
      <p v-if="definition.description" class="muted description">{{ definition.description }}</p>
      <FormFields :sections="preview.sections" :values="previewValues" :worked="previewWorked" :find="previewFind" />
    </div>
  </div></div></aside>
  </div>
</template>

<style scoped>
.section-head { display: flex; gap: 12px; margin-bottom: 16px; }
.amount-field { max-width: 200px; }
.section-head > .btn { white-space: nowrap; }
.question { border-top: 1px solid var(--bs-border-color); padding: 14px 0; }
.question:last-of-type { margin-bottom: 12px; }
.columns { margin: 0 0 12px; padding: 12px; border-radius: 8px; background: var(--bs-tertiary-bg); container-type: inline-size; }
.preview { max-width: 680px; margin: 0 auto; }
@media (min-width: 1200px) {
  .builder { display: grid; grid-template-columns: minmax(0, 3fr) minmax(360px, 2fr); gap: 20px; align-items: start; }
  .builder-preview { position: sticky; top: 16px; }
  .builder-preview .card-body { max-height: calc(100vh - 32px); overflow-y: auto; }
}
.preview h2 { font-size: 22px; margin-bottom: 8px; }
.preview .description { white-space: pre-line; }
.preview-clear { margin-left: auto; }
.column { padding: 8px 0; border-bottom: 1px solid var(--bs-border-color); }
.column:last-of-type { border-bottom: 0; }
.question-rules { margin: 4px 0 12px; }
.column-row { display: grid; grid-template-columns: 2fr 1.5fr 1.6fr 2fr 1.2fr auto; gap: 8px; align-items: center; margin: 8px 0; }
/* Beside the preview the editor is narrower, so a row field's settings take two lines. */
@container (max-width: 760px) {
  .column-row { grid-template-columns: 1fr 1fr 1fr; }
}
.status-row { display: flex; gap: 8px; margin-bottom: 8px; max-width: 520px; }
.check { display: flex; gap: 6px; align-items: center; color: var(--text); margin: 0; white-space: nowrap; }
.rows { width: 90px; }
.mono { font-family: var(--bs-font-monospace); }
.embed-intro { margin-bottom: 8px; }
.embed-looks { display: flex; flex-wrap: wrap; gap: 6px 20px; margin-bottom: 10px; }
.embed-code { font-size: 12px; margin-bottom: 8px; resize: vertical; }
@media (max-width: 720px) {
  .column-row { grid-template-columns: 1fr 1fr; }
}
</style>
