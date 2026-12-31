<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../../api'
import { useSetupObjects } from '../../setupObjects'
import FieldInput from '../../components/FieldInput.vue'
import HelpTip from '../../components/HelpTip.vue'
import RollupEditor from '../../components/RollupEditor.vue'
import AccessRulesEditor from '../../components/AccessRulesEditor.vue'
import { labelFromApiName } from '../../labels'
import { useUnsavedGuard } from '../../unsaved'
import { lookupsPicked } from '../../lookups'
import { moved } from '../../nav'
import { ENCRYPTABLE, type FieldDef, type FieldType, type ObjectSchema, type ValidationRule } from '../../types'
import T from '../../components/T.vue'
import { typeLabel } from '../../fieldTypes'
import { t } from '../../i18n'
import SaveBar from '../../components/SaveBar.vue'

const { objects: setupObjects } = useSetupObjects()

const route = useRoute()
const schema = ref<ObjectSchema | null>(null)
const error = ref('')
const notice = ref('')
const editingField = ref<FieldDef | null>(null)
const editingIndex = ref(-1)
const editingRule = ref<ValidationRule | null>(null)
const ruleIndex = ref(-1)
const ruleCheck = ref<{ valid: boolean; error?: string | null } | null>(null)
const formulaCheck = ref<{ valid: boolean; error?: string | null } | null>(null)
// A new field's or rule's label follows its API name until the admin types one.
const fieldLabelTouched = ref(false)
const ruleLabelTouched = ref(false)

// Field and rule edits are drafts until Save object, so they count too.
const { dirty, markSaved } = useUnsavedGuard(() => ({
  schema: schema.value,
  field: editingField.value,
  rule: editingRule.value,
}))

watch(() => editingField.value?.apiName, (apiName) => {
  if (editingField.value && editingIndex.value < 0 && !fieldLabelTouched.value) {
    editingField.value.label = labelFromApiName(apiName ?? '')
  }
})
watch(() => editingRule.value?.apiName, (apiName) => {
  if (editingRule.value && ruleIndex.value < 0 && !ruleLabelTouched.value) {
    editingRule.value.label = labelFromApiName(apiName ?? '')
  }
})

const fieldTypes: FieldType[] = [
  'text', 'textarea', 'email', 'phone', 'url',
  'number', 'currency', 'percent', 'checkbox',
  'date', 'datetime', 'picklist', 'multipicklist',
  'reference', 'autoNumber', 'formula', 'rollup', 'repeat',
]

/// The types a repeating section's own fields may have: plain values, with
/// nothing to look up or work out.
const columnTypes: FieldType[] = [
  'text', 'textarea', 'email', 'phone', 'url',
  'number', 'currency', 'percent', 'checkbox',
  'date', 'datetime', 'picklist', 'multipicklist',
]

function addColumn() {
  const field = editingField.value!
  field.fields = [...(field.fields ?? []), { apiName: '', label: '', type: 'text', required: false }]
}

/// A column's choices are typed as a comma-separated list; each is stored as
/// it is written.
function columnChoices(column: FieldDef): string {
  return (column.picklistValues ?? []).map((p) => p.label).join(', ')
}
function setColumnChoices(column: FieldDef, text: string) {
  column.picklistValues = text.split(',').map((s) => s.trim()).filter(Boolean)
    .map((value) => ({ value, label: value, active: true }))
}

/// Lookups, unique fields and auto-numbers are indexed whether or not the box
/// is ticked, because the system itself queries them.
const indexedImplicitly = computed(() => {
  const field = editingField.value
  if (!field) return false
  return field.unique === true || field.type === 'reference' || field.type === 'autoNumber'
})

const canEncrypt = computed(() => !!editingField.value && ENCRYPTABLE.includes(editingField.value.type)
  && editingField.value.apiName !== schema.value?.nameField)
/** The schema as last saved, to tell what a save will convert. */
const saved = ref<ObjectSchema | null>(null)
const originalEncrypted = computed(() =>
  !!saved.value?.fields.find((f) => f.apiName === editingField.value?.apiName)?.encrypted)
const encryption = ref<{ configured: boolean; minimumKeyLength: number } | null>(null)
api.get<{ configured: boolean; minimumKeyLength: number }>('/admin/encryption')
  .then((status) => { encryption.value = status })
  .catch(() => { /* the save will say so */ })

/** An encrypted value cannot be indexed or compared, so those go with it. */
function setEncrypted(on: boolean) {
  const field = editingField.value!
  field.encrypted = on
  if (on) {
    field.unique = false
    field.indexed = false
  }
}

const isPicklist = computed(() => editingField.value?.type === 'picklist' || editingField.value?.type === 'multipicklist')
const existingFieldNames = computed(() => schema.value?.fields.map((f) => f.apiName) ?? [])

/// A path the admin can copy, using a lookup this object actually has.
const lookupExample = computed(() => {
  const lookup = schema.value?.fields.find((f) => f.type === 'reference')
  return lookup ? `${lookup.apiName}.name` : 'lookupField.name'
})

