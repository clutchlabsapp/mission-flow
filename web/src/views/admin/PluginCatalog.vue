<script lang="ts">
export interface CatalogEntry {
  id: string
  name: string
  summary: string
  author: string
  category: string
  repo: string
  version: string
  commit: string
  requires?: string
  supported: boolean
  // The release installed here, if any, and whether the catalog's is newer.
  installed?: string
  update: boolean
  // Another plugin here that already uses its id.
  taken?: string
}
</script>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { docs } from '../../help'

// Plugins on offer in the catalog. Nothing is downloaded until someone
// opens it. Picking one starts the usual check before installing.
interface Catalog { off: boolean; plugins: CatalogEntry[]; checkedAt: string | null; problem?: string }

const props = defineProps<{ busy: boolean; installed: unknown[] }>()
const emit = defineEmits<{ pick: [entry: CatalogEntry] }>()

const catalog = ref<Catalog | null>(null)
const error = ref('')
const loading = ref(false)
const category = ref('')

async function load(refresh = false) {
  error.value = ''
  loading.value = true
  try {
    catalog.value = await api.get<Catalog>(`/admin/plugin-catalog${refresh ? '?refresh=true' : ''}`)
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    loading.value = false
  }
}
// Installing or removing a plugin changes what the list says about it.
watch(() => props.installed, () => { if (catalog.value) load() })

const categories = computed(() =>
  [...new Set((catalog.value?.plugins ?? []).map((p) => p.category).filter(Boolean))].sort())
const shown = computed(() => (catalog.value?.plugins ?? []).filter((p) => !category.value || p.category === category.value))
const label = (repo: string) => repo.replace(/^https:\/\//, '')
</script>

<template>
  <div class="card"><div class="card-body">
    <div class="section-title">
      Browse plugins
      <HelpTip :text="`A list of plugins MissionFlow's makers have looked at, downloaded when you open it. [About the catalog](${docs.plugins}#browsing-plugins)`" label="Help for browsing plugins" />
    </div>
    <div v-if="error" class="alert alert-danger">{{ error }}</div>
    <button v-if="!catalog" class="btn btn-outline-secondary" :disabled="loading" @click="load()">
      {{ loading ? 'Loading…' : 'Show plugins' }}
    </button>
    <div v-else-if="catalog.off" class="muted">The catalog is turned off on this server. You can still install a plugin from its address.</div>
    <template v-else>
      <div v-if="catalog.problem" class="alert alert-warning">
        The catalog couldn't be downloaded: {{ catalog.problem }}.
        {{ catalog.checkedAt ? 'This is the copy from before.' : '' }}
      </div>
      <select v-if="categories.length > 1" v-model="category" class="form-select category" aria-label="Category">
        <option value="">All categories</option>
        <option v-for="c in categories" :key="c" :value="c">{{ c }}</option>
      </select>
      <div v-for="p in shown" :key="p.id" class="entry">
        <div>
          <strong>{{ p.name }}</strong> <span class="muted small">{{ p.version }}</span>
          <div v-if="p.summary">{{ p.summary }}</div>
          <div class="muted small">
            <template v-if="p.author">By {{ p.author }} · </template>
            <template v-if="p.category">{{ p.category }} · </template>
            <a :href="p.repo" target="_blank" rel="noopener">{{ label(p.repo) }}</a>
          </div>
        </div>
        <span v-if="p.installed && !p.update" class="badge rounded-pill bg-success-subtle text-success-emphasis">Installed</span>
        <span v-else-if="p.installed" class="muted small">{{ p.installed }} is installed.<br>To update, remove it, then install this one</span>
        <span v-else-if="p.taken" class="muted small">Clashes with {{ p.taken }}: both use the id “{{ p.id }}”</span>
        <span v-else-if="!p.supported" class="muted small">Needs MissionFlow {{ p.requires }}</span>
        <button v-else class="btn btn-outline-secondary" :disabled="busy" :aria-label="`Check what ${p.name} adds`" @click="emit('pick', p)">
          Check what it adds
        </button>
      </div>
      <div v-if="!shown.length && !catalog.problem" class="muted">No plugins are listed yet.</div>
      <div class="muted small checked">
        <template v-if="catalog.checkedAt">Downloaded {{ new Date(catalog.checkedAt).toLocaleString() }}.</template>
        <button class="btn btn-link btn-sm" :disabled="loading" @click="load(true)">Download again</button>
      </div>
    </template>
  </div></div>
</template>

<style scoped>
.category { width: auto; margin-bottom: 8px; }
.entry { display: flex; justify-content: space-between; align-items: center; gap: 16px; padding: 10px 0;
  border-bottom: 1px solid var(--bs-border-color); }
.entry .btn, .entry .badge { flex-shrink: 0; }
.entry > span.small { text-align: right; }
.checked { margin-top: 8px; }
</style>
