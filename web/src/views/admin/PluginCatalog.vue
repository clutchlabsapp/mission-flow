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
  // The catalog leaves out what is installed; the list above shows it.
  installed?: string
  update: boolean
  // Another plugin here that already uses its id.
  taken?: string
}
</script>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { docs } from '../../help'
import { t } from '../../i18n'
import { showMoment } from '../../zone'

// Plugins on offer in the catalog, from the copy the server keeps and
// renews each day. Picking one starts the usual check before installing.
interface Catalog { off: boolean; plugins: CatalogEntry[]; checkedAt: string | null; problem?: string }

const props = defineProps<{ busy: boolean; installed: unknown[] }>()
const emit = defineEmits<{ pick: [entry: CatalogEntry] }>()

const catalog = ref<Catalog | null>(null)
const error = ref('')
const loading = ref(false)
const category = ref('')
const search = ref('')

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
onMounted(() => load())

// What is installed already is listed above, updates and all, so the
// catalog offers only what isn't here yet.
const available = computed(() => (catalog.value?.plugins ?? []).filter((p) => !p.installed))
const categories = computed(() =>
  [...new Set(available.value.map((p) => p.category).filter(Boolean))].sort())
/** A plugin matches when every word typed is somewhere in what the list
 *  shows of it, whatever the case. */
const words = computed(() => search.value.toLowerCase().split(/\s+/).filter(Boolean))
const matches = (p: CatalogEntry) => {
  const text = [p.name, p.summary, p.author, p.category, p.version, p.repo].join(' ').toLowerCase()
  return words.value.every((w) => text.includes(w))
}
const shown = computed(() => available.value.filter((p) => (!category.value || p.category === category.value) && matches(p)))
const label = (repo: string) => repo.replace(/^https:\/\//, '')
</script>

<template>
  <div class="card"><div class="card-body">
    <div class="section-title">
      {{ t('pluginCatalog.browsePlugins') }}
      <HelpTip :text="t('pluginCatalog.aListOfPlugins', { plugins: docs.plugins })" :label="t('pluginCatalog.helpForBrowsingPlugins')" />
    </div>
    <div v-if="error" class="alert alert-danger">{{ error }}</div>
    <div v-if="!catalog && loading" class="muted">{{ t('common.loading') }}</div>
    <template v-else-if="!catalog" />
    <div v-else-if="catalog.off" class="muted">{{ t('pluginCatalog.theCatalogIsTurned') }}</div>
    <template v-else>
      <div v-if="catalog.problem" class="alert alert-warning">
        {{ t('pluginCatalog.theCatalogCouldntBe', { problem: catalog.problem, copy: catalog.checkedAt ? t('pluginCatalog.thisIsTheCopy') : '' }) }}
      </div>
      <div v-if="available.length" class="filters">
        <input v-model="search" type="search" class="form-control search" :placeholder="t('common.search')" :aria-label="t('pluginCatalog.searchPlugins')" maxlength="200" />
        <select v-if="categories.length > 1" v-model="category" class="form-select category" :aria-label="t('pluginCatalog.category')">
          <option value="">{{ t('pluginCatalog.allCategories') }}</option>
          <option v-for="c in categories" :key="c" :value="c">{{ c }}</option>
        </select>
      </div>
      <div v-for="p in shown" :key="p.id" class="entry">
        <div>
          <strong>{{ p.name }}</strong> <span class="muted small">{{ p.version }}</span>
          <div v-if="p.summary">{{ p.summary }}</div>
          <div class="muted small">
            <template v-if="p.author">{{ t('common.byAuthor', { author: p.author }) }} </template>
            <template v-if="p.category">{{ p.category }} · </template>
            <a :href="p.repo" target="_blank" rel="noopener">{{ label(p.repo) }}</a>
          </div>
        </div>
        <span v-if="p.taken" class="muted small">{{ t('pluginCatalog.clashesWithBothUse', { taken: p.taken, id: p.id }) }}</span>
        <span v-else-if="!p.supported" class="muted small">{{ t('pluginCatalog.needsMissionflow', { requires: p.requires ?? '' }) }}</span>
        <button v-else class="btn btn-outline-secondary" :disabled="busy" :aria-label="t('pluginCatalog.checkWhatAdds', { name: p.name })" @click="emit('pick', p)">
          {{ t('common.checkWhatItAdds') }}
        </button>
      </div>
      <div v-if="!shown.length && available.length" class="muted">{{ t('pluginCatalog.noPluginsMatch') }}</div>
      <div v-else-if="!shown.length && !catalog.problem" class="muted">{{ t('pluginCatalog.noPluginsAreListed') }}</div>
      <div class="muted small checked">
        <template v-if="catalog.checkedAt">{{ t('pluginCatalog.downloaded', { checkedAt: showMoment(catalog.checkedAt) }) }}</template>
        <button class="btn btn-link btn-sm" :disabled="loading" @click="load(true)">{{ t('pluginCatalog.downloadAgain') }}</button>
      </div>
    </template>
  </div></div>
</template>

<style scoped>
.filters { display: flex; flex-wrap: wrap; gap: 8px; margin-bottom: 8px; }
.search { flex: 1; min-width: 200px; max-width: 360px; }
.category { width: auto; }
.entry { display: flex; justify-content: space-between; align-items: center; gap: 16px; padding: 10px 0;
  border-bottom: 1px solid var(--bs-border-color); }
.entry .btn, .entry .badge { flex-shrink: 0; }
.entry > span.small { text-align: right; }
.checked { margin-top: 8px; }
</style>
