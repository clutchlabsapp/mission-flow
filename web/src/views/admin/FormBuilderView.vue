<script setup lang="ts">
import { computed, ref, toRaw, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../../api'
import FieldRulesEditor from '../../components/FieldRulesEditor.vue'
import FormFields from '../../components/FormFields.vue'
import HelpTip from '../../components/HelpTip.vue'
import { workForm } from '../../forms'
import { session } from '../../session'
import { apiNameFromLabel } from '../../labels'
import { useUnsavedGuard } from '../../unsaved'
import type { FieldDef, FieldType, FormColumn, FormDefinition, FormQuestion, FormSummary, LookupChoices, ObjectDetail } from '../../types'

const route = useRoute()
const router = useRouter()

const name = ref('')
const slug = ref('')
const slugTouched = ref(false)
const isActive = ref(true)
const entries = ref(0)
const definition = ref<FormDefinition>(blankDefinition())
const error = ref('')
const saved = ref(false)
// Names already saved are what entries are stored under, so they stay put.
const savedNames = ref(new Set<string>())
// Questions and columns whose name still follows their wording.
// Vue hands out proxies, so the plain objects are what is remembered.
const autoNamed = new WeakSet<object>()
const isAutoNamed = (field: object) => autoNamed.has(toRaw(field))
const nameTyped = (field: object) => autoNamed.delete(toRaw(field))

const isNew = computed(() => !route.params.id)

const { markSaved } = useUnsavedGuard(() => ({
  name: name.value, slug: slug.value, isActive: isActive.value, definition: definition.value,
}))

function blankDefinition(): FormDefinition {
  return { title: '', sections: [{ label: '', fields: [] }], statuses: ['New', 'In review', 'Done'] }
}

const questionTypes: { value: FieldType; label: string }[] = [
  { value: 'text', label: 'Short answer' },
  { value: 'textarea', label: 'Paragraph' },
  { value: 'email', label: 'Email' },
  { value: 'phone', label: 'Phone' },
  { value: 'url', label: 'Web address' },
  { value: 'number', label: 'Number' },
  { value: 'currency', label: 'Amount of money' },
  { value: 'percent', label: 'Percent' },
  { value: 'checkbox', label: 'Tick box' },
  { value: 'date', label: 'Date' },
  { value: 'datetime', label: 'Date and time' },
  { value: 'picklist', label: 'Pick one' },
  { value: 'multipicklist', label: 'Pick several' },
  { value: 'repeat', label: 'Repeating rows' },
  { value: 'formula', label: 'Calculated' },
  { value: 'reference', label: 'Record lookup' },
]
const columnTypes = questionTypes.filter((t) => t.value !== 'repeat' && t.value !== 'reference')

// Each looked-up object's fields, for choosing what labels a choice.
const objectFields = ref<Record<string, FieldDef[]>>({})
async function loadFields(object?: string) {
  if (!object || objectFields.value[object]) return
  const detail = await api.get<ObjectDetail>(`/metadata/objects/${object}`)
  objectFields.value[object] = detail.schema.fields.filter((f) => !f.encrypted && f.type !== 'repeat')
}
const shows = (q: FormQuestion, field: string) => (q.lookup?.show ?? []).includes(field)
function setShown(q: FormQuestion, field: string, on: boolean) {
  const chosen = new Set(q.lookup?.show ?? [])
  on ? chosen.add(field) : chosen.delete(field)
  q.lookup = { ...q.lookup, show: (objectFields.value[q.referenceTo!] ?? []).map((f) => f.apiName).filter((n) => chosen.has(n)) }
}
const nameOf = (object?: string) => session.objects.find((o) => o.apiName === object)
/** What a calculation's answer is shown as. */
const resultTypes: { value: FieldType; label: string }[] = [
  { value: 'number', label: 'Number' },
  { value: 'currency', label: 'Amount of money' },
  { value: 'percent', label: 'Percent' },
  { value: 'text', label: 'Text' },
  { value: 'checkbox', label: 'Yes or no' },
  { value: 'date', label: 'Date' },
]

/** An id for one of a question's inputs, so its label names it. */
const qid = (section: number, index: number, part: string) => `q-${section}-${index}-${part}`

const questions = computed(() => definition.value.sections.flatMap((s) => s.fields))

const toSlug = (text: string) =>
  text.toLowerCase().normalize('NFKD').replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '').slice(0, 60)