/** The plugin this object came with, and the parts only its updates change. */
interface Owner { name: string; known: boolean; fields: string[]; rules: string[] }
const owner = ref<Owner | null>(null)
const locked = (field: FieldDef) => owner.value?.fields.includes(field.apiName) ?? false
const lockedRule = (rule: ValidationRule) => owner.value?.rules.includes(rule.apiName) ?? false

async function load() {
  error.value = ''
  renaming.value = null
  const object = route.params.object
  const [found, plugin] = await Promise.all([
    api.get<ObjectSchema>(`/admin/objects/${object}`),
    api.get<Owner | null>(`/admin/objects/${object}/plugin`),
  ])
  owner.value = plugin
  schema.value = found
  schema.value.accessRules ??= []
  saved.value = JSON.parse(JSON.stringify(schema.value))
  markSaved()
  openFromLink()
}

/** A link from the search box can open a field (?field=<apiName>) or start a
 *  new one (?new=field), then bring the editor into view. */
function openFromLink() {
  // Moving to another object, the link waits for that object to load.
  if (!schema.value || schema.value.apiName !== route.params.object) return
  const index = schema.value.fields.findIndex((f) => f.apiName === route.query.field)
  const wanted = index >= 0 ? index : route.query.new === 'field' ? -1 : null
  if (wanted === null || (wanted >= 0 && locked(schema.value.fields[wanted]))) return
  const already = editingField.value && editingIndex.value === wanted && wanted >= 0
  if (!already) {
    // The link stays on this page, so nothing asked before it came; a
    // field half edited here is asked about before it is replaced.
    if (fieldChanged() && !window.confirm(t('objectBuilder.discardYourChangesTo'))) return
    // Only opening the editor changes nothing worth asking about on leaving.
    const wasClean = !dirty.value
    if (wanted >= 0) editField(wanted)
    else newField()
    if (wasClean) markSaved()
  }
  nextTick(() => document.getElementById('field-editor')?.scrollIntoView({ behavior: 'smooth', block: 'start' }))
}

/** Whether the field editor holds anything not yet applied. */
function fieldChanged() {
  const field = editingField.value
  if (!field || !schema.value) return false
  if (editingIndex.value < 0) return !!(field.apiName || field.label)
  return JSON.stringify(field) !== JSON.stringify(schema.value.fields[editingIndex.value])
}
watch(() => [route.query.field, route.query.new], openFromLink)

/** What this save deletes, by name: the server takes a field that is only
 *  missing as a mistake, such as a page left open while someone added it. */
function deleting(): string[] {
  return (saved.value?.fields ?? []).flatMap((was) => {
    const now = schema.value!.fields.find((f) => f.apiName === was.apiName)
    if (!now) return [was.apiName]
    return (was.fields ?? []).filter((c) => !now.fields?.some((n) => n.apiName === c.apiName)).map((c) => `${was.apiName}.${c.apiName}`)
  })
}

async function save() {
  error.value = ''
  notice.value = ''
  try {
    const gone = deleting()
    const query = gone.length ? `?deleteFields=${encodeURIComponent(gone.join(','))}` : ''
    schema.value = await api.put<ObjectSchema>(`/admin/objects/${route.params.object}${query}`, schema.value)
    saved.value = JSON.parse(JSON.stringify(schema.value))
    markSaved()
    notice.value = t('objectBuilder.savedTheChangeIs')
  } catch (e) {
    error.value = (e as Error).message
  }
}

/** Back to the object as last saved, once they say so. */
async function discard() {
  if (!window.confirm(t('objectBuilder.discardAllChanges'))) return
  editingField.value = null
  editingRule.value = null
  notice.value = ''
  await load()
}

function newField() {
  formulaCheck.value = null
  fieldLabelTouched.value = false
  editingIndex.value = -1
  editingField.value = { apiName: '', label: '', type: 'text', required: false, unique: false, indexed: false }
}

function editField(index: number) {
  formulaCheck.value = null
  editingIndex.value = index
  editingField.value = JSON.parse(JSON.stringify(schema.value!.fields[index]))
}

/** Fields a new record can start with a value in; an auto-number keeps its
 *  format in defaultValue, so it is left alone. */
const hasDefault = computed(() => !!editingField.value && !['formula', 'rollup', 'repeat', 'autoNumber'].includes(editingField.value.type))
const isBlankDefault = (value: unknown) =>
  value === undefined || value === null || value === '' || (Array.isArray(value) && value.length === 0)
/** A new field's default goes when its kind changes, as it would not fit. */
watch(() => [editingField.value, editingField.value?.type] as const, ([field, type], [was, oldType]) => {
  if (field && field === was && type !== oldType) delete field.defaultValue
  // A roll-up starts empty; its editor picks the first object it can count.
  if (field && type === 'rollup' && !field.rollup) {
    field.rollup = { object: '', via: '', function: 'count', filters: [] }
    field.required = false
    field.unique = false
  }
})

