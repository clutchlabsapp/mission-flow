<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../../api'
import { useSetupObjects } from '../../setupObjects'
import FieldPicker, { type FieldOption } from '../../components/FieldPicker.vue'
import HelpTip from '../../components/HelpTip.vue'
import { useUnsavedGuard } from '../../unsaved'
import type { LayoutDef, ObjectSchema, RelatedList } from '../../types'

const { objects: setupObjects } = useSetupObjects()

const route = useRoute()
const schema = ref<ObjectSchema | null>(null)
const layout = ref<LayoutDef | null>(null)
const error = ref('')
const notice = ref('')
/** Child objects' schemas, for each related list's lookup and column choices. */
const childSchemas = reactive<Record<string, ObjectSchema>>({})
const { markSaved } = useUnsavedGuard(() => layout.value)

async function load() {
  const object = route.params.object as string
  schema.value = await api.get<ObjectSchema>(`/admin/objects/${object}`)
  layout.value = await api.get<LayoutDef>(`/admin/layouts/${object}`)
  await Promise.all(layout.value.relatedLists.map((list) => loadChild(list.childObject)))
  markSaved()
}

async function loadChild(apiName: string) {
  if (!apiName || childSchemas[apiName]) return
  childSchemas[apiName] = await api.get<ObjectSchema>(`/admin/objects/${apiName}`)
}

/** Lookups on the child that point back at this object. */
function backLookups(childObject: string) {
  return (childSchemas[childObject]?.fields ?? [])
    .filter((f) => f.type === 'reference' && f.referenceTo === route.params.object)
}

/** True when another related list already shows this child through this
 *  lookup, so a second one would show the same records. */
function takenElsewhere(list: RelatedList, viaField: string) {
  return layout.value!.relatedLists.some((other) => other !== list && other.childObject === list.childObject && other.viaField === viaField)
}

/** True when an earlier related list already shows the same records. */
function repeatsEarlier(index: number) {
  const list = layout.value!.relatedLists[index]
  return !!list.viaField && layout.value!.relatedLists.slice(0, index).some((other) => other.childObject === list.childObject && other.viaField === list.viaField)
}

function childColumns(childObject: string): FieldOption[] {
  return (childSchemas[childObject]?.fields ?? []).map((f) => ({ value: f.apiName, label: f.label }))
}

async function changeChild(list: RelatedList, childObject: string) {
  list.childObject = childObject
  await loadChild(childObject)
  const child = childSchemas[childObject]
  const lookups = backLookups(childObject)
  list.viaField = (lookups.find((f) => !takenElsewhere(list, f.apiName)) ?? lookups[0])?.apiName ?? ''
  list.columns = child ? [child.nameField] : []
  if (!list.label || list.label === 'Related') {
    list.label = setupObjects.value.find((o) => o.apiName === childObject)?.labelPlural ?? list.label
  }
}

async function save() {
  error.value = ''
  notice.value = ''
  try {
    layout.value = await api.put<LayoutDef>(`/admin/layouts/${route.params.object}`, layout.value)
    markSaved()
    notice.value = 'Layout saved.'
  } catch (e) {
    error.value = (e as Error).message
  }
}

function unplacedFields() {
  const placed = new Set(layout.value!.sections.flatMap((s) => s.fields.map((f) => f.fieldApiName)))
  return schema.value!.fields.filter((f) => !placed.has(f.apiName))
}

function addSection() {
  layout.value!.sections.push({ label: 'New Section', columns: 2, collapsed: false, fields: [] })
}

function addField(sectionIndex: number, apiName: string) {
  if (!apiName) return
  layout.value!.sections[sectionIndex].fields.push({ fieldApiName: apiName, readOnly: false, required: false })
}

function move(sectionIndex: number, fieldIndex: number, delta: number) {
  const fields = layout.value!.sections[sectionIndex].fields
  const target = fieldIndex + delta
  if (target < 0 || target >= fields.length) return
  const [item] = fields.splice(fieldIndex, 1)
  fields.splice(target, 0, item)
}

function addRelatedList() {
  layout.value!.relatedLists.push({ label: '', childObject: '', viaField: '', columns: [], rowLimit: 10 })
}

function fieldLabel(apiName: string) {
  return schema.value?.fields.find((f) => f.apiName === apiName)?.label ?? apiName
}

watch(() => route.params.object, load, { immediate: true })
</script>

