<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../../api'
import FieldInput from '../../components/FieldInput.vue'
import HelpTip from '../../components/HelpTip.vue'
import { session } from '../../session'
import { useUnsavedGuard } from '../../unsaved'
import type { FieldDef, FormDefinition, FormField, FormSummary, ObjectDetail, UserPublic } from '../../types'

const route = useRoute()
const router = useRouter()

const name = ref('')
const slug = ref('')
const slugTouched = ref(false)
const objectApiName = ref('')
const isActive = ref(true)
const ownerId = ref<string | null>(null)
const definition = ref<FormDefinition>({ title: '', sections: [{ label: '', fields: [] }] })
// Hidden values are edited as a list, so a row can exist before its field
// is chosen.
const hidden = ref<{ field: string; value: unknown }[]>([])
const fields = ref<FieldDef[]>([])
const owners = ref<UserPublic[]>([])
const error = ref('')
const saved = ref(false)

const isNew = computed(() => !route.params.id)

const { markSaved } = useUnsavedGuard(() => ({
  name: name.value, slug: slug.value, objectApiName: objectApiName.value, isActive: isActive.value,
  ownerId: ownerId.value, definition: definition.value, hidden: hidden.value,
}))

/** Formulas and auto-numbers are worked out; a lookup would show strangers records. */
const askable = computed(() => fields.value.filter((f) => !['formula', 'autoNumber', 'reference'].includes(f.type)))
const fieldByName = (apiName: string) => fields.value.find((f) => f.apiName === apiName)

const asked = computed(() => new Set(definition.value.sections.flatMap((s) => s.fields.map((q) => q.fieldApiName))))
const hiddenNames = computed(() => new Set(hidden.value.map((h) => h.field)))

/** Fields a question or hidden value may use: unused ones, and its own. */
function choices(current: string) {
  return askable.value.filter((f) => f.apiName === current || (!asked.value.has(f.apiName) && !hiddenNames.value.has(f.apiName)))
}

/** Required fields the form neither asks for nor fills in: saving would fail. */
const missingRequired = computed(() =>
  askable.value.filter(
    (f) => f.required && (f.defaultValue === undefined || f.defaultValue === null) && !asked.value.has(f.apiName) && !hiddenNames.value.has(f.apiName),
  ),
)

const toSlug = (text: string) =>
  text.toLowerCase().normalize('NFKD').replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '').slice(0, 60)

watch(name, (value) => {
  if (isNew.value && !slugTouched.value) slug.value = toSlug(value)
  if (isNew.value && !definition.value.title) definition.value.title = value
})

async function loadFields() {
  fields.value = objectApiName.value
    ? (await api.get<ObjectDetail>(`/metadata/objects/${objectApiName.value}`)).schema.fields
    : []
}

/** A new form starts with the questions its object cannot be saved without. */
async function chooseObject() {
  await loadFields()
  hidden.value = []
  definition.value.sections = [{ label: '', fields: missingRequired.value.map((f) => ({ fieldApiName: f.apiName, required: true })) }]
}

async function load() {
  error.value = ''
  owners.value = (await api.get<UserPublic[]>('/admin/users')).filter((u) => u.isActive)
  if (isNew.value) {
    ownerId.value = session.user?.id ?? null
  } else {
    const form = await api.get<FormSummary>(`/admin/forms/${route.params.id}`)
    name.value = form.name
    slug.value = form.slug
    slugTouched.value = true
    objectApiName.value = form.objectApiName
    isActive.value = form.isActive
    ownerId.value = form.ownerId ?? null
    definition.value = { ...form.definition, sections: form.definition.sections.map((s) => ({ ...s, fields: [...s.fields] })) }
    hidden.value = Object.entries(form.definition.hidden ?? {}).map(([field, value]) => ({ field, value }))
    await loadFields()
  }
  markSaved()
}

function addQuestion(sectionIndex: number) {
  const next = choices('')[0]
  if (next) definition.value.sections[sectionIndex].fields.push({ fieldApiName: next.apiName, required: false })
}

function move(list: FormField[], index: number, delta: number) {
  const to = index + delta
  if (to < 0 || to >= list.length) return
  const [item] = list.splice(index, 1)
  list.splice(to, 0, item)
}

function addHidden() {
  const next = choices('')[0]
  if (next) hidden.value.push({ field: next.apiName, value: next.defaultValue ?? null })
}

/** Blank wording falls back to the field's own, so it is left out. */
function cleaned(): FormDefinition {
  const text = (v?: string) => (v && v.trim() ? v.trim() : undefined)
  return {
    title: definition.value.title,
    description: text(definition.value.description),
    submitLabel: text(definition.value.submitLabel),
    successMessage: text(definition.value.successMessage),
    sections: definition.value.sections.map((s) => ({
      label: text(s.label),
      fields: s.fields.map((q) => ({
        fieldApiName: q.fieldApiName,
        label: text(q.label),
        helpText: text(q.helpText),
        required: q.required,
        showWhen: text(q.showWhen),
      })),
    })),
    hidden: Object.fromEntries(hidden.value.map((h) => [h.field, h.value])),
  }
}

