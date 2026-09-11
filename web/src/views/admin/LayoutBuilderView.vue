<script setup lang="ts">
import { ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../../api'
import { session } from '../../session'
import HelpTip from '../../components/HelpTip.vue'
import type { LayoutDef, ObjectSchema } from '../../types'

const route = useRoute()
const schema = ref<ObjectSchema | null>(null)
const layout = ref<LayoutDef | null>(null)
const error = ref('')
const notice = ref('')

async function load() {
  const object = route.params.object as string
  schema.value = await api.get<ObjectSchema>(`/admin/objects/${object}`)
  layout.value = await api.get<LayoutDef>(`/admin/layouts/${object}`)
}

async function save() {
  error.value = ''
  notice.value = ''
  try {
    layout.value = await api.put<LayoutDef>(`/admin/layouts/${route.params.object}`, layout.value)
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
  layout.value!.relatedLists.push({ label: 'Related', childObject: '', viaField: '', columns: [], rowLimit: 10 })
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
        <router-link class="btn" :to="`/admin/objects/${schema.apiName}`">Back to object</router-link>
        <button class="primary" @click="save">Save layout</button>
      </div>
    </div>

    <div v-if="error" class="banner error">{{ error }}</div>
    <div v-if="notice" class="banner info">{{ notice }}</div>

    <div v-for="(section, sectionIndex) in layout.sections" :key="sectionIndex" class="card">
      <div class="toolbar">
        <input v-model="section.label" style="max-width: 260px" />
        <select v-model.number="section.columns" style="max-width: 130px">
          <option :value="1">1 column</option>
          <option :value="2">2 columns</option>
          <option :value="3">3 columns</option>
        </select>
        <div class="spacer"></div>
        <button class="danger" @click="layout.sections.splice(sectionIndex, 1)">Remove section</button>
      </div>
      <div class="table-wrap">
        <table>
          <tbody>
            <tr v-for="(field, fieldIndex) in section.fields" :key="field.fieldApiName">
              <td>{{ fieldLabel(field.fieldApiName) }} <span class="muted">({{ field.fieldApiName }})</span></td>
              <td style="width: 130px">
                <label style="margin: 0"><input v-model="field.readOnly" type="checkbox" /> read only</label>
              </td>
              <td style="width: 130px">
                <label style="margin: 0"><input v-model="field.required" type="checkbox" /> required</label>
              </td>
              <td class="right" style="width: 160px">
                <div class="btn-row" style="justify-content: flex-end">
                  <button @click="move(sectionIndex, fieldIndex, -1)">↑</button>
                  <button @click="move(sectionIndex, fieldIndex, 1)">↓</button>
                  <button class="danger" @click="section.fields.splice(fieldIndex, 1)">×</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div class="btn-row" style="margin-top: 10px">
        <select style="max-width: 240px" @change="addField(sectionIndex, ($event.target as HTMLSelectElement).value); ($event.target as HTMLSelectElement).value = ''">
          <option value="">Add field…</option>
          <option v-for="field in unplacedFields()" :key="field.apiName" :value="field.apiName">{{ field.label }}</option>
        </select>
      </div>
    </div>

    <div class="btn-row" style="margin-bottom: 20px"><button @click="addSection">Add section</button></div>

    <div class="card">
      <div class="section-title">
        List view columns
        <HelpTip
          text="The columns shown when someone opens this object from the left nav. The **first** column is the link to the record, so put something recognisable there."
          label="Help for List view columns"
        />
      </div>
      <div class="grid cols-3">
        <label v-for="field in schema.fields" :key="field.apiName" style="display: flex; gap: 6px; color: var(--text)">
          <input
            type="checkbox"
            :checked="layout.listViewColumns.includes(field.apiName)"
            @change="($event.target as HTMLInputElement).checked
              ? layout.listViewColumns.push(field.apiName)
              : layout.listViewColumns.splice(layout.listViewColumns.indexOf(field.apiName), 1)"
          />
          {{ field.label }}
        </label>
      </div>
    </div>

    <div class="card">
      <div class="section-title">
        Related lists
        <HelpTip
          text="Child records shown at the bottom of this object's page. Name the child object and the lookup field on it that points back here — Person's Transactions list uses `transaction` via `person`. Each list gets a **New** button that fills that lookup in. [Page layouts](https://github.com/clutchlabsapp/mission-flow/blob/main/docs/admin/layouts.md)"
          label="Help for Related lists"
        />
      </div>
      <div v-for="(list, index) in layout.relatedLists" :key="index" class="toolbar">
        <input v-model="list.label" placeholder="Label" style="max-width: 160px" />
        <select v-model="list.childObject" style="max-width: 170px">
          <option v-for="o in session.objects" :key="o.apiName" :value="o.apiName">{{ o.labelPlural }}</option>
        </select>
        <input v-model="list.viaField" placeholder="lookup field on child" style="max-width: 200px" />
        <input
          :value="list.columns.join(',')"
          placeholder="columns, comma separated"
          style="max-width: 260px"
          @input="list.columns = ($event.target as HTMLInputElement).value.split(',').map((s) => s.trim()).filter(Boolean)"
        />
        <button class="danger" @click="layout.relatedLists.splice(index, 1)">Remove</button>
      </div>
      <button @click="addRelatedList">Add related list</button>
    </div>
  </template>
</template>
