<script setup lang="ts">
import { computed, ref } from 'vue'
import { api } from '../api'
import { DATE_OPERATORS, OPERATORS, needsDays, takesValue } from '../dateFilters'
import { apiNameFromLabel } from '../labels'
import FilterRows from './FilterRows.vue'
import HelpTip from './HelpTip.vue'
import type { AccessRule, FieldDef, ObjectSchema, UserGroup } from '../types'
import T from './T.vue'
import { t } from '../i18n'

/// Access rules: which groups see, or also change, which of a private
/// object's records, or a form's entries. Rules are part of the object's
/// or form's draft, saved with it. A form passes the fields its rules can
/// filter on; an object, its schema.
const props = defineProps<{ schema?: ObjectSchema; fields?: FieldDef[] }>()
const isForm = computed(() => !!props.fields)
const things = computed(() => (isForm.value ? t('accessRulesEditor.entries') : t('accessRulesEditor.records')))
const rules = defineModel<AccessRule[]>({ required: true })

const groups = ref<UserGroup[]>([])
const error = ref('')
api.get<UserGroup[]>('/admin/groups')
  .then((list) => { groups.value = list })
  .catch((e) => { error.value = (e as Error).message })
const groupName = (id: string) => groups.value.find((g) => g.id === id)?.name ?? t('accessRulesEditor.aDeletedGroup')

/** Rules filter on stored fields: a formula is worked out when read, and an
 *  encrypted value can't be compared, so neither can say who sees a record. */
