<script lang="ts">
import type { FieldType } from '../../types'

export interface Problem {
  kind: 'name' | 'inUse' | 'type' | 'values' | 'other'
  object?: string
  objectLabel?: string
  field?: string
  fieldLabel?: string
  message: string
  from?: FieldType
  to?: FieldType
  uses?: { kind: string; label: string; on?: string }[]
  records?: { recordId: string; name: string; value: string; deleted?: boolean; repeated?: boolean }[] | null
  count?: number
}
</script>

<script setup lang="ts">
import { nextTick, ref } from 'vue'
import { api } from '../../api'
import { can, refreshObjects } from '../../session'
import { typeLabel } from '../../fieldTypes'
import { heard, t } from '../../i18n'

// What stops an update. A custom field in the way of a new one can be
// renamed or deleted right here; the rest is put right where it is.
defineProps<{ problems: Problem[] }>()
const emit = defineEmits<{ solved: [notice: string] }>()

const solving = ref<{ problem: Problem; how: 'rename' | 'delete'; to: string } | null>(null)
const busy = ref(false)
const error = ref('')

const idOf = (p: Problem) => `conflict-${p.object}-${p.field}`

function start(problem: Problem, how: 'rename' | 'delete') {
  error.value = ''
  solving.value = { problem, how, to: '' }
  nextTick(() => document.getElementById(idOf(problem))?.focus())
}

async function solve() {
  const { problem, how, to } = solving.value!
  const path = `/admin/objects/${problem.object}/fields/${problem.field}`
  error.value = ''
  busy.value = true
  try {
    if (how === 'rename') await api.post(`${path}/rename`, { apiName: to })
    else await api.del(path)
    solving.value = null
    await refreshObjects()
    emit('solved', how === 'rename'
      ? t('objectBuilder.renamedTo', { from: problem.field!, to })
      : t('pluginUpdate.deletedAndItsValues', { label: problem.fieldLabel! }))
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

const use = (u: { kind: string; label: string; on?: string }) =>
  u.on ? t(`pluginUpdate.use.${u.kind}.on`, { label: u.label, on: u.on }) : t(`pluginUpdate.use.${u.kind}`, { label: u.label })
</script>

<template>
  <ul class="problems">
    <li v-for="(p, n) in problems" :key="n">
      <template v-if="p.kind === 'name'">
        <div>{{ t('pluginUpdate.addsAFieldNamed', { field: p.field!, object: p.objectLabel!, label: p.fieldLabel! }) }}</div>
        <div v-if="!can('data')" class="small">{{ t('pluginUpdate.askSomeoneWhoSets') }}</div>
        <form v-else-if="solving?.problem === p" class="solve" @submit.prevent="solve">
          <div v-if="error" class="alert alert-danger">{{ error }}</div>
          <template v-if="solving.how === 'rename'">
            <div class="field name-field">
              <label :for="idOf(p)">{{ t('objectBuilder.newApiName') }}</label>
              <input :id="idOf(p)" class="form-control" v-model.trim="solving.to" autocomplete="off" />
            </div>
            <p class="small">{{ t('objectBuilder.renamingMovesItsValues') }}</p>
          </template>
          <p v-else :id="idOf(p)" tabindex="-1">{{ t('pluginUpdate.deleteForGoodThis', { label: p.fieldLabel!, object: p.objectLabel! }) }}</p>
          <div class="btn-row">
            <button v-if="solving.how === 'rename'" class="btn btn-primary" type="submit" :disabled="busy || !solving.to">{{ t('objectBuilder.renameField2') }}</button>
            <button v-else class="btn btn-danger" type="submit" :disabled="busy">{{ t('plugins.deleteForGood') }}</button>
            <button class="btn btn-outline-secondary" type="button" :disabled="busy" @click="solving = null">{{ t('plugins.cancel') }}</button>
          </div>
        </form>
        <div v-else class="btn-row solve">
          <button class="btn btn-outline-secondary" :disabled="busy" @click="start(p, 'rename')">{{ t('pluginUpdate.renameYours') }}</button>
          <button class="btn btn-outline-danger" :disabled="busy" @click="start(p, 'delete')">{{ t('pluginUpdate.deleteYours') }}</button>
        </div>
      </template>
      <template v-else-if="p.kind === 'inUse'">
        <div>{{ p.field ? t('pluginUpdate.removesOrChangesWhich', { label: p.fieldLabel!, object: p.objectLabel! }) : t('pluginUpdate.removesWhichTheseUse', { object: p.objectLabel! }) }}</div>
        <ul><li v-for="(u, i) in p.uses" :key="i">{{ use(u) }}</li></ul>
      </template>
      <div v-else-if="p.kind === 'type'">
        {{ t('pluginUpdate.changesTheTypeOf', { label: p.fieldLabel!, object: p.objectLabel!, from: typeLabel(p.from!), to: typeLabel(p.to!) }) }}
      </div>
      <template v-else-if="p.kind === 'values'">
        <div>{{ t('pluginUpdate.recordsHoldValuesThat', { count: p.count!, label: p.fieldLabel!, object: p.objectLabel!, to: typeLabel(p.to!) }) }}</div>
        <ul v-if="p.records?.length">
          <li v-for="r in p.records" :key="r.recordId">
            <span v-if="r.deleted">{{ r.name || r.recordId }}</span>
            <router-link v-else :to="`/o/${p.object}/${r.recordId}`">{{ r.name || r.recordId }}</router-link><template v-if="r.value">: {{ r.value }}</template>
            <span v-if="r.deleted" class="muted small"> {{ t('pluginUpdate.inTheRecycleBin') }}</span>
            <span v-if="r.repeated" class="muted small"> {{ t('pluginUpdate.sameAsAnotherRecord') }}</span>
          </li>
          <li v-if="p.count! > p.records.length" class="muted">{{ t('pluginUpdate.andMore', { count: p.count! - p.records.length }) }}</li>
        </ul>
      </template>
      <div v-else>{{ heard(p.message) }}</div>
    </li>
  </ul>
</template>

<style scoped>
.problems { margin: 0; padding-left: 20px; display: grid; gap: 10px; }
.problems ul { margin: 4px 0 0; padding-left: 20px; }
.solve { margin-top: 8px; }
.name-field { max-width: 320px; }
</style>
