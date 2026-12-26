<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api } from '../../api'
import { can } from '../../session'
import { t } from '../../i18n'
import { ANY_OBJECT, type Manifest, type ObjectAccess } from './plugins'

// What a plugin may do in objects that aren't its own, beyond what its
// manifest asks for. Changing includes reading, and deleting both, so the
// boxes follow each other.
const props = defineProps<{ pluginId: string; name: string; manifest: Manifest }>()

// A plugin that checks or hears about every object it may use takes on
// whatever is given here.
const checksAll = computed(() => !!props.manifest.logic?.beforeSave?.includes(ANY_OBJECT))
const hearsAll = computed(() => !!props.manifest.logic?.events?.includes(ANY_OBJECT))

const objects = ref<ObjectAccess[]>([])
const error = ref('')
const saved = ref('')
const busy = ref(false)

async function attempt(work: () => Promise<unknown>) {
  error.value = ''
  saved.value = ''
  busy.value = true
  try {
    await work()
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

const load = async () => { objects.value = await api.get<ObjectAccess[]>(`/admin/plugins/${props.pluginId}/access`) }

type Level = 'read' | 'write' | 'delete'

function set(o: ObjectAccess, level: Level, on: boolean) {
  if (level === 'read') {
    o.read = on
    if (!on) o.write = o.delete = false
  } else if (level === 'write') {
    o.write = on
    if (on) o.read = true
    else o.delete = false
  } else {
    o.delete = on
    if (on) o.read = o.write = true
  }
}

// asked is what the manifest asks for, which the plugin has whatever is set.
const asked = (o: ObjectAccess, level: Level) => level === 'read' ? o.asked.read : level === 'write' && o.asked.write
const deletes = computed(() => objects.value.some((o) => o.delete))
const editable = computed(() => can('plugins'))

const save = () => attempt(async () => {
  objects.value = await api.put<ObjectAccess[]>(`/admin/plugins/${props.pluginId}/access`, {
    objects: objects.value.filter((o) => o.read).map(({ apiName, read, write, delete: del }) => ({ apiName, read, write, delete: del })),
  })
  saved.value = t('pluginAccess.saved', { name: props.name })
})

const levels: Level[] = ['read', 'write', 'delete']
const word = (level: Level) => ({ read: t('pluginAccess.read'), write: t('pluginAccess.write'), delete: t('common.delete') })[level]

onMounted(() => attempt(load))
</script>

<template>
  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <div v-if="saved" class="alert alert-success" role="status">{{ saved }}</div>
  <p class="muted small">{{ t('pluginAccess.intro') }}</p>
  <div v-if="checksAll" class="alert alert-warning small" role="note">{{ t('pluginAccess.checksWhatYouGive') }}</div>
  <p v-if="hearsAll" class="muted small">{{ t('pluginAccess.hearsWhatYouGive') }}</p>
  <div v-if="deletes" class="alert alert-danger small" role="note">
    <strong>{{ t('pluginDelete.thisPluginCanDelete') }}</strong>
    {{ t('pluginAccess.deleteWarning') }}
  </div>
  <div class="scroll">
    <table class="table table-sm">
      <thead>
        <tr>
          <th scope="col">{{ t('common.object') }}</th>
          <th v-for="level in levels" :key="level" scope="col" class="level">{{ word(level) }}</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="o in objects" :key="o.apiName">
          <th scope="row">{{ o.label }} <code class="small">{{ o.apiName }}</code></th>
          <td v-for="level in levels" :key="level" class="level">
            <input v-if="asked(o, level)" class="form-check-input" type="checkbox" checked disabled
              :title="t('pluginAccess.askedFor')" :aria-label="t('pluginAccess.askedForOn', { what: word(level), object: o.label })" />
            <input v-else class="form-check-input" type="checkbox" :checked="o[level]" :disabled="busy || !editable"
              :aria-label="word(level) + ': ' + o.label" @change="set(o, level, ($event.target as HTMLInputElement).checked)" />
          </td>
        </tr>
      </tbody>
    </table>
  </div>
  <div v-if="editable" class="btn-row">
    <button class="btn btn-primary" :disabled="busy" @click="save">{{ t('common.save') }}</button>
  </div>
</template>

<style scoped>
.scroll { max-height: 360px; overflow: auto; }
.level { text-align: center; width: 1%; white-space: nowrap; padding-left: 16px; padding-right: 16px; }
th[scope='row'] { font-weight: normal; }
</style>
