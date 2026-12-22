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
import { ENCRYPTABLE, type FieldDef, type FieldType, type ObjectSchema, type ValidationRule } from '../../types'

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

async function load() {
  error.value = ''
  schema.value = await api.get<ObjectSchema>(`/admin/objects/${route.params.object}`)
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
  if (wanted === null) return
  const already = editingField.value && editingIndex.value === wanted && wanted >= 0
  if (!already) {
    // The link stays on this page, so nothing asked before it came; a
    // field half edited here is asked about before it is replaced.
    if (fieldChanged() && !window.confirm('Discard your changes to the field you are editing?')) return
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

async function save() {
  error.value = ''
  notice.value = ''
  try {
    schema.value = await api.put<ObjectSchema>(`/admin/objects/${route.params.object}`, schema.value)
    saved.value = JSON.parse(JSON.stringify(schema.value))
    markSaved()
    notice.value = 'Saved. The change is live immediately.'
  } catch (e) {
    error.value = (e as Error).message
  }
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
    notice.value = `Recounting ${field.label} for every record in the background. Setup › Overview shows when it is done.`
  } catch (e) {
    error.value = (e as Error).message
  }
}

function applyField() {
  if (!editingField.value || !schema.value) return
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

function removeField(index: number) {
  if (!confirm('Remove this field? Stored values stay in the database but stop being shown.')) return
  schema.value!.fields.splice(index, 1)
}

function addPicklistValue() {
  const field = editingField.value!
  field.picklistValues = [...(field.picklistValues ?? []), { value: '', label: '', active: true }]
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
        <div class="sub">Object Manager</div>
        <h1>{{ schema.labelPlural }}</h1>
        <div class="sub">{{ schema.apiName }}</div>
      </div>
      <div class="btn-row">
        <router-link class="btn btn-outline-secondary" :to="`/admin/objects/${schema.apiName}/layout`">Edit layout</router-link>
        <button class="btn btn-primary" @click="save">Save object</button>
      </div>
    </div>

    <div v-if="error" class="alert alert-danger">{{ error }}</div>
    <div v-if="notice" class="alert alert-primary">{{ notice }}</div>

    <div class="card"><div class="card-body">
      <div class="section-title">Properties</div>
      <div class="grid cols-3">
        <div class="field">
          <label for="object-label">Label</label>
          <input id="object-label" class="form-control" v-model="schema.label" />
        </div>
        <div class="field">
          <label for="object-plural-label">Plural label</label>
          <input id="object-plural-label" class="form-control" v-model="schema.labelPlural" />
        </div>
        <div class="field">
          <label for="object-name-field">
            Name field
            <HelpTip
              text="The field that titles a record everywhere it appears: list views, lookups, related lists and page headers. It can be a text, formula or auto-number field, but not a multi-select picklist."
              label="Help for Name field"
            />
          </label>
          <select id="object-name-field" class="form-select" v-model="schema.nameField">
            <option v-for="field in schema.fields" :key="field.apiName" :value="field.apiName">{{ field.label }}</option>
          </select>
        </div>
        <div class="field">
          <label for="object-sharing-model">
            Sharing model
            <HelpTip
              text="Who can see and edit records **someone else owns**. Private means only the owner; public read lets everyone look; public read/write lets everyone edit. Deleting is stricter everywhere: owners only, unless a profile grants Modify All. [Permissions](https://github.com/clutchlabsapp/mission-flow/blob/main/docs/admin/permissions.md)"
              label="Help for Sharing model"
            />
          </label>
          <select id="object-sharing-model" class="form-select" v-model="schema.sharingModel">
            <option value="private">Private (owner only)</option>
            <option value="publicRead">Public read</option>
            <option value="publicReadWrite">Public read/write</option>
          </select>
        </div>
        <div class="field">
          <label for="object-show-in-navigation">
            Show in navigation
            <HelpTip
              text="Turn this off for junction objects like Membership, which people reach through a related list rather than the left nav. Hidden objects still work everywhere else."
              label="Help for Show in navigation"
            />
          </label>
          <input id="object-show-in-navigation" class="form-check-input" v-model="schema.showInNavigation" type="checkbox" />
        </div>
        <div class="field">
          <label for="object-navigation-order">
            Navigation order
            <HelpTip
              text="Lower numbers sort first in the left nav. Leave it blank to sort last, alphabetically."
              label="Help for Navigation order"
            />
          </label>
          <input id="object-navigation-order" class="form-control" v-model.number="schema.displayOrder as number" type="number" min="1" />
        </div>
        <div class="field span-all">
          <label for="object-description">Description</label>
          <input id="object-description" class="form-control" v-model="schema.description as string" />
        </div>
      </div>
    </div></div>

    <div class="card"><div class="card-body">
      <div class="section-title">Fields</div>
      <div class="table-wrap">
        <table class="table table-hover align-middle">
          <thead>
            <tr><th>Label</th><th>API name</th><th>Type</th><th>Required</th><th>Indexed</th><th>Actions</th></tr>
          </thead>
          <tbody>
            <tr v-for="(field, index) in schema.fields" :key="field.apiName">
              <td>
                {{ field.label }}
                <span v-if="field.encrypted" class="badge rounded-pill bg-body-secondary text-body-secondary" title="Encrypted: cannot be searched or filtered on">encrypted</span>
              </td>
              <td class="muted">{{ field.apiName }}</td>
              <td>
                {{ field.type }}
                <span v-if="field.referenceTo" class="badge rounded-pill bg-body-secondary text-body-secondary">→ {{ field.referenceTo }}</span>
                <span v-if="field.rollup" class="badge rounded-pill bg-body-secondary text-body-secondary">{{ field.rollup.function }} of {{ field.rollup.object }}</span>
              </td>
              <td>{{ field.required ? 'Yes' : '' }}</td>
              <td>
                <span v-if="field.indexed || field.unique || field.type === 'reference' || field.type === 'autoNumber'">
                  Yes
                </span>
              </td>
              <td class="right">
                <div class="btn-row" style="justify-content: flex-end">
                  <button class="btn btn-outline-secondary" @click="editField(index)">Edit</button>
                  <button class="btn btn-outline-danger" @click="removeField(index)">Remove</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div class="btn-row" style="margin-top: 12px"><button class="btn btn-outline-secondary" @click="newField">Add field</button></div>
    </div></div>

    <div v-if="editingField" id="field-editor" class="card"><div class="card-body">
      <div class="section-title">{{ editingIndex >= 0 ? 'Edit field' : 'New field' }}</div>
      <div class="grid cols-3">
        <div class="field">
          <label for="object-api-name">API name</label>
          <input id="object-api-name" class="form-control" v-model="editingField.apiName" :disabled="editingIndex >= 0" />
        </div>
        <div class="field">
          <label for="object-label-2">Label</label>
          <input id="object-label-2" class="form-control" v-model="editingField.label" @input="fieldLabelTouched = true" />
        </div>
        <div class="field">
          <label for="object-type">
            Type
            <HelpTip
              text="A field's type is **permanent** once the field is saved, because stored values were written under its rules. To change type, add a new field and move the data. [Field types](https://github.com/clutchlabsapp/mission-flow/blob/main/docs/admin/fields.md)"
              label="Help for Type"
            />
          </label>
          <select id="object-type" class="form-select" v-model="editingField.type" :disabled="editingIndex >= 0">
            <option v-for="type in fieldTypes" :key="type" :value="type">{{ type }}</option>
          </select>
        </div>
      </div>
      <div class="grid cols-3">
        <div v-if="editingField.type !== 'rollup'" class="field">
          <label for="object-required">Required</label>
          <input id="object-required" class="form-check-input" v-model="editingField.required" type="checkbox" />
        </div>
        <div v-if="editingField.type !== 'repeat'" class="field">
          <label for="object-indexed">
            Indexed
            <HelpTip
              :text="`Gives this field its own database index, so filtering and sorting on it stops scanning every record of the object. Costs a little on every write. Lookups, unique fields and auto-numbers are always indexed. [Indexing](${'https://github.com/clutchlabsapp/mission-flow/blob/main/docs'}/admin/fields.md)`"
              label="Help for Indexed"
            />
          </label>
          <input id="object-indexed"
            class="form-check-input"
            v-model="editingField.indexed"
            type="checkbox"
            :disabled="indexedImplicitly || editingField.encrypted"
            :checked="editingField.indexed || indexedImplicitly"
          />
          <div v-if="indexedImplicitly" class="help">Always indexed for this field type</div>
        </div>
        <div v-if="editingField.type !== 'repeat' && editingField.type !== 'rollup'" class="field">
          <label for="object-unique">
            Unique
            <HelpTip
              text="Refuses a save when another record already holds the same value. Blank values are always allowed, and formula fields cannot be unique."
              label="Help for Unique"
            />
          </label>
          <input id="object-unique" class="form-check-input" v-model="editingField.unique" type="checkbox" :disabled="editingField.encrypted" />
        </div>
        <div v-if="canEncrypt || editingField.encrypted" class="field">
          <label for="object-encrypted">
            Encrypted
            <HelpTip
              text="Stores the value encrypted with the server's ENCRYPTION_KEY — in the record, its history and the event feed — so a copy of the database alone does not reveal it. People who can see the field read and edit it as usual. **It cannot be searched, filtered, sorted, grouped, totalled, indexed or kept unique.** [Encrypted fields](https://github.com/clutchlabsapp/mission-flow/blob/main/docs/admin/fields.md#encrypted-fields)"
              label="Help for Encrypted"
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
            Set ENCRYPTION_KEY on the server (at least {{ encryption.minimumKeyLength }} characters) and restart to use this.
          </div>
        </div>
        <div class="field">
          <label for="object-help-text">
            Help text
            <HelpTip
              text="Shown to users as a **?** tooltip beside this field, on both the edit form and the detail page. Links are supported: write them as `[label](https://example.org)`."
              label="Help for Help text"
            />
          </label>
          <input id="object-help-text" class="form-control" v-model="editingField.helpText as string" />
        </div>
        <FieldInput
          v-if="hasDefault && (!isPicklist || editingField.picklistValues?.length)"
          :field="{ ...editingField, label: 'Default value', required: false, helpText: 'What a new record starts with in this field, until someone changes it. Records already saved keep their values.' }"
          v-model="editingField.defaultValue"
        />
        <div v-if="editingField.type !== 'formula'" class="field">
          <label for="object-track-history">
            Track history
            <HelpTip
              text="Keeps every change to this field — old value, new value, who and when — on the record's History list, permanently. On by default: untracked history cannot be recovered later. Turn it off for fields that change constantly and nobody audits."
              label="Help for Track history"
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
        <strong>Encrypted fields cannot be searched or filtered on.</strong>
        They are left out of search, view filters, sorting, grouping and totals.
        <template v-if="editingIndex >= 0 && !originalEncrypted">
          Saving the object encrypts the values already stored.
        </template>
        Keep a copy of ENCRYPTION_KEY: without it these values cannot be read.
      </div>
      <div v-else-if="editingIndex >= 0 && originalEncrypted" class="alert alert-warning">
        Saving the object decrypts this field's stored values, so they become searchable and filterable again.
      </div>

      <div v-if="editingField.type === 'reference'" class="grid cols-3">
        <div class="field">
          <label for="object-references">References</label>
          <select id="object-references" class="form-select" v-model="editingField.referenceTo as string">
            <option v-for="o in setupObjects" :key="o.apiName" :value="o.apiName">{{ o.label }}</option>
          </select>
        </div>
        <div class="field">
          <label for="object-on-parent-delete">
            On parent delete
            <HelpTip
              text="What happens to **this** record when the record it points at is deleted. Clear the lookup keeps this record; delete these records suits junctions like Membership; block the delete protects history like Transactions. [Relationships](https://github.com/clutchlabsapp/mission-flow/blob/main/docs/admin/relationships.md)"
              label="Help for On parent delete"
            />
          </label>
          <select id="object-on-parent-delete" class="form-select" v-model="editingField.deleteConstraint as string">
            <option value="setNull">Clear the lookup</option>
            <option value="cascade">Delete these records</option>
            <option value="restrict">Block the delete</option>
          </select>
        </div>
        <div class="field">
          <label for="object-relationship-name">Relationship name</label>
          <input id="object-relationship-name" class="form-control" v-model="editingField.relationshipName as string" />
        </div>
      </div>

      <div v-if="editingField.type === 'formula'" class="field">
        <label for="object-formula">
          Formula
          <HelpTip
            text="Calculated when the record is read, never stored. It can use any field on this record, and read through lookups with a dot: `primaryGroup.name`. Formula fields cannot be required, unique, or sorted in list views. [Every function, with examples](https://github.com/clutchlabsapp/mission-flow/blob/main/docs/admin/formulas.md#functions)"
            label="Help for Formula"
          />
        </label>
        <input id="object-formula" class="form-control" v-model="editingField.formula as string" placeholder='TRIM(firstName & " " & lastName)' />
        <div class="btn-row" style="margin-top: 8px">
          <button class="btn btn-outline-secondary" type="button" @click="checkFormula">Check syntax</button>
          <span
            v-if="formulaCheck"
            class="help"
            :style="{ color: formulaCheck.valid ? 'var(--brand-dark)' : 'var(--danger)' }"
          >
            {{ formulaCheck.valid ? 'Expression is valid' : formulaCheck.error }}
          </span>
        </div>
        <div class="help">
          Fields on this record: {{ existingFieldNames.join(', ') }}.
          Read through a lookup with a dot, e.g. <code>{{ lookupExample }}</code>.
        </div>
      </div>

      <div v-if="editingField.type === 'rollup' && editingField.rollup">
        <RollupEditor v-model="editingField.rollup" :parent="schema" />
        <div v-if="savedRollup" class="btn-row">
          <button class="btn btn-outline-secondary" type="button" @click="recalculate">Recalculate</button>
          <span class="help">Recounts this field for every record, in case a value looks wrong.</span>
        </div>
      </div>

      <div v-if="editingField.type === 'repeat'">
        <div class="section-title">Fields in each row</div>
        <p class="help">
          Each row of this section holds one value for each of these fields — for example a name and an age for
          each child. Rows are kept inside the record, so they cannot be filtered, sorted or totalled.
        </p>
        <div v-for="(column, index) in editingField.fields ?? []" :key="index" class="toolbar" style="flex-wrap: wrap">
          <input class="form-control" v-model="column.apiName" placeholder="apiName" style="max-width: 150px" />
          <input class="form-control" v-model="column.label" placeholder="Label" style="max-width: 180px" />
          <select class="form-select" v-model="column.type" style="max-width: 150px">
            <option v-for="type in columnTypes" :key="type" :value="type">{{ type }}</option>
          </select>
          <input
            v-if="column.type === 'picklist' || column.type === 'multipicklist'"
            class="form-control"
            :value="columnChoices(column)"
            placeholder="Choices, separated by commas"
            style="max-width: 240px"
            @change="setColumnChoices(column, ($event.target as HTMLInputElement).value)"
          />
          <label style="margin: 0"><input class="form-check-input" v-model="column.required" type="checkbox" /> required</label>
          <button class="btn btn-outline-secondary" @click="editingField.fields!.splice(index, 1)">Remove</button>
        </div>
        <div class="toolbar">
          <button class="btn btn-outline-secondary" @click="addColumn">Add field</button>
          <label style="margin: 0">
            At most
            <input class="form-control d-inline-block" v-model.number="editingField.maxRows" type="number" min="1" max="200" style="width: 90px" />
            rows
          </label>
        </div>
      </div>

      <div v-if="isPicklist">
        <div class="section-title">Picklist values</div>
        <div v-for="(option, index) in editingField.picklistValues ?? []" :key="index" class="toolbar">
          <input class="form-control" v-model="option.value" placeholder="value" style="max-width: 180px" />
          <input class="form-control" v-model="option.label" placeholder="Label" style="max-width: 220px" />
          <label style="margin: 0"><input class="form-check-input" v-model="option.active" type="checkbox" /> active</label>
          <button class="btn btn-outline-secondary" @click="editingField.picklistValues!.splice(index, 1)">Remove</button>
        </div>
        <button class="btn btn-outline-secondary" @click="addPicklistValue">Add value</button>
      </div>

      <div class="btn-row" style="margin-top: 14px">
        <button class="btn btn-primary" :disabled="!editingField.apiName || !editingField.label" @click="applyField">
          Apply
        </button>
        <button class="btn btn-outline-secondary" @click="editingField = null">Cancel</button>
        <span class="muted">Applying edits the draft; press Save object to persist.</span>
      </div>
    </div></div>

    <div id="validation-rules" class="card"><div class="card-body">
      <div class="section-title">Validation rules</div>
      <div class="table-wrap">
        <table v-if="schema.validationRules.length" class="table table-hover align-middle">
          <thead>
            <tr><th>Rule</th><th>Condition</th><th>Message</th><th>Active</th><th>Actions</th></tr>
          </thead>
          <tbody>
            <tr v-for="(rule, index) in schema.validationRules" :key="rule.apiName">
              <td>{{ rule.label }}</td>
              <td><code>{{ rule.condition }}</code></td>
              <td>{{ rule.errorMessage }}</td>
              <td>{{ rule.active ? 'Yes' : 'No' }}</td>
              <td class="right">
                <div class="btn-row" style="justify-content: flex-end">
                  <button class="btn btn-outline-secondary" @click="editRule(index)">Edit</button>
                  <button class="btn btn-outline-danger" @click="schema.validationRules.splice(index, 1)">Remove</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
        <div v-else class="empty">No validation rules.</div>
      </div>
      <div class="btn-row" style="margin-top: 12px"><button class="btn btn-outline-secondary" @click="newRule">Add rule</button></div>
    </div></div>

    <div v-if="editingRule" class="card"><div class="card-body">
      <div class="section-title">{{ ruleIndex >= 0 ? 'Edit rule' : 'New rule' }}</div>
      <div class="grid cols-2">
        <div class="field">
          <label for="object-api-name-2">API name</label>
          <input id="object-api-name-2" class="form-control" v-model="editingRule.apiName" />
        </div>
        <div class="field">
          <label for="object-label-3">Label</label>
          <input id="object-label-3" class="form-control" v-model="editingRule.label" @input="ruleLabelTouched = true" />
        </div>
      </div>
      <div class="field">
        <label for="object-condition-the-save-is-blocked-when-this-is-true">
          Condition — the save is blocked when this is true
          <HelpTip
            text="Describe the **problem**, not the valid state: `amount &lt;= 0` blocks zero and negative amounts. Guard against blanks, since `ISBLANK` treats null and empty text alike. A rule can read through lookups, `initiative.status`, whoever is saving. Use Check syntax before saving. [Validation rules](https://github.com/clutchlabsapp/mission-flow/blob/main/docs/admin/validation-rules.md)"
            label="Help for Condition"
          />
        </label>
        <input id="object-condition-the-save-is-blocked-when-this-is-true" class="form-control" v-model="editingRule.condition" placeholder='amount <= 0' />
        <div v-if="ruleCheck" class="help" :style="{ color: ruleCheck.valid ? 'var(--brand-dark)' : 'var(--danger)' }">
          {{ ruleCheck.valid ? 'Expression is valid' : ruleCheck.error }}
        </div>
      </div>
      <div class="grid cols-2">
        <div class="field">
          <label for="object-error-message">Error message</label>
          <input id="object-error-message" class="form-control" v-model="editingRule.errorMessage" />
        </div>
        <div class="field">
          <label for="object-show-error-on-field">
            Show error on field
            <HelpTip
              text="Attaches the message to one field so the form highlights it. Leave it on Whole record for a rule that spans several fields."
              label="Help for Show error on field"
            />
          </label>
          <select id="object-show-error-on-field" class="form-select" v-model="editingRule.errorField as string">
            <option :value="null">Whole record</option>
            <option v-for="field in schema.fields" :key="field.apiName" :value="field.apiName">{{ field.label }}</option>
          </select>
        </div>
      </div>
      <div class="field">
        <label for="object-active">Active</label>
        <input id="object-active" class="form-check-input" v-model="editingRule.active" type="checkbox" />
      </div>
      <div class="btn-row">
        <button class="btn btn-outline-secondary" @click="checkCondition">Check syntax</button>
        <button class="btn btn-primary" :disabled="!editingRule.apiName || !editingRule.condition" @click="applyRule">Apply</button>
        <button class="btn btn-outline-secondary" @click="editingRule = null">Cancel</button>
      </div>
    </div></div>

    <AccessRulesEditor v-model="schema.accessRules!" :schema="schema" />
  </template>
</template>
