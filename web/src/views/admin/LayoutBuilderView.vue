<script setup lang="ts">
import { attempt } from '../../attempt'
import { reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../../api'
import { useSetupObjects } from '../../setupObjects'
import FieldPicker, { type FieldOption } from '../../components/FieldPicker.vue'
import HelpTip from '../../components/HelpTip.vue'
import { moved } from '../../nav'
import { useUnsavedGuard } from '../../unsaved'
import type { LayoutDef, ObjectSchema, RelatedList } from '../../types'
import T from '../../components/T.vue'
import { t } from '../../i18n'
import SaveBar from '../../components/SaveBar.vue'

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
  if (!list.label || list.label === 'Related') { // not words: the name saved with it
    list.label = setupObjects.value.find((o) => o.apiName === childObject)?.labelPlural ?? list.label
  }
}

async function save() {
  error.value = ''
  notice.value = ''
  await attempt(error, async () => {
    layout.value = await api.put<LayoutDef>(`/admin/layouts/${route.params.object}`, layout.value)
    markSaved()
    notice.value = t('layoutBuilder.layoutSaved')
  })
}

function unplacedFields() {
  const placed = new Set(layout.value!.sections.flatMap((s) => s.fields.map((f) => f.fieldApiName)))
  return schema.value!.fields.filter((f) => !placed.has(f.apiName))
}

