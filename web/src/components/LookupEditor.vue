<script setup lang="ts">
import { reactive, watch } from 'vue'
import { api } from '../api'
import { session } from '../session'
import HelpTip from './HelpTip.vue'
import type { FieldDef, FormLookup, ObjectDetail } from '../types'

// The form-builder controls for a record lookup, a question or a field of
// repeating rows: which object it looks up, which records it offers, and
// which fields label each choice. field is changed in place.
const props = defineProps<{
  field: FieldDef & { lookup?: FormLookup }
  idPrefix: string
  /** The object is fixed once entries have answered it. */
  locked?: boolean
  inRow?: boolean
}>()

const fields = useObjectFields()
watch(() => props.field.referenceTo, (object) => fields.load(object), { immediate: true })

const shows = (name: string) => (props.field.lookup?.show ?? []).includes(name)
function setShown(name: string, on: boolean) {
  const chosen = new Set(props.field.lookup?.show ?? [])
  on ? chosen.add(name) : chosen.delete(name)
  const order = (fields.of[props.field.referenceTo!] ?? []).map((f) => f.apiName)
  props.field.lookup = { ...props.field.lookup, show: order.filter((n) => chosen.has(n)) }
}
const objectLabel = (object?: string) => session.objects.find((o) => o.apiName === object)?.label ?? 'record'
const filterHelp = (inRow?: boolean) =>
  "A formula over the record's own fields, such as `active` or `region = 'North'`. `$Form.name` reads this form's answer to name, so the list can follow other answers: `site = $Form.site`." +
  (inRow ? " `$Row.name` reads this row's answer to name: `team = $Row.team`." : '') +
  ' Blank offers every record. Only the fields chosen below are ever shown to people filling in the form.'
</script>

<script lang="ts">
// Each object's fields that can label a choice, loaded once and shared.
const cache = reactive<{ of: Record<string, FieldDef[]> }>({ of: {} })
function useObjectFields() {
  return {
    of: cache.of,
    async load(object?: string) {
      if (!object || cache.of[object]) return
      const detail = await api.get<ObjectDetail>(`/metadata/objects/${object}`)
      cache.of[object] = detail.schema.fields.filter((f) => !f.encrypted && f.type !== 'repeat')
    },
  }
}
</script>

<template>
  <div class="grid cols-3">
    <div class="field">
      <label :for="`${idPrefix}-object`">Records of</label>
      <select :id="`${idPrefix}-object`" class="form-select" v-model="field.referenceTo" :disabled="locked">
        <option v-for="o in session.objects" :key="o.apiName" :value="o.apiName">{{ o.labelPlural }}</option>
      </select>
    </div>
    <div class="field" style="grid-column: span 2">
      <label :for="`${idPrefix}-filter`">
        Only offer records where
        <HelpTip :text="filterHelp(inRow)" label="Help for the lookup filter" />
      </label>
      <input v-if="field.lookup" :id="`${idPrefix}-filter`" class="form-control mono" v-model="field.lookup.filter" type="text" placeholder="Every record" />
    </div>
    <div v-if="field.referenceTo && fields.of[field.referenceTo]" class="field span-all">
      <div class="label">Show each choice as <span class="muted">(none ticked: the {{ objectLabel(field.referenceTo) }}'s name)</span></div>
      <div class="shown-fields">
        <label v-for="f in fields.of[field.referenceTo]" :key="f.apiName" class="check">
          <input class="form-check-input" type="checkbox" :checked="shows(f.apiName)" @change="setShown(f.apiName, ($event.target as HTMLInputElement).checked)" />
          {{ f.label }}
        </label>
      </div>
    </div>
  </div>
</template>

<style scoped>
.shown-fields { display: flex; flex-wrap: wrap; gap: 6px 16px; }
.label { font-size: 12px; color: var(--muted); margin-bottom: 4px; }
.check { display: flex; gap: 6px; align-items: center; color: var(--text); margin: 0; white-space: nowrap; }
.mono { font-family: var(--bs-font-monospace); }
</style>