watch(name, (value) => {
  if (isNew.value && !slugTouched.value) slug.value = toSlug(value)
})

async function load() {
  error.value = ''
  if (isNew.value) {
    definition.value = blankDefinition()
    savedNames.value = new Set()
  } else {
    const form = await api.get<FormSummary>(`/admin/forms/${route.params.id}`)
    name.value = form.name
    slug.value = form.slug
    slugTouched.value = true
    isActive.value = form.isActive
    entries.value = form.entries
    definition.value = JSON.parse(JSON.stringify(form.definition))
    savedNames.value = new Set(form.definition.sections.flatMap((s) => s.fields.map((q) => q.apiName)))
    for (const q of questions.value) if (q.type === 'reference') loadFields(q.referenceTo)
  }
  markSaved()
}

function addQuestion(sectionIndex: number) {
  const label = `Question ${questions.value.length + 1}`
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
  if (field.type === 'reference') {
    const q = field as FormQuestion
    q.lookup ??= {}
  } else {
    delete field.referenceTo
    delete (field as FormQuestion).lookup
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
const previewFind = (question: string, search: string) =>
  api.post<LookupChoices>('/admin/forms/lookup', { definition: preview.value, question, values: previewValues.value, search })
const previewWorked = computed(() => workForm(preview.value.sections.flatMap((s) => s.fields), previewValues.value))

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
        lookup: q.type === 'reference' ? { ...q.lookup, filter: text(q.lookup?.filter) } : undefined,
        maxRows: typeof q.maxRows === 'number' ? q.maxRows : undefined,
        ...places(q),
        fields: q.fields?.map((c) => ({ ...c, hiddenWhen: text(c.hiddenWhen), requiredWhen: text(c.requiredWhen), ...places(c) })),
      })),
    })),
  }
}

async function save() {
  error.value = ''
  saved.value = false
  try {
    const body = { name: name.value, slug: slug.value, isActive: isActive.value, definition: cleaned() }
    const form = isNew.value
      ? await api.post<FormSummary>('/admin/forms', body)
      : await api.put<FormSummary>(`/admin/forms/${route.params.id}`, body)
    savedNames.value = new Set(form.definition.sections.flatMap((s) => s.fields.map((q) => q.apiName)))
    markSaved()
    saved.value = true
    if (isNew.value) router.replace(`/admin/forms/${form.id}`)
  } catch (e) {
    error.value = (e as Error).message
  }
}

watch(() => route.params.id, (id, old) => { if (!(old === undefined && id)) load() }, { immediate: true })
</script>

