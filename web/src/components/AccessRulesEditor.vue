<script setup lang="ts">
import { computed, ref } from 'vue'
import { api } from '../api'
import { DATE_OPERATORS, OPERATORS, needsDays, takesValue } from '../dateFilters'
import { apiNameFromLabel } from '../labels'
import FilterRows from './FilterRows.vue'
import HelpTip from './HelpTip.vue'
import type { AccessRule, FieldDef, ObjectSchema, UserGroup } from '../types'

/// Access rules: which groups see, or also change, which of a private
/// object's records, or a form's entries. Rules are part of the object's
/// or form's draft, saved with it. A form passes the fields its rules can
/// filter on; an object, its schema.
const props = defineProps<{ schema?: ObjectSchema; fields?: FieldDef[] }>()
const isForm = computed(() => !!props.fields)
const things = computed(() => (isForm.value ? 'entries' : 'records'))
const rules = defineModel<AccessRule[]>({ required: true })

const groups = ref<UserGroup[]>([])
const error = ref('')
api.get<UserGroup[]>('/admin/groups')
  .then((list) => { groups.value = list })
  .catch((e) => { error.value = (e as Error).message })
const groupName = (id: string) => groups.value.find((g) => g.id === id)?.name ?? 'A deleted group'

/** Rules filter on stored fields: a formula is worked out when read, and an
 *  encrypted value can't be compared, so neither can say who sees a record. */
const usable = (f: FieldDef) => f.type !== 'formula' && f.type !== 'repeat' && !f.encrypted
const filterFields = computed<FieldDef[]>(() => props.fields ?? [
  ...(props.schema?.fields ?? []).filter(usable),
  { apiName: 'createdAt', label: 'Created', type: 'datetime' } as FieldDef,
  { apiName: 'updatedAt', label: 'Last changed', type: 'datetime' } as FieldDef,
])
const fieldLabel = (name: string) => filterFields.value.find((f) => f.apiName === name)?.label ?? name

const editing = ref<AccessRule | null>(null)
const editingIndex = ref(-1)

function add() {
  editingIndex.value = -1
  editing.value = { apiName: '', label: '', groups: [], access: 'read', filters: [], active: true }
}

function edit(index: number) {
  editingIndex.value = index
  editing.value = JSON.parse(JSON.stringify(rules.value[index]))
  editing.value!.filters ??= []
}

function toggleGroup(id: string) {
  const list = editing.value!.groups
  const at = list.indexOf(id)
  if (at >= 0) list.splice(at, 1)
  else list.push(id)
}

function addFilter() {
  editing.value!.filters = [...(editing.value!.filters ?? []), { field: filterFields.value[0]?.apiName ?? '', op: 'eq', value: '' }]
}

function apply() {
  const rule = editing.value!
  rule.label = rule.label.trim()
  if (!rule.apiName) {
    rule.apiName = apiNameFromLabel(rule.label, rules.value.map((r) => r.apiName))
  }
  if (editingIndex.value >= 0) rules.value[editingIndex.value] = rule
  else rules.value.push(rule)
  editing.value = null
}

/** A rule in words: which records, to whom, to do what. */
function describe(rule: AccessRule): string {
  if (!rule.filters?.length) return isForm.value ? 'Every entry' : 'Every record'
  return rule.filters.map((f) => {
    const op = [...OPERATORS, ...DATE_OPERATORS].find((o) => o.value === f.op)?.label ?? f.op
    const value = needsDays(f.op) ? ` ${String(f.value)} days` : takesValue(f.op) ? ` ${String(f.value ?? '')}` : ''
    return `${fieldLabel(f.field)} ${op}${value}`
  }).join(' and ')
}
</script>