async function save() {
  error.value = ''
  saved.value = false
  try {
    const body = {
      name: name.value, slug: slug.value, objectApiName: objectApiName.value, isActive: isActive.value,
      ownerId: ownerId.value, definition: cleaned(),
    }
    const form = isNew.value
      ? await api.post<FormSummary>('/admin/forms', body)
      : await api.put<FormSummary>(`/admin/forms/${route.params.id}`, body)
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
      <div v-if="!isNew" class="sub">
        <a :href="`/f/${slug}`" target="_blank" rel="noopener">Open the form</a>
      </div>
    </div>
    <div class="btn-row">
      <router-link class="btn btn-outline-secondary" to="/admin/forms">Back to forms</router-link>
      <button class="btn btn-primary" :disabled="!name || !slug || !objectApiName" @click="save">Save</button>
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
      <div class="field">
        <label for="form-object">
          Entries become <span class="req">*</span>
          <HelpTip text="Each entry is saved as a new record of this object." label="Help for the object" />
        </label>
        <select id="form-object" class="form-select" v-model="objectApiName" :disabled="!isNew" @change="chooseObject">
          <option value="" disabled>Choose an object</option>
          <option v-for="o in session.objects" :key="o.apiName" :value="o.apiName">{{ o.labelPlural }}</option>
        </select>
      </div>
      <div class="field">
        <label for="form-owner">
          Owner of entries
          <HelpTip text="Entries are owned by this person, so they can see them even when the object is private. The form closes if they are deactivated." label="Help for the owner" />
        </label>
        <select id="form-owner" class="form-select" v-model="ownerId">
          <option v-for="user in owners" :key="user.id" :value="user.id">{{ user.name }}</option>
        </select>
      </div>
    </div>
    <label class="check">
      <input class="form-check-input" type="checkbox" v-model="isActive" />
      Open: taking entries
    </label>
  </div></div>

  <template v-if="objectApiName">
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

      <div v-for="(q, i) in section.fields" :key="q.fieldApiName" class="question">
        <div class="grid cols-3">
          <div class="field">
            <label>Field</label>
            <select class="form-select" v-model="q.fieldApiName">
              <option v-for="f in choices(q.fieldApiName)" :key="f.apiName" :value="f.apiName">{{ f.label }}</option>
            </select>
          </div>
          <div class="field">
            <label>Question wording</label>
            <input class="form-control" v-model="q.label" type="text" :placeholder="fieldByName(q.fieldApiName)?.label" />
          </div>
          <div class="field">
            <label>Help text</label>
            <input class="form-control" v-model="q.helpText" type="text" :placeholder="fieldByName(q.fieldApiName)?.helpText" />
          </div>
          <div class="field span-all">
            <label>
              Ask only when
              <HelpTip
                text="A formula over the form's other answers, such as `hasChildren` or `ISPICKVAL(personType, 'volunteer')`. Leave it blank to always ask. A question that is not asked is not saved."
                label="Help for conditions"
              />
            </label>
            <input class="form-control mono" v-model="q.showWhen" type="text" placeholder="Always" />
          </div>
        </div>
        <div class="btn-row">
          <label class="check">
            <input
              class="form-check-input"
              type="checkbox"
              :checked="q.required || fieldByName(q.fieldApiName)?.required"
              :disabled="fieldByName(q.fieldApiName)?.required"
              @change="q.required = ($event.target as HTMLInputElement).checked"
            />
            Required
          </label>
          <button class="btn btn-outline-secondary" :disabled="i === 0" aria-label="Move up" @click="move(section.fields, i, -1)">↑</button>
          <button class="btn btn-outline-secondary" :disabled="i === section.fields.length - 1" aria-label="Move down" @click="move(section.fields, i, 1)">↓</button>
          <button class="btn btn-outline-danger" @click="section.fields.splice(i, 1)">Remove</button>
        </div>
      </div>

      <button class="btn btn-outline-secondary" :disabled="!choices('').length" @click="addQuestion(s)">Add a question</button>
    </div></div>

    <div class="btn-row" style="margin-bottom: 16px">
      <button class="btn btn-outline-secondary" @click="definition.sections.push({ label: '', fields: [] })">Add a section</button>
    </div>

    <div class="card"><div class="card-body">
      <div class="section-title">
        Filled in for every entry
        <HelpTip text="Values each entry gets without asking, such as a Source of “Website”. People filling in the form never see them." label="Help for hidden values" />
      </div>
      <div v-for="(h, i) in hidden" :key="i" class="hidden-row">
        <div class="field">
          <label>Field</label>
          <select class="form-select" v-model="h.field" @change="h.value = null">
            <option v-for="f in choices(h.field)" :key="f.apiName" :value="f.apiName">{{ f.label }}</option>
          </select>
        </div>
        <FieldInput v-if="fieldByName(h.field)" v-model="h.value" :field="{ ...fieldByName(h.field)!, label: 'Value', helpText: undefined, required: false }" />
        <button class="btn btn-outline-danger" @click="hidden.splice(i, 1)">Remove</button>
      </div>
      <button class="btn btn-outline-secondary" :disabled="!choices('').length" @click="addHidden">Add a value</button>
    </div></div>

    <div v-if="missingRequired.length" class="alert alert-warning">
      {{ missingRequired.map((f) => f.label).join(', ') }}
      {{ missingRequired.length === 1 ? 'is' : 'are' }} required, so the form must ask for
      {{ missingRequired.length === 1 ? 'it' : 'them' }} or fill {{ missingRequired.length === 1 ? 'it' : 'them' }} in.
    </div>
  </template>
</template>

<style scoped>
.section-head { display: flex; gap: 12px; margin-bottom: 16px; }
.section-head > .btn { white-space: nowrap; }
.question { border-top: 1px solid var(--bs-border-color); padding: 14px 0; }
.question:last-of-type { margin-bottom: 12px; }
.hidden-row { display: grid; grid-template-columns: 1fr 1fr auto; gap: 0 16px; align-items: end; }
.hidden-row > .btn { margin-bottom: 16px; }
.check { display: flex; gap: 6px; align-items: center; color: var(--text); margin: 0; }
.mono { font-family: var(--bs-font-monospace); }
@media (max-width: 720px) {
  .hidden-row { grid-template-columns: 1fr; }
}
</style>