<template>
  <div class="page-header">
    <div>
      <h1>{{ isNew ? 'New Form' : name || 'Edit Form' }}</h1>
      <div v-if="!isNew" class="sub btn-row">
        <a :href="`/f/${slug}`" target="_blank" rel="noopener">Open the form</a>
        <router-link :to="`/admin/forms/${route.params.id}/entries`">{{ entries }} {{ entries === 1 ? 'entry' : 'entries' }}</router-link>
      </div>
    </div>
    <div class="btn-row">
      <router-link class="btn btn-outline-secondary" to="/admin/forms">Back to forms</router-link>
      <button class="btn btn-primary" :disabled="!name || !slug" @click="save">Save</button>
    </div>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <div v-else-if="saved" class="alert alert-success">Saved.</div>

  <div class="card"><div class="card-body">
    <div class="grid cols-2">
      <div class="field">
        <label for="form-name">Name <span class="req">*</span></label>
        <input id="form-name" class="form-control" v-model="name" type="text" maxlength="80" />
      </div>
      <div class="field">
        <label for="form-slug">
          Link <span class="req">*</span>
          <HelpTip text="The form is at /f/ followed by this. Lowercase letters, numbers and dashes. Changing it breaks links already shared." label="Help for the link" />
        </label>
        <input id="form-slug" class="form-control" v-model="slug" type="text" maxlength="60" @input="slugTouched = true" />
      </div>
    </div>
    <label class="check">
      <input class="form-check-input" type="checkbox" v-model="isActive" />
      Open: taking entries
    </label>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="section-title">What people see</div>
    <div class="field">
      <label for="form-title">Title <span class="req">*</span></label>
      <input id="form-title" class="form-control" v-model="definition.title" type="text" />
    </div>
    <div class="field">
      <label for="form-description">Introduction</label>
      <textarea id="form-description" class="form-control" v-model="definition.description" rows="2" />
    </div>
    <div class="grid cols-2">
      <div class="field">
        <label for="form-submit">Button wording</label>
        <input id="form-submit" class="form-control" v-model="definition.submitLabel" type="text" placeholder="Submit" />
      </div>
      <div class="field">
        <label for="form-thanks">Message after sending</label>
        <input id="form-thanks" class="form-control" v-model="definition.successMessage" type="text" placeholder="Thank you. Your entry has been received." />
      </div>
    </div>
  </div></div>

  <div v-for="(section, s) in definition.sections" :key="s" class="card"><div class="card-body">
    <div class="section-head">
      <input class="form-control" v-model="section.label" type="text" placeholder="Section heading (optional)" aria-label="Section heading" />
      <button class="btn btn-outline-danger" :disabled="definition.sections.length === 1" @click="definition.sections.splice(s, 1)">Remove section</button>
    </div>

    <div v-for="(q, i) in section.fields" :key="i" class="question">
      <div class="grid cols-3">
        <div class="field">
          <label :for="qid(s, i, 'label')">Question</label>
          <input :id="qid(s, i, 'label')" class="form-control" v-model="q.label" type="text" @input="renamed(q)" />
        </div>
        <div class="field">
          <label :for="qid(s, i, 'type')">Kind of answer</label>
          <select :id="qid(s, i, 'type')" class="form-select" v-model="q.type" :disabled="savedNames.has(q.apiName) && entries > 0" @change="changedType(q)">
            <option v-for="t in questionTypes" :key="t.value" :value="t.value">{{ t.label }}</option>
          </select>
        </div>
        <div class="field">
          <label :for="qid(s, i, 'name')">
            Name
            <HelpTip text="What conditions call this answer, and what it is stored under. Fixed once saved, so entries already in keep their answers." label="Help for the name" />
          </label>
          <input :id="qid(s, i, 'name')" class="form-control mono" v-model="q.apiName" type="text" :disabled="savedNames.has(q.apiName)" @input="nameTyped(q)" />
        </div>
        <div class="field">
          <label :for="qid(s, i, 'help')">Help text</label>
          <input :id="qid(s, i, 'help')" class="form-control" v-model="q.helpText" type="text" />
        </div>
        <template v-if="q.type === 'formula'">
          <div class="field" style="grid-column: span 2">
            <label :for="qid(s, i, 'formula')">
              Work it out as
              <HelpTip
                text="A formula over the other answers, by their names: `qty * price`, `SUM(items.amount)` to total a column of repeating rows, `COUNT(items)` for how many rows, or `IF(member, 0, 25)`. It can read calculations above it."
                label="Help for calculations"
              />
            </label>
            <input :id="qid(s, i, 'formula')" class="form-control mono" v-model="q.formula" type="text" placeholder="SUM(items.amount)" />
          </div>
          <div class="field">
            <label :for="qid(s, i, 'result')">Shown as</label>
            <select :id="qid(s, i, 'result')" class="form-select" v-model="q.formulaReturnType">
              <option v-for="t in resultTypes" :key="t.value" :value="t.value">{{ t.label }}</option>
            </select>
          </div>
        </template>
        <template v-if="q.type === 'reference'">
          <div class="field">
            <label :for="qid(s, i, 'object')">Records of</label>
            <select
              :id="qid(s, i, 'object')" class="form-select" v-model="q.referenceTo"
              :disabled="savedNames.has(q.apiName) && entries > 0" @change="loadFields(q.referenceTo)"
            >
              <option v-for="o in session.objects" :key="o.apiName" :value="o.apiName">{{ o.labelPlural }}</option>
            </select>
          </div>
          <div class="field" style="grid-column: span 2">
            <label :for="qid(s, i, 'filter')">
              Only offer records where
              <HelpTip
                text="A formula over the record's own fields, such as `active` or `region = 'North'`. `$Form.name` reads this form's answer to name, so the list can follow other answers: `site = $Form.site`. Blank offers every record. Only the fields chosen below are ever shown to people filling in the form."
                label="Help for the lookup filter"
              />
            </label>
            <input v-if="q.lookup" :id="qid(s, i, 'filter')" class="form-control mono" v-model="q.lookup.filter" type="text" placeholder="Every record" />
          </div>
          <div v-if="q.referenceTo && objectFields[q.referenceTo]" class="field span-all">
            <div class="label">Show each choice as <span class="muted">(none ticked: the {{ nameOf(q.referenceTo)?.label ?? 'record' }}'s name)</span></div>
            <div class="shown-fields">
              <label v-for="f in objectFields[q.referenceTo]" :key="f.apiName" class="check">
                <input class="form-check-input" type="checkbox" :checked="shows(q, f.apiName)" @change="setShown(q, f.apiName, ($event.target as HTMLInputElement).checked)" />
                {{ f.label }}
              </label>
            </div>
          </div>
        </template>
        <div v-if="q.type === 'picklist' || q.type === 'multipicklist'" class="field span-all">
          <label :for="qid(s, i, 'choices')">Choices, separated by commas</label>
          <input :id="qid(s, i, 'choices')" class="form-control" :value="choices(q)" type="text" @change="setChoices(q, ($event.target as HTMLInputElement).value)" />
        </div>
      </div>

      <FieldRulesEditor :field="q" :id-prefix="qid(s, i, 'rules')" class="question-rules" />

      <div v-if="q.type === 'repeat'" class="columns">
        <div class="muted">Each row asks, or works out from the row:</div>
        <div v-for="(c, ci) in q.fields" :key="ci" class="column">
        <div class="column-row">
          <input class="form-control" v-model="c.label" type="text" placeholder="Label" aria-label="Row field label" @input="renamedColumn(q, c)" />
          <select class="form-select" v-model="c.type" aria-label="Row field kind" @change="changedType(c)">
            <option v-for="t in columnTypes" :key="t.value" :value="t.value">{{ t.label }}</option>
          </select>
          <input
            v-if="c.type === 'picklist' || c.type === 'multipicklist'"
            class="form-control" :value="choices(c)" type="text" placeholder="Choices, comma-separated" aria-label="Choices"
            @change="setChoices(c, ($event.target as HTMLInputElement).value)"
          />
          <input
            v-else-if="c.type === 'formula'"
            class="form-control mono" v-model="c.formula" type="text" placeholder="qty * price" aria-label="Work it out as"
          />
          <span v-else></span>
          <select v-if="c.type === 'formula'" class="form-select" v-model="c.formulaReturnType" aria-label="Shown as">
            <option v-for="t in resultTypes" :key="t.value" :value="t.value">{{ t.label }}</option>
          </select>
          <span v-else></span>
          <button class="btn btn-outline-danger" :disabled="(q.fields?.length ?? 0) === 1" @click="q.fields!.splice(ci, 1)">Remove</button>
        </div>
        <FieldRulesEditor :field="c" :id-prefix="qid(s, i, `c${ci}`)" in-row />
        </div>
        <div class="btn-row">
          <button class="btn btn-outline-secondary" @click="addColumn(q)">Add to each row</button>
          <label class="check">
            At most
            <input class="form-control rows" v-model.number="q.maxRows" type="number" min="1" max="200" placeholder="200" aria-label="Most rows" />
            rows
          </label>
        </div>
      </div>

      <div class="btn-row">
        <button class="btn btn-outline-secondary" :disabled="i === 0" aria-label="Move up" @click="move(section.fields, i, -1)">↑</button>
        <button class="btn btn-outline-secondary" :disabled="i === section.fields.length - 1" aria-label="Move down" @click="move(section.fields, i, 1)">↓</button>
        <button class="btn btn-outline-danger" @click="section.fields.splice(i, 1)">Remove</button>
      </div>
    </div>

    <button class="btn btn-outline-secondary" @click="addQuestion(s)">Add a question</button>
  </div></div>

  <div class="btn-row" style="margin-bottom: 16px">
    <button class="btn btn-outline-secondary" @click="definition.sections.push({ label: '', fields: [] })">Add a section</button>
  </div>

  <div class="card"><div class="card-body">
    <div class="section-title">
      Preview
      <HelpTip text="The form as people will see it, laid out and following its rules as you fill it in. Nothing typed here is saved." label="Help for the preview" />
      <button class="btn btn-sm btn-outline-secondary preview-clear" @click="previewValues = {}">Clear answers</button>
    </div>
    <div class="preview">
      <h2>{{ definition.title || 'Untitled form' }}</h2>
      <p v-if="definition.description" class="muted description">{{ definition.description }}</p>
      <FormFields :sections="preview.sections" :values="previewValues" :worked="previewWorked" :find="previewFind" />
    </div>
  </div></div>

  <div class="card"><div class="card-body">
    <div class="section-title">
      Statuses
      <HelpTip text="The steps an entry moves through, such as New, In review and Done. A new entry takes the first. Each move reaches the change feed, so integrations can act on it." label="Help for statuses" />
    </div>
    <div v-for="(_, i) in definition.statuses" :key="i" class="status-row">
      <input class="form-control" v-model="definition.statuses[i]" type="text" maxlength="40" :aria-label="`Status ${i + 1}`" />
      <button class="btn btn-outline-secondary" :disabled="i === 0" aria-label="Move up" @click="move(definition.statuses, i, -1)">↑</button>
      <button class="btn btn-outline-secondary" :disabled="i === definition.statuses.length - 1" aria-label="Move down" @click="move(definition.statuses, i, 1)">↓</button>
      <button class="btn btn-outline-danger" :disabled="definition.statuses.length === 1" @click="definition.statuses.splice(i, 1)">Remove</button>
    </div>
    <button class="btn btn-outline-secondary" @click="definition.statuses.push('')">Add a status</button>
  </div></div>
</template>

<style scoped>
.section-head { display: flex; gap: 12px; margin-bottom: 16px; }
.section-head > .btn { white-space: nowrap; }
.question { border-top: 1px solid var(--bs-border-color); padding: 14px 0; }
.question:last-of-type { margin-bottom: 12px; }
.columns { margin: 0 0 12px; padding: 12px; border-radius: 8px; background: var(--bs-tertiary-bg); }
.shown-fields { display: flex; flex-wrap: wrap; gap: 6px 16px; }
.label { font-size: 12px; color: var(--muted); margin-bottom: 4px; }
.preview { max-width: 680px; margin: 0 auto; }
.preview h2 { font-size: 22px; margin-bottom: 8px; }
.preview .description { white-space: pre-line; }
.preview-clear { margin-left: auto; }
.column { padding: 8px 0; border-bottom: 1px solid var(--bs-border-color); }
.column:last-of-type { border-bottom: 0; }
.question-rules { margin: 4px 0 12px; }
.column-row { display: grid; grid-template-columns: 2fr 1.2fr 2fr 1.2fr auto; gap: 8px; align-items: center; margin: 8px 0; }
.status-row { display: flex; gap: 8px; margin-bottom: 8px; max-width: 520px; }
.check { display: flex; gap: 6px; align-items: center; color: var(--text); margin: 0; white-space: nowrap; }
.rows { width: 90px; }
.mono { font-family: var(--bs-font-monospace); }
@media (max-width: 720px) {
  .column-row { grid-template-columns: 1fr 1fr; }
}
</style>