/** A roll-up already saved can be recounted for every record. */
const savedRollup = computed(() => {
  const field = editingField.value
  return editingIndex.value >= 0 && field?.type === 'rollup'
    && saved.value?.fields.some((f) => f.apiName === field.apiName && f.type === 'rollup')
})
async function recalculate() {
  const field = editingField.value!
  error.value = ''
  try {
    await api.post(`/admin/objects/${route.params.object}/fields/${field.apiName}/recount`, {})
    notice.value = t('objectBuilder.recountingForEveryRecord', { label: field.label })
  } catch (e) {
    error.value = (e as Error).message
  }
}

const fieldEditor = ref<HTMLElement | null>(null)
function applyField() {
  if (!editingField.value || !schema.value || !lookupsPicked(fieldEditor.value)) return
  const field = editingField.value
  // An emptied number box reads as '', which the server cannot take as a limit.
  if (typeof field.maxRows !== 'number' || field.type !== 'repeat') delete field.maxRows
  if (field.type !== 'repeat') delete field.fields
  if (field.type !== 'rollup') delete field.rollup
  if (!hasDefault.value || isBlankDefault(field.defaultValue)) delete field.defaultValue
  if (editingIndex.value >= 0) {
    schema.value.fields[editingIndex.value] = editingField.value
  } else {
    schema.value.fields.push(editingField.value)
  }
  editingField.value = null
}

/** Whether Apply has changed the object since it was last saved. Only an
 *  open editor, with nothing applied yet, doesn't count. */
const draftChanged = computed(() => !!schema.value && !!saved.value && JSON.stringify(schema.value) !== JSON.stringify(saved.value))

const isSaved = (field: FieldDef) => !!saved.value?.fields.some((f) => f.apiName === field.apiName)

function removeField(index: number) {
  const field = schema.value!.fields[index]
  if (isSaved(field) && !confirm(t('objectBuilder.removeThisFieldDeletes', { label: field.label }))) return
  schema.value!.fields.splice(index, 1)
}

/** A column already saved keeps its name, and takes its values with it. */
const savedColumn = (column: FieldDef) => !!saved.value?.fields
  .find((f) => f.apiName === editingField.value?.apiName)?.fields?.some((c) => c.apiName === column.apiName)
const columnNames = ref<Set<FieldDef>>(new Set())
watch(editingField, (field) => { columnNames.value = new Set((field?.fields ?? []).filter(savedColumn)) })
function removeColumn(index: number) {
  const column = editingField.value!.fields![index]
  if (columnNames.value.has(column) && !confirm(t('objectBuilder.removeThisFieldDeletes', { label: column.label }))) return
  editingField.value!.fields!.splice(index, 1)
}