const usable = (f: FieldDef) => f.type !== 'formula' && f.type !== 'repeat' && !f.encrypted
const filterFields = computed<FieldDef[]>(() => props.fields ?? [
  ...(props.schema?.fields ?? []).filter(usable),
  { apiName: 'createdAt', label: t('accessRulesEditor.created'), type: 'datetime' } as FieldDef,
  { apiName: 'updatedAt', label: t('accessRulesEditor.lastChanged'), type: 'datetime' } as FieldDef,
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
  if (!rule.filters?.length) return isForm.value ? t('accessRulesEditor.everyEntry') : t('accessRulesEditor.everyRecord')
  return rule.filters.map((f) => {
    const op = [...OPERATORS, ...DATE_OPERATORS].find((o) => o.value === f.op)?.label ?? f.op
    const value = needsDays(f.op) ? ` ${t('accessRulesEditor.days', { count: Number(f.value) })}` : takesValue(f.op) ? ` ${String(f.value ?? '')}` : ''
    return `${fieldLabel(f.field)} ${op}${value}`
  }).join(t('accessRulesEditor.and'))
}
</script>

<template>
  <div id="access-rules" class="card"><div class="card-body">
    <div class="section-title">
      {{ t('accessRulesEditor.accessRules') }}
      <HelpTip
        v-if="isForm"
        :text="t('accessRulesEditor.onlyAdministratorsSeeA')"
        :label="t('accessRulesEditor.helpForAccessRules')"
      />
      <HelpTip
        v-else
        :text="t('accessRulesEditor.aPrivateObjectShows')"
        :label="t('accessRulesEditor.helpForAccessRules')"
      />
    </div>
    <div v-if="error" class="alert alert-danger">{{ error }}</div>
    <p v-if="schema && schema.sharingModel !== 'private'" class="muted">
      {{ t('accessRulesEditor.accessRulesOnlyApply') }}
    </p>
    <div class="table-wrap">
      <table v-if="rules.length" class="table table-hover align-middle">
        <thead><tr><th>{{ t('accessRulesEditor.rule') }}</th><th>{{ isForm ? t('accessRulesEditor.entries') : t('accessRulesEditor.records') }}</th><th>{{ t('accessRulesEditor.sharedWith') }}</th><th>{{ t('accessRulesEditor.access') }}</th><th>{{ t('accessRulesEditor.active') }}</th><th>{{ t('accessRulesEditor.actions') }}</th></tr></thead>
        <tbody>
          <tr v-for="(rule, index) in rules" :key="rule.apiName">
            <td>{{ rule.label }}</td>
            <td class="muted">{{ describe(rule) }}</td>
            <td>{{ rule.groups.map(groupName).join(', ') }}</td>
            <td>{{ rule.access === 'edit' ? t('accessRulesEditor.readAndEdit') : t('accessRulesEditor.readOnly') }}</td>
            <td>{{ rule.active ? t('accessRulesEditor.yes') : t('accessRulesEditor.no') }}</td>
            <td class="right">
              <div class="btn-row" style="justify-content: flex-end">
                <button class="btn btn-outline-secondary" @click="edit(index)">{{ t('accessRulesEditor.edit') }}</button>
                <button class="btn btn-outline-danger" @click="rules.splice(index, 1)">{{ t('accessRulesEditor.remove') }}</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-else class="empty">{{ t('accessRulesEditor.noAccessRules') }}</div>
    </div>
    <div class="btn-row" style="margin-top: 12px">
      <button class="btn btn-outline-secondary" @click="add">{{ t('accessRulesEditor.addAccessRule') }}</button>
    </div>
  </div></div>

  <div v-if="editing" class="card"><div class="card-body">
    <div class="section-title">{{ editingIndex >= 0 ? t('accessRulesEditor.editAccessRule') : t('accessRulesEditor.newAccessRule') }}</div>
    <div class="field">
      <label for="access-rule-label">{{ t('accessRulesEditor.label') }}</label>
      <input id="access-rule-label" v-model="editing.label" class="form-control" :placeholder="isForm ? t('accessRulesEditor.intakeTeamSeesNew') : t('accessRulesEditor.specialistsSeeTheirRegions')" />
    </div>
    <div class="field">
      <label>{{ t('accessRulesEditor.shareWithTheseGroups') }}</label>
      <p v-if="groups.length === 0" class="muted">
        <T k="accessRulesEditor.noGroupsYetMake"><template #link><router-link to="/admin/groups">{{ t('accessRulesEditor.setupUserGroups') }}</router-link></template></T>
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
      <label for="access-rule-level">{{ t('accessRulesEditor.theyCan') }}</label>
      <select id="access-rule-level" v-model="editing.access" class="form-select" style="max-width: 260px">
        <option value="read">{{ t('accessRulesEditor.readOnly') }}</option>
        <option value="edit">{{ t('accessRulesEditor.readAndEdit') }}</option>
      </select>
    </div>
    <div class="field">
      <label>{{ isForm ? t('accessRulesEditor.onlyEntriesWhere') : t('accessRulesEditor.onlyRecordsWhere') }}</label>
      <FilterRows v-model="editing.filters!" :fields="filterFields" />
      <div class="btn-row">
        <button class="btn btn-outline-secondary" type="button" @click="addFilter">{{ t('accessRulesEditor.addFilter') }}</button>
        <span class="help">{{ isForm ? t('accessRulesEditor.allMustMatchEntry') : t('accessRulesEditor.allMustMatchRecord') }}</span>
      </div>
    </div>
    <div class="field">
      <label><input v-model="editing.active" class="form-check-input" type="checkbox" /> {{ t('accessRulesEditor.active') }}</label>
    </div>
    <div class="btn-row">
      <button class="btn btn-primary" :disabled="!editing.label.trim() || editing.groups.length === 0" @click="apply">{{ t('accessRulesEditor.apply') }}</button>
      <button class="btn btn-outline-secondary" @click="editing = null">{{ t('accessRulesEditor.cancel') }}</button>
      <span class="muted">{{ isForm ? t('accessRulesEditor.applyThenSaveForm') : t('accessRulesEditor.applyThenSaveObject') }}</span>
    </div>
  </div></div>
</template>

<style scoped>
.group-picks { display: flex; flex-wrap: wrap; gap: 8px 18px; }
.pick { display: flex; gap: 8px; align-items: center; color: var(--text); margin: 0; }
</style>