<template>
  <template v-if="schema && layout">
    <div class="page-header">
      <div>
        <div class="sub">Layout</div>
        <h1>{{ schema.label }} page layout</h1>
      </div>
      <div class="btn-row">
        <router-link class="btn btn-outline-secondary" :to="`/admin/objects/${schema.apiName}`">Back to object</router-link>
        <button class="btn btn-primary" @click="save">Save layout</button>
      </div>
    </div>

    <div v-if="error" class="alert alert-danger">{{ error }}</div>
    <div v-if="notice" class="alert alert-primary">{{ notice }}</div>

    <div v-for="(section, sectionIndex) in layout.sections" :key="sectionIndex" class="card"><div class="card-body">
      <div class="toolbar">
        <input class="form-control" v-model="section.label" aria-label="Section title" style="max-width: 260px" />
        <select class="form-select" v-model.number="section.columns" aria-label="Columns in the section" style="max-width: 130px">
          <option :value="1">1 column</option>
          <option :value="2">2 columns</option>
          <option :value="3">3 columns</option>
        </select>
        <div class="spacer"></div>
        <button class="btn btn-outline-danger" @click="layout.sections.splice(sectionIndex, 1)">Remove section</button>
      </div>
      <div class="table-wrap">
        <table class="table table-hover align-middle">
          <tbody>
            <tr v-for="(field, fieldIndex) in section.fields" :key="field.fieldApiName">
              <td>{{ fieldLabel(field.fieldApiName) }} <span class="muted">({{ field.fieldApiName }})</span></td>
              <td style="width: 130px">
                <label style="margin: 0"><input class="form-check-input" v-model="field.readOnly" type="checkbox" /> read only</label>
              </td>
              <td style="width: 130px">
                <label style="margin: 0"><input class="form-check-input" v-model="field.required" type="checkbox" /> required</label>
              </td>
              <td class="right" style="width: 160px">
                <div class="btn-row" style="justify-content: flex-end">
                  <button class="btn btn-outline-secondary" @click="move(sectionIndex, fieldIndex, -1)">↑</button>
                  <button class="btn btn-outline-secondary" @click="move(sectionIndex, fieldIndex, 1)">↓</button>
                  <button class="btn btn-outline-danger" @click="section.fields.splice(fieldIndex, 1)">×</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div class="btn-row" style="margin-top: 10px">
        <select class="form-select" style="max-width: 240px" aria-label="Field to add" @change="addField(sectionIndex, ($event.target as HTMLSelectElement).value); ($event.target as HTMLSelectElement).value = ''">
          <option value="">Add field…</option>
          <option v-for="field in unplacedFields()" :key="field.apiName" :value="field.apiName">{{ field.label }}</option>
        </select>
      </div>
    </div></div>

    <div class="btn-row" style="margin-bottom: 20px"><button class="btn btn-outline-secondary" @click="addSection">Add section</button></div>

    <div class="card"><div class="card-body">
      <div class="section-title">List columns</div>
      <p class="muted" style="margin: 0">
        Columns on the list screen belong to a view now, not to the layout.
        <router-link :to="`/o/${route.params.object}`">Open {{ schema.labelPlural }}</router-link>
        and edit the view it opens on.
      </p>
    </div></div>

    <div class="card"><div class="card-body">
      <div class="section-title">
        Related lists
        <HelpTip
          text="Child records shown at the bottom of this object's page. Name the child object and the lookup field on it that points back here — Person's Transactions list uses `transaction` via `person`. Each list gets a **New** button that fills that lookup in. [Page layouts](https://github.com/clutchlabsapp/mission-flow/blob/main/docs/admin/layouts.md)"
          label="Help for Related lists"
        />
      </div>
      <div v-for="(list, index) in layout.relatedLists" :key="index" class="related-list-editor">
        <div class="toolbar">
          <input class="form-control" v-model="list.label" placeholder="Label" aria-label="List label" style="max-width: 200px" />
          <select
            class="form-select"
            aria-label="Child object"
            :value="list.childObject"
            style="max-width: 190px"
            @change="changeChild(list, ($event.target as HTMLSelectElement).value)"
          >
            <option value="" disabled>Child object…</option>
            <option v-for="o in setupObjects" :key="o.apiName" :value="o.apiName">{{ o.labelPlural }}</option>
          </select>
          <span class="muted">via</span>
          <select class="form-select" v-model="list.viaField" aria-label="Lookup on the child" style="max-width: 200px" :disabled="!list.childObject">
            <option value="" disabled>Lookup on the child…</option>
            <option
              v-for="field in backLookups(list.childObject)"
              :key="field.apiName"
              :value="field.apiName"
              :disabled="field.apiName !== list.viaField && takenElsewhere(list, field.apiName)"
            >
              {{ field.label }}{{ field.apiName !== list.viaField && takenElsewhere(list, field.apiName) ? ' (already listed)' : '' }}
            </option>
          </select>
          <div class="spacer"></div>
          <button class="btn btn-outline-danger" @click="layout.relatedLists.splice(index, 1)">Remove</button>
        </div>
        <div v-if="list.childObject && !backLookups(list.childObject).length" class="help" style="color: var(--danger)">
          No lookup on this object points back at {{ schema.label }}.
        </div>
        <div v-else-if="repeatsEarlier(index)" class="help" style="color: var(--danger)">
          This page already has a list of these records. Remove this one, or pick another lookup.
        </div>
        <FieldPicker
          v-model="list.columns"
          :options="childColumns(list.childObject)"
          placeholder="Search columns to add…"
        />
      </div>
      <button class="btn btn-outline-secondary" @click="addRelatedList">Add related list</button>
    </div></div>
  </template>
</template>