/** Renaming happens at once, not with the draft: the values move too. */
const renaming = ref<{ field: FieldDef; to: string } | null>(null)
const busy = ref(false)
function startRename(field: FieldDef) {
  error.value = ''
  notice.value = ''
  renaming.value = { field, to: field.apiName }
  nextTick(() => document.getElementById('field-new-name')?.focus())
}
async function rename() {
  const { field, to } = renaming.value!
  error.value = ''
  busy.value = true
  try {
    await api.post(`/admin/objects/${route.params.object}/fields/${field.apiName}/rename`, { apiName: to })
    await load()
    notice.value = t('objectBuilder.renamedTo', { from: field.apiName, to })
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

function addPicklistValue() {
  const field = editingField.value!
  field.picklistValues = [...(field.picklistValues ?? []), { value: '', label: '', active: true }]
}

/** Moves a choice earlier or later in the list people pick from. */
function movePicklistValue(index: number, by: number) {
  const field = editingField.value!
  field.picklistValues = moved(field.picklistValues ?? [], index, index + by)
}

function newRule() {
  ruleIndex.value = -1
  ruleCheck.value = null
  ruleLabelTouched.value = false
  editingRule.value = { apiName: '', label: '', condition: '', errorMessage: '', errorField: null, active: true }
}

function editRule(index: number) {
  ruleIndex.value = index
  ruleCheck.value = null
  editingRule.value = JSON.parse(JSON.stringify(schema.value!.validationRules[index]))
}

async function checkFormula() {
  formulaCheck.value = await api.post('/admin/objects/validate-formula', {
    expression: editingField.value!.formula ?? '',
    objectApiName: route.params.object,
    fieldApiName: editingField.value!.apiName,
  })
}

async function checkCondition() {
  ruleCheck.value = await api.post('/admin/objects/validate-formula', {
    expression: editingRule.value!.condition,
    objectApiName: route.params.object,
  })
}

function applyRule() {
  if (!editingRule.value || !schema.value) return
  if (ruleIndex.value >= 0) {
    schema.value.validationRules[ruleIndex.value] = editingRule.value
  } else {
    schema.value.validationRules.push(editingRule.value)
  }
  editingRule.value = null
}

watch(() => route.params.object, load, { immediate: true })
</script>

<template>
  <template v-if="schema">
    <div class="page-header">
      <div>
        <div class="sub">{{ t('nav.admin.objects') }}</div>
        <h1>{{ schema.labelPlural }}</h1>
        <div class="sub">{{ schema.apiName }}</div>
      </div>
      <div class="btn-row">
        <router-link class="btn btn-outline-secondary" :to="`/admin/objects/${schema.apiName}/layout`">{{ t('objectBuilder.editLayout') }}</router-link>
        <button class="btn btn-primary" @click="save">{{ t('objectBuilder.saveObject') }}</button>
      </div>
    </div>

    <div v-if="error" class="alert alert-danger">{{ error }}</div>
    <div v-if="notice" class="alert alert-primary">{{ notice }}</div>
    <!-- Apply only changes this page's draft. Until Save object, this bar stays
         in view so the change isn't lost by leaving. -->
    <div v-if="draftChanged" class="unsaved-bar alert alert-warning" role="status">
      <span>{{ t('objectBuilder.changesNotSavedYet') }}</span>
      <div class="btn-row">
        <button class="btn btn-sm btn-outline-secondary" type="button" @click="discard">{{ t('objectBuilder.discardChanges') }}</button>
        <button class="btn btn-sm btn-primary" type="button" @click="save">{{ t('objectBuilder.saveObject') }}</button>
      </div>
    </div>
    <div v-if="owner" class="alert alert-secondary">
      {{ t('objectBuilder.cameWithThePlugin', { name: owner.name }) }}
      <template v-if="!owner.known">{{ t('objectBuilder.whichFieldsAreYours') }}</template>
    </div>

    <div class="card"><div class="card-body">
      <div class="section-title">{{ t('objectBuilder.properties') }}</div>
      <div class="grid cols-3">
        <div class="field">
          <label for="object-label">{{ t('common.label') }}</label>
          <input id="object-label" class="form-control" v-model="schema.label" :disabled="!!owner" />
        </div>
        <div class="field">
          <label for="object-plural-label">{{ t('common.pluralLabel') }}</label>
          <input id="object-plural-label" class="form-control" v-model="schema.labelPlural" :disabled="!!owner" />
        </div>
        <div class="field">
          <label for="object-name-field">
            {{ t('objectBuilder.nameField') }}
            <HelpTip
              :text="t('objectBuilder.theFieldThatTitles')"
              :label="t('objectBuilder.helpForNameField')"
            />
          </label>
          <select id="object-name-field" class="form-select" v-model="schema.nameField" :disabled="!!owner">
            <option v-for="field in schema.fields" :key="field.apiName" :value="field.apiName">{{ field.label }}</option>
          </select>
        </div>
        <div class="field">
          <label for="object-sharing-model">
            {{ t('objectBuilder.sharingModel') }}
            <HelpTip
              :text="t('objectBuilder.whoCanSeeAnd')"
              :label="t('objectBuilder.helpForSharingModel')"
            />
          </label>
          <select id="object-sharing-model" class="form-select" v-model="schema.sharingModel">
            <option value="private">{{ t('objectBuilder.privateOwnerOnly') }}</option>
            <option value="publicRead">{{ t('objectBuilder.publicRead') }}</option>
            <option value="publicReadWrite">{{ t('objectBuilder.publicReadWrite') }}</option>
          </select>
        </div>
        <div class="field">
          <label for="object-show-in-navigation">
            {{ t('objectBuilder.showInNavigation') }}
            <HelpTip
              :text="t('objectBuilder.turnThisOffFor')"
              :label="t('objectBuilder.helpForShowIn')"
            />
          </label>
          <input id="object-show-in-navigation" class="form-check-input" v-model="schema.showInNavigation" type="checkbox" />
        </div>
        <div class="field">
          <label for="object-navigation-order">
            {{ t('objectBuilder.navigationOrder') }}
            <HelpTip
              :text="t('objectBuilder.lowerNumbersSortFirst')"
              :label="t('objectBuilder.helpForNavigationOrder')"
            />
          </label>
          <input id="object-navigation-order" class="form-control" v-model.number="schema.displayOrder as number" type="number" min="1" />
        </div>
        <div class="field span-all">
          <label for="object-description">{{ t('common.description') }}</label>
          <input id="object-description" class="form-control" v-model="schema.description as string" :disabled="!!owner" />
        </div>
      </div>
    </div></div>

    <!-- On a wide screen the field being edited sits beside the list, so the
         list stays in view while the field changes. -->
    <div class="field-split" :class="{ open: editingField || renaming }">
    <div class="field-split-list card"><div class="card-body">
      <div class="section-title">{{ t('common.fields') }}</div>
      <div class="table-wrap">
        <table class="table table-hover align-middle">
          <thead>
            <tr><th>{{ t('common.label') }}</th><th>{{ t('common.apiName') }}</th><th>{{ t('common.type') }}</th><th>{{ t('common.required') }}</th><th>{{ t('objectBuilder.indexed') }}</th><th>{{ t('common.actions') }}</th></tr>
          </thead>
          <tbody>
            <tr v-for="(field, index) in schema.fields" :key="field.apiName" :class="{ 'table-active': editingField && editingIndex === index }" :aria-current="editingField && editingIndex === index ? 'true' : undefined">
              <td>
                {{ field.label }}
                <span v-if="field.encrypted" class="badge rounded-pill bg-body-secondary text-body-secondary" :title="t('objectBuilder.encryptedCannotBeSearched')">{{ t('objectBuilder.encrypted') }}</span>
              </td>
              <td class="muted">{{ field.apiName }}</td>
              <td>
                {{ typeLabel(field.type) }}
                <span v-if="field.referenceTo" class="badge rounded-pill bg-body-secondary text-body-secondary">→ {{ field.referenceTo }}</span>
                <span v-if="field.rollup" class="badge rounded-pill bg-body-secondary text-body-secondary">{{ t('common.of', { function: field.rollup.function, name: field.rollup.object }) }}</span>
              </td>
              <td>{{ field.required ? t('common.yes') : '' }}</td>
              <td>
                <span v-if="field.indexed || field.unique || field.type === 'reference' || field.type === 'autoNumber'">
                  {{ t('common.yes') }}
                </span>
              </td>
              <td class="right">
                <span v-if="locked(field)" class="muted small">{{ t('objectBuilder.partOf', { name: owner!.name }) }}</span>
                <div v-else class="btn-row" style="justify-content: flex-end">
                  <button class="btn btn-outline-secondary" @click="editField(index)">{{ t('common.edit') }}</button>
                  <button v-if="isSaved(field)" class="btn btn-outline-secondary" @click="startRename(field)">{{ t('objectBuilder.rename') }}</button>
                  <button class="btn btn-outline-danger" @click="removeField(index)">{{ t('common.remove') }}</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div class="btn-row" style="margin-top: 12px"><button class="btn btn-outline-secondary" @click="newField">{{ t('objectBuilder.addField') }}</button></div>
    </div></div>

    <div v-if="editingField || renaming" class="field-split-editor">
    <form v-if="renaming" class="card" @submit.prevent="rename"><div class="card-body">
      <div class="section-title">{{ t('objectBuilder.renameField', { label: renaming.field.label }) }}</div>
      <p v-if="dirty" class="alert alert-warning">{{ t('objectBuilder.saveOrDiscardFirst') }}</p>
      <div class="field" style="max-width: 360px">
        <label for="field-new-name">{{ t('objectBuilder.newApiName') }}</label>
        <input id="field-new-name" class="form-control" v-model.trim="renaming.to" autocomplete="off" />
      </div>
      <p>{{ t('objectBuilder.renamingMovesItsValues') }}</p>
      <div class="btn-row">
        <button class="btn btn-primary" type="submit" :disabled="busy || dirty || !renaming.to || renaming.to === renaming.field.apiName">{{ t('objectBuilder.renameField2') }}</button>
        <button class="btn btn-outline-secondary" type="button" :disabled="busy" @click="renaming = null">{{ t('common.cancel') }}</button>
      </div>
    </div></form>

    <div v-if="editingField" id="field-editor" ref="fieldEditor" class="card"><div class="card-body">
      <div class="section-title">{{ editingIndex >= 0 ? t('objectBuilder.editField') : t('objectBuilder.newField') }}</div>
      <div class="grid cols-3">
        <div class="field">
          <label for="object-api-name">{{ t('common.apiName') }}</label>
          <input id="object-api-name" class="form-control" v-model="editingField.apiName" :disabled="editingIndex >= 0" />
        </div>
        <div class="field">
          <label for="object-label-2">{{ t('common.label') }}</label>
          <input id="object-label-2" class="form-control" v-model="editingField.label" @input="fieldLabelTouched = true" />
        </div>
        <div class="field">
          <label for="object-type">
            {{ t('common.type') }}
            <HelpTip
              :text="t('objectBuilder.aFieldsTypeIs')"
              :label="t('objectBuilder.helpForType')"
            />
          </label>
          <select id="object-type" class="form-select" v-model="editingField.type" :disabled="editingIndex >= 0">
            <option v-for="type in fieldTypes" :key="type" :value="type">{{ typeLabel(type) }}</option>
          </select>
        </div>
      </div>
      <div class="grid cols-3">
        <div v-if="editingField.type !== 'rollup'" class="field">
          <label for="object-required">{{ t('common.required') }}</label>
          <input id="object-required" class="form-check-input" v-model="editingField.required" type="checkbox" />
        </div>
        <div v-if="editingField.type !== 'repeat'" class="field">
          <label for="object-indexed">
            {{ t('objectBuilder.indexed') }}
            <HelpTip
              :text="t('objectBuilder.givesThisFieldIts', { value: 'https://github.com/clutchlabsapp/mission-flow/blob/main/docs' })"
              :label="t('objectBuilder.helpForIndexed')"
            />
          </label>
          <input id="object-indexed"
            class="form-check-input"
            v-model="editingField.indexed"
            type="checkbox"
            :disabled="indexedImplicitly || editingField.encrypted"
            :checked="editingField.indexed || indexedImplicitly"
          />
          <div v-if="indexedImplicitly" class="help">{{ t('objectBuilder.alwaysIndexedForThis') }}</div>
        </div>
        <div v-if="editingField.type !== 'repeat' && editingField.type !== 'rollup'" class="field">
          <label for="object-unique">
            {{ t('objectBuilder.unique') }}
            <HelpTip
              :text="t('objectBuilder.refusesASaveWhen')"
              :label="t('objectBuilder.helpForUnique')"
            />
          </label>
          <input id="object-unique" class="form-check-input" v-model="editingField.unique" type="checkbox" :disabled="editingField.encrypted" />
        </div>
        <div v-if="canEncrypt || editingField.encrypted" class="field">
          <label for="object-encrypted">
            {{ t('common.encrypted') }}
            <HelpTip
              :text="t('objectBuilder.storesTheValueEncrypted')"
              :label="t('common.helpForEncrypted')"
            />
          </label>
          <input id="object-encrypted"
            class="form-check-input"
            type="checkbox"
            :checked="!!editingField.encrypted"
            :disabled="!editingField.encrypted && encryption?.configured === false"
            @change="setEncrypted(($event.target as HTMLInputElement).checked)"
          />
          <div v-if="!editingField.encrypted && encryption?.configured === false" class="help">
            {{ t('common.setEncryptionKey', { minimumKeyLength: encryption.minimumKeyLength }) }}
          </div>
        </div>
        <div class="field">
          <label for="object-help-text">
            {{ t('common.helpText') }}
            <HelpTip
              :text="t('objectBuilder.shownToUsersAs')"
              :label="t('objectBuilder.helpForHelpText')"
            />
          </label>
          <input id="object-help-text" class="form-control" v-model="editingField.helpText as string" />
        </div>
        <FieldInput
          v-if="hasDefault && (!isPicklist || editingField.picklistValues?.length)"
          :field="{ ...editingField, label: t('common.defaultValue'), required: false, helpText: t('objectBuilder.whatANewRecord') }"
          v-model="editingField.defaultValue"
        />
        <div v-if="editingField.type !== 'formula'" class="field">
          <label for="object-track-history">
            {{ t('objectBuilder.trackHistory') }}
            <HelpTip
              :text="t('objectBuilder.keepsEveryChangeTo')"
              :label="t('objectBuilder.helpForTrackHistory')"
            />
          </label>
          <input id="object-track-history"
            class="form-check-input"
            type="checkbox"
            :checked="editingField.trackHistory !== false"
            @change="editingField.trackHistory = ($event.target as HTMLInputElement).checked"
          />
        </div>
      </div>

      <div v-if="editingField.encrypted" class="alert alert-warning">
        <T k="objectBuilder.theyAreLeftOut"><template #bold><strong>{{ t('objectBuilder.encryptedFieldsCannotBe') }}</strong></template></T>
        <template v-if="editingIndex >= 0 && !originalEncrypted">
          {{ t('objectBuilder.savingTheObjectEncrypts') }}
        </template>
        {{ t('objectBuilder.keepACopyOf') }}
      </div>
      <div v-else-if="editingIndex >= 0 && originalEncrypted" class="alert alert-warning">
        {{ t('objectBuilder.savingTheObjectDecrypts') }}
      </div>

      <div v-if="editingField.type === 'reference'" class="grid cols-3">
        <div class="field">
          <label for="object-references">{{ t('objectBuilder.references') }}</label>
          <select id="object-references" class="form-select" v-model="editingField.referenceTo as string">
            <option v-for="o in setupObjects" :key="o.apiName" :value="o.apiName">{{ o.label }}</option>
          </select>
        </div>
        <div class="field">
          <label for="object-on-parent-delete">
            {{ t('objectBuilder.onParentDelete') }}
            <HelpTip
              :text="t('objectBuilder.whatHappensToThis')"
              :label="t('objectBuilder.helpForOnParent')"
            />
          </label>
          <select id="object-on-parent-delete" class="form-select" v-model="editingField.deleteConstraint as string">
            <option value="setNull">{{ t('objectBuilder.clearTheLookup') }}</option>
            <option value="cascade">{{ t('objectBuilder.deleteTheseRecords') }}</option>
            <option value="restrict">{{ t('objectBuilder.blockTheDelete') }}</option>
          </select>
        </div>
        <div class="field">
          <label for="object-relationship-name">{{ t('objectBuilder.relationshipName') }}</label>
          <input id="object-relationship-name" class="form-control" v-model="editingField.relationshipName as string" />
        </div>
      </div>

      <div v-if="editingField.type === 'formula'" class="field">
        <label for="object-formula">
          {{ t('fieldType.formula') }}
          <HelpTip
            :text="t('objectBuilder.calculatedWhenTheRecord')"
            :label="t('objectBuilder.helpForFormula')"
          />
        </label>
        <input id="object-formula" class="form-control" v-model="editingField.formula as string" :placeholder="t('objectBuilder.trimFirstnameLastname')" />
        <div class="btn-row" style="margin-top: 8px">
          <button class="btn btn-outline-secondary" type="button" @click="checkFormula">{{ t('objectBuilder.checkSyntax') }}</button>
          <span
            v-if="formulaCheck"
            class="help"
            :style="{ color: formulaCheck.valid ? 'var(--brand-dark)' : 'var(--danger)' }"
          >
            {{ formulaCheck.valid ? t('objectBuilder.expressionIsValid') : formulaCheck.error }}
          </span>
        </div>
        <div class="help">
          <T k="objectBuilder.fieldsOnThisRecord" :args="{ existingFieldNames: existingFieldNames.join(', ') }"><template #code><code>{{ lookupExample }}</code></template></T>
        </div>
      </div>

      <div v-if="editingField.type === 'rollup' && editingField.rollup">
        <RollupEditor v-model="editingField.rollup" :parent="schema" />
        <div v-if="savedRollup" class="btn-row">
          <button class="btn btn-outline-secondary" type="button" @click="recalculate">{{ t('objectBuilder.recalculate') }}</button>
          <span class="help">{{ t('objectBuilder.recountsThisFieldFor') }}</span>
        </div>
      </div>

      <div v-if="editingField.type === 'repeat'">
        <div class="section-title">{{ t('objectBuilder.fieldsInEachRow') }}</div>
        <p class="help">
          {{ t('objectBuilder.eachRowOfThis') }}
        </p>
        <div v-for="(column, index) in editingField.fields ?? []" :key="index" class="toolbar" style="flex-wrap: wrap">
          <input class="form-control" v-model="column.apiName" placeholder="apiName" :disabled="columnNames.has(column)" style="max-width: 150px" />
          <input class="form-control" v-model="column.label" :placeholder="t('common.label')" style="max-width: 180px" />
          <select class="form-select" v-model="column.type" style="max-width: 150px">
            <option v-for="type in columnTypes" :key="type" :value="type">{{ typeLabel(type) }}</option>
          </select>
          <input
            v-if="column.type === 'picklist' || column.type === 'multipicklist'"
            class="form-control"
            :value="columnChoices(column)"
            :placeholder="t('common.choicesSeparatedByCommas')"
            style="max-width: 240px"
            @change="setColumnChoices(column, ($event.target as HTMLInputElement).value)"
          />
          <label style="margin: 0"><input class="form-check-input" v-model="column.required" type="checkbox" /> {{ t('common.requiredLower') }}</label>
          <button class="btn btn-outline-secondary" @click="removeColumn(index)">{{ t('common.remove') }}</button>
        </div>
        <div class="toolbar">
          <button class="btn btn-outline-secondary" @click="addColumn">{{ t('objectBuilder.addField') }}</button>
          <label style="margin: 0">
            {{ t('common.atMost') }}
            <input class="form-control d-inline-block" v-model.number="editingField.maxRows" type="number" min="1" max="200" style="width: 90px" />
            {{ t('common.rows') }}
          </label>
        </div>
      </div>

      <div v-if="isPicklist">
        <div class="section-title">{{ t('objectBuilder.picklistValues') }}</div>
        <div v-for="(option, index) in editingField.picklistValues ?? []" :key="index" class="toolbar">
          <input class="form-control" v-model="option.value" :placeholder="t('objectBuilder.value')" style="max-width: 180px" />
          <input class="form-control" v-model="option.label" :placeholder="t('common.label')" style="max-width: 220px" />
          <!-- A relationship type names the value the other side takes. -->
          <input v-if="editingField.valueList === 'relationships'" class="form-control" v-model="option.reverse" :placeholder="t('objectBuilder.reverse')" style="max-width: 180px" />
          <label style="margin: 0"><input class="form-check-input" v-model="option.active" type="checkbox" /> {{ t('objectBuilder.active') }}</label>
          <!-- The order here is the order people choose from. -->
          <button class="btn btn-outline-secondary" type="button" :disabled="index === 0" :title="t('common.moveUp')" :aria-label="t('objectBuilder.moveValueUp', { name: option.label || option.value })" @click="movePicklistValue(index, -1)">↑</button>
          <button class="btn btn-outline-secondary" type="button" :disabled="index === (editingField.picklistValues?.length ?? 0) - 1" :title="t('common.moveDown')" :aria-label="t('objectBuilder.moveValueDown', { name: option.label || option.value })" @click="movePicklistValue(index, 1)">↓</button>
          <button class="btn btn-outline-secondary" @click="editingField.picklistValues!.splice(index, 1)">{{ t('common.remove') }}</button>
        </div>
        <button class="btn btn-outline-secondary" @click="addPicklistValue">{{ t('objectBuilder.addValue') }}</button>
      </div>

      <div class="btn-row" style="margin-top: 14px">
        <button class="btn btn-primary" :disabled="!editingField.apiName || !editingField.label" @click="applyField">
          {{ t('common.apply') }}
        </button>
        <button class="btn btn-outline-secondary" @click="editingField = null">{{ t('common.cancel') }}</button>
        <span class="muted">{{ t('common.applyingEditsTheDraft') }}</span>
      </div>
    </div></div>
    </div>
    </div>

    <div id="validation-rules" class="card"><div class="card-body">
      <div class="section-title">{{ t('objectBuilder.validationRules') }}</div>
      <div class="table-wrap">
        <table v-if="schema.validationRules.length" class="table table-hover align-middle">
          <thead>
            <tr><th>{{ t('common.rule') }}</th><th>{{ t('objectBuilder.condition') }}</th><th>{{ t('common.message') }}</th><th>{{ t('common.active') }}</th><th>{{ t('common.actions') }}</th></tr>
          </thead>
          <tbody>
            <tr v-for="(rule, index) in schema.validationRules" :key="rule.apiName">
              <td>{{ rule.label }}</td>
              <td><code>{{ rule.condition }}</code></td>
              <td>{{ rule.errorMessage }}</td>
              <td>{{ rule.active ? t('common.yes') : t('common.no') }}</td>
              <td class="right">
                <span v-if="lockedRule(rule)" class="muted small">{{ t('objectBuilder.partOf', { name: owner!.name }) }}</span>
                <div v-else class="btn-row" style="justify-content: flex-end">
                  <button class="btn btn-outline-secondary" @click="editRule(index)">{{ t('common.edit') }}</button>
                  <button class="btn btn-outline-danger" @click="schema.validationRules.splice(index, 1)">{{ t('common.remove') }}</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
        <div v-else class="empty">{{ t('objectBuilder.noValidationRules') }}</div>
      </div>
      <div class="btn-row" style="margin-top: 12px"><button class="btn btn-outline-secondary" @click="newRule">{{ t('objectBuilder.addRule') }}</button></div>
    </div></div>

    <div v-if="editingRule" class="card"><div class="card-body">
      <div class="section-title">{{ ruleIndex >= 0 ? t('objectBuilder.editRule') : t('objectBuilder.newRule') }}</div>
      <div class="grid cols-2">
        <div class="field">
          <label for="object-api-name-2">{{ t('common.apiName') }}</label>
          <input id="object-api-name-2" class="form-control" v-model="editingRule.apiName" />
        </div>
        <div class="field">
          <label for="object-label-3">{{ t('common.label') }}</label>
          <input id="object-label-3" class="form-control" v-model="editingRule.label" @input="ruleLabelTouched = true" />
        </div>
      </div>
      <div class="field">
        <label for="object-condition-the-save-is-blocked-when-this-is-true">
          {{ t('objectBuilder.conditionTheSaveIs') }}
          <HelpTip
            :text="t('objectBuilder.describeTheProblemNot')"
            :label="t('objectBuilder.helpForCondition')"
          />
        </label>
        <input id="object-condition-the-save-is-blocked-when-this-is-true" class="form-control" v-model="editingRule.condition" placeholder="amount <= 0" />
        <div v-if="ruleCheck" class="help" :style="{ color: ruleCheck.valid ? 'var(--brand-dark)' : 'var(--danger)' }">
          {{ ruleCheck.valid ? t('objectBuilder.expressionIsValid') : ruleCheck.error }}
        </div>
      </div>
      <div class="grid cols-2">
        <div class="field">
          <label for="object-error-message">{{ t('objectBuilder.errorMessage') }}</label>
          <input id="object-error-message" class="form-control" v-model="editingRule.errorMessage" />
        </div>
        <div class="field">
          <label for="object-show-error-on-field">
            {{ t('objectBuilder.showErrorOnField') }}
            <HelpTip
              :text="t('objectBuilder.attachesTheMessageTo')"
              :label="t('objectBuilder.helpForShowError')"
            />
          </label>
          <select id="object-show-error-on-field" class="form-select" v-model="editingRule.errorField as string">
            <option :value="null">{{ t('objectBuilder.wholeRecord') }}</option>
            <option v-for="field in schema.fields" :key="field.apiName" :value="field.apiName">{{ field.label }}</option>
          </select>
        </div>
      </div>
      <div class="field">
        <label for="object-active">{{ t('common.active') }}</label>
        <input id="object-active" class="form-check-input" v-model="editingRule.active" type="checkbox" />
      </div>
      <div class="btn-row">
        <button class="btn btn-outline-secondary" @click="checkCondition">{{ t('objectBuilder.checkSyntax') }}</button>
        <button class="btn btn-primary" :disabled="!editingRule.apiName || !editingRule.condition" @click="applyRule">{{ t('common.apply') }}</button>
        <button class="btn btn-outline-secondary" @click="editingRule = null">{{ t('common.cancel') }}</button>
      </div>
    </div></div>

    <AccessRulesEditor v-model="schema.accessRules!" :schema="schema" />
    <SaveBar :label="t('objectBuilder.saveObject')" :done="notice" @save="save" />
  </template>
</template>