<template>
  <div id="access-rules" class="card"><div class="card-body">
    <div class="section-title">
      Access rules
      <HelpTip
        v-if="isForm"
        text="Only administrators see a form's entries. An access rule shares them with **groups**: every entry, or the ones whose status, date or answers match its filters. Read only lets them look and report on them; Read and edit lets them change an entry's status too. Answers to encrypted questions are shown to them. Only administrators delete entries. [Groups and access rules](https://github.com/clutchlabsapp/mission-flow/blob/main/docs/admin/access-rules.md)"
        label="Help for access rules"
      />
      <HelpTip
        v-else
        text="A private object shows each record only to its owner. An access rule also shares records with **groups**: every record, or the ones whose fields match its filters. Read only lets them look; Read and edit lets them change records too, if their profile lets them edit this object. Deleting stays with the owner. [Groups and access rules](https://github.com/clutchlabsapp/mission-flow/blob/main/docs/admin/access-rules.md)"
        label="Help for access rules"
      />
    </div>
    <div v-if="error" class="alert alert-danger">{{ error }}</div>
    <p v-if="schema && schema.sharingModel !== 'private'" class="muted">
      Access rules only apply while the sharing model is Private. Everyone can already see these records.
    </p>
    <div class="table-wrap">
      <table v-if="rules.length" class="table table-hover align-middle">
        <thead><tr><th>Rule</th><th>{{ isForm ? 'Entries' : 'Records' }}</th><th>Shared with</th><th>Access</th><th>Active</th><th>Actions</th></tr></thead>
        <tbody>
          <tr v-for="(rule, index) in rules" :key="rule.apiName">
            <td>{{ rule.label }}</td>
            <td class="muted">{{ describe(rule) }}</td>
            <td>{{ rule.groups.map(groupName).join(', ') }}</td>
            <td>{{ rule.access === 'edit' ? 'Read and edit' : 'Read only' }}</td>
            <td>{{ rule.active ? 'Yes' : 'No' }}</td>
            <td class="right">
              <div class="btn-row" style="justify-content: flex-end">
                <button class="btn btn-outline-secondary" @click="edit(index)">Edit</button>
                <button class="btn btn-outline-danger" @click="rules.splice(index, 1)">Remove</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-else class="empty">No access rules.</div>
    </div>
    <div class="btn-row" style="margin-top: 12px">
      <button class="btn btn-outline-secondary" @click="add">Add access rule</button>
    </div>
  </div></div>

  <div v-if="editing" class="card"><div class="card-body">
    <div class="section-title">{{ editingIndex >= 0 ? 'Edit access rule' : 'New access rule' }}</div>
    <div class="field">
      <label for="access-rule-label">Label</label>
      <input id="access-rule-label" v-model="editing.label" class="form-control" :placeholder="isForm ? 'Intake team sees new entries' : 'Specialists see their region\'s matches'" />
    </div>
    <div class="field">
      <label>Share with these groups</label>
      <p v-if="groups.length === 0" class="muted">
        No groups yet. Make one in <router-link to="/admin/groups">Setup › User groups</router-link> first.
      </p>
      <div class="group-picks">
        <label v-for="group in groups" :key="group.id" class="pick">
          <input
            class="form-check-input" type="checkbox"
            :checked="editing.groups.includes(group.id)" @change="toggleGroup(group.id)"
          />
          {{ group.name }}
        </label>
      </div>
    </div>
    <div class="field">
      <label for="access-rule-level">They can</label>
      <select id="access-rule-level" v-model="editing.access" class="form-select" style="max-width: 260px">
        <option value="read">Read only</option>
        <option value="edit">Read and edit</option>
      </select>
    </div>
    <div class="field">
      <label>Only {{ things }} where</label>
      <FilterRows v-model="editing.filters!" :fields="filterFields" />
      <div class="btn-row">
        <button class="btn btn-outline-secondary" type="button" @click="addFilter">Add filter</button>
        <span class="help">All filters must match. With none, the rule shares every {{ isForm ? 'entry' : 'record' }}.{{ isForm ? '' : " Formula and encrypted fields can't be used." }}</span>
      </div>
    </div>
    <div class="field">
      <label><input v-model="editing.active" class="form-check-input" type="checkbox" /> Active</label>
    </div>
    <div class="btn-row">
      <button class="btn btn-primary" :disabled="!editing.label.trim() || editing.groups.length === 0" @click="apply">Apply</button>
      <button class="btn btn-outline-secondary" @click="editing = null">Cancel</button>
      <span class="muted">Applying edits the draft; press Save {{ isForm ? 'form' : 'object' }} to persist.</span>
    </div>
  </div></div>
</template>

<style scoped>
.group-picks { display: flex; flex-wrap: wrap; gap: 8px 18px; }
.pick { display: flex; gap: 8px; align-items: center; color: var(--text); margin: 0; }
</style>