function addSection() {
  layout.value!.sections.push({ label: t('layoutBuilder.newSection'), columns: 2, collapsed: false, fields: [] })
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

/** Moves a whole section, fields and all, up or down the page. */
function moveSection(sectionIndex: number, by: number) {
  layout.value!.sections = moved(layout.value!.sections, sectionIndex, sectionIndex + by)
}

/** Moves a related list up or down the bottom of the detail page. */
function moveRelatedList(index: number, by: number) {
  layout.value!.relatedLists = moved(layout.value!.relatedLists, index, index + by)
}

/** What a related list is called in its buttons' names, before it has a label. */
function listName(list: RelatedList) {
  return list.label || setupObjects.value.find((o) => o.apiName === list.childObject)?.labelPlural || ''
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
        <div class="sub">{{ t('common.layout') }}</div>
        <h1>{{ t('common.pageLayout', { label: schema.label }) }}</h1>
      </div>
      <div class="btn-row">
        <router-link class="btn btn-outline-secondary" :to="`/admin/objects/${schema.apiName}`">{{ t('layoutBuilder.backToObject') }}</router-link>
        <button class="btn btn-primary" @click="save">{{ t('layoutBuilder.saveLayout') }}</button>
      </div>
    </div>

    <div v-if="error" class="alert alert-danger">{{ error }}</div>
    <div v-if="notice" class="alert alert-primary">{{ notice }}</div>

    <div v-for="(section, sectionIndex) in layout.sections" :key="sectionIndex" class="card"><div class="card-body">
      <div class="toolbar">
        <input class="form-control" v-model="section.label" :aria-label="t('layoutBuilder.sectionTitle')" style="max-width: 260px" />
        <select class="form-select" v-model.number="section.columns" :aria-label="t('layoutBuilder.columnsInTheSection')" style="max-width: 130px">
          <option :value="1">{{ t('layoutBuilder.1Column') }}</option>
          <option :value="2">{{ t('layoutBuilder.2Columns') }}</option>
          <option :value="3">{{ t('layoutBuilder.3Columns') }}</option>
        </select>
        <div class="spacer"></div>
        <button class="btn btn-outline-secondary" type="button" :disabled="sectionIndex === 0" :title="t('common.moveUp')" :aria-label="t('layoutBuilder.moveSectionUp', { label: section.label })" @click="moveSection(sectionIndex, -1)">↑</button>
        <button class="btn btn-outline-secondary" type="button" :disabled="sectionIndex === layout.sections.length - 1" :title="t('common.moveDown')" :aria-label="t('layoutBuilder.moveSectionDown', { label: section.label })" @click="moveSection(sectionIndex, 1)">↓</button>
        <button class="btn btn-outline-danger" @click="layout.sections.splice(sectionIndex, 1)">{{ t('common.removeSection') }}</button>
      </div>
      <div class="table-wrap">
        <table class="table table-hover align-middle">
          <tbody>
            <tr v-for="(field, fieldIndex) in section.fields" :key="field.fieldApiName">
              <td>{{ fieldLabel(field.fieldApiName) }} <span class="muted">({{ field.fieldApiName }})</span></td>
              <td style="width: 130px">
                <label style="margin: 0"><input class="form-check-input" v-model="field.readOnly" type="checkbox" /> {{ t('layoutBuilder.readOnly') }}</label>
              </td>
              <td style="width: 130px">
                <label style="margin: 0"><input class="form-check-input" v-model="field.required" type="checkbox" /> {{ t('common.requiredLower') }}</label>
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
        <select class="form-select" style="max-width: 240px" :aria-label="t('layoutBuilder.fieldToAdd')" @change="addField(sectionIndex, ($event.target as HTMLSelectElement).value); ($event.target as HTMLSelectElement).value = ''">
          <option value="">{{ t('layoutBuilder.addField') }}</option>
          <option v-for="field in unplacedFields()" :key="field.apiName" :value="field.apiName">{{ field.label }}</option>
        </select>
      </div>
    </div></div>

    <div class="btn-row" style="margin-bottom: 20px"><button class="btn btn-outline-secondary" @click="addSection">{{ t('layoutBuilder.addSection') }}</button></div>

    <div class="card"><div class="card-body">
      <div class="section-title">{{ t('layoutBuilder.listColumns') }}</div>
      <p class="muted" style="margin: 0">
        <T k="layoutBuilder.columnsOnTheList"><template #link><router-link :to="`/o/${route.params.object}`">{{ t('common.openName', { name: schema.labelPlural }) }}</router-link></template></T>
      </p>
    </div></div>

    <div class="card"><div class="card-body">
      <div class="section-title">
        {{ t('layoutBuilder.relatedLists') }}
        <HelpTip
          :text="t('layoutBuilder.childRecordsShownAt')"
          :label="t('layoutBuilder.helpForRelatedLists')"
        />
      </div>
      <div v-for="(list, index) in layout.relatedLists" :key="index" class="related-list-editor">
        <div class="toolbar">
          <input class="form-control" v-model="list.label" :placeholder="t('common.label')" :aria-label="t('layoutBuilder.listLabel')" style="max-width: 200px" />
          <select
            class="form-select"
            :aria-label="t('layoutBuilder.childObject')"
            :value="list.childObject"
            style="max-width: 190px"
            @change="changeChild(list, ($event.target as HTMLSelectElement).value)"
          >
            <option value="" disabled>{{ t('layoutBuilder.childObject2') }}</option>
            <option v-for="o in setupObjects" :key="o.apiName" :value="o.apiName">{{ o.labelPlural }}</option>
          </select>
          <span class="muted">{{ t('layoutBuilder.via') }}</span>
          <select class="form-select" v-model="list.viaField" :aria-label="t('layoutBuilder.lookupOnTheChild')" style="max-width: 200px" :disabled="!list.childObject">
            <option value="" disabled>{{ t('layoutBuilder.lookupOnTheChild2') }}</option>
            <option
              v-for="field in backLookups(list.childObject)"
              :key="field.apiName"
              :value="field.apiName"
              :disabled="field.apiName !== list.viaField && takenElsewhere(list, field.apiName)"
            >
              {{ field.label }}{{ field.apiName !== list.viaField && takenElsewhere(list, field.apiName) ? t('layoutBuilder.alreadyListed') : '' }}
            </option>
          </select>
          <div class="spacer"></div>
          <button class="btn btn-outline-secondary" type="button" :disabled="index === 0" :title="t('common.moveUp')" :aria-label="t('layoutBuilder.moveRelatedListUp', { label: listName(list) })" @click="moveRelatedList(index, -1)">↑</button>
          <button class="btn btn-outline-secondary" type="button" :disabled="index === layout.relatedLists.length - 1" :title="t('common.moveDown')" :aria-label="t('layoutBuilder.moveRelatedListDown', { label: listName(list) })" @click="moveRelatedList(index, 1)">↓</button>
          <button class="btn btn-outline-danger" @click="layout.relatedLists.splice(index, 1)">{{ t('common.remove') }}</button>
        </div>
        <div v-if="list.childObject && !backLookups(list.childObject).length" class="help" style="color: var(--danger)">
          {{ t('layoutBuilder.noLookupOnThis', { label: schema.label }) }}
        </div>
        <div v-else-if="repeatsEarlier(index)" class="help" style="color: var(--danger)">
          {{ t('layoutBuilder.thisPageAlreadyHas') }}
        </div>
        <FieldPicker
          v-model="list.columns"
          :options="childColumns(list.childObject)"
          :placeholder="t('layoutBuilder.searchColumnsToAdd')"
        />
      </div>
      <button class="btn btn-outline-secondary" @click="addRelatedList">{{ t('layoutBuilder.addRelatedList') }}</button>
    </div></div>
    <SaveBar :label="t('layoutBuilder.saveLayout')" :done="notice" @save="save" />
  </template>
</template>
