<script setup lang="ts">
// Builds a home page: a layout of columns, the views, dashboards, forms and
// new-record forms in each, and the profiles that see it.
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { fitRegions, homeItemTypes, homeLayouts, layoutColumns, layoutWidths } from '../../home'
import { useUnsavedGuard } from '../../unsaved'
import type { Dashboard, FormSummary, HomeItem, HomeItemType, HomePageDef, ObjectSummary, SavedView, ViewVisibility } from '../../types'
import { t } from '../../i18n'

const route = useRoute()
const router = useRouter()

const name = ref('')
const layout = ref('50-50')
const regions = ref<HomeItem[][]>([[], []])
const isDefault = ref(false)
const chosenProfiles = ref<string[]>([])
const others = ref<HomePageDef[]>([])
const error = ref('')
const busy = ref(false)

// What can go on a page.
const views = ref<SavedView[]>([])
const dashboards = ref<Dashboard[]>([])
const forms = ref<FormSummary[]>([])
const objects = ref<ObjectSummary[]>([])
const profiles = ref<{ id: string; name: string }[]>([])

const id = computed(() => (route.params.id as string | undefined) ?? '')
const { markSaved } = useUnsavedGuard(() => ({ name: name.value, layout: layout.value, regions: regions.value, isDefault: isDefault.value, profiles: chosenProfiles.value }))

async function load() {
  error.value = ''
  const [v, d, f, o, p, pages] = await Promise.all([
    api.get<SavedView[]>('/views'),
    api.get<Dashboard[]>('/dashboards'),
    api.get<FormSummary[]>('/admin/forms'),
    api.get<ObjectSummary[]>('/metadata/objects'),
    api.get<{ id: string; name: string }[]>('/admin/profiles'),
    api.get<HomePageDef[]>('/admin/home-pages'),
  ])
  views.value = v; dashboards.value = d; forms.value = f; objects.value = o; profiles.value = p
  others.value = pages.filter((x) => x.id !== id.value)
  const page = pages.find((x) => x.id === id.value)
  if (id.value && !page) { error.value = t('homePageBuilder.homePageNotFound'); return }
  name.value = page?.name ?? ''
  layout.value = page?.layout ?? '50-50'
  regions.value = fitRegions(page?.regions ?? [], layout.value)
  isDefault.value = page?.isDefault ?? !pages.some((x) => x.isDefault)
  chosenProfiles.value = (page?.profiles ?? []).map((x) => x.toUpperCase())
  markSaved()
}

watch(layout, (now) => { regions.value = fitRegions(regions.value, now) })

// ----- what each item names -----
function choices(type: HomeItemType): { id: string; label: string; note?: string }[] {
  const reach = (v: ViewVisibility) => (v === 'private' ? t('homePageBuilder.onlyItsMakerSees') : v === 'profiles' ? t('homePageBuilder.sharedWithSomeProfiles') : undefined)
  switch (type) {
    case 'view': return views.value.map((x) => ({ id: x.id, label: `${x.name} (${objects.value.find((o) => o.apiName === x.objectApiName)?.labelPlural ?? x.objectApiName})`, note: reach(x.visibility) }))
    case 'dashboard': return dashboards.value.map((x) => ({ id: x.id, label: x.name, note: reach(x.visibility) }))
    case 'form': return forms.value.map((x) => ({ id: x.id, label: x.name, note: x.isActive ? undefined : t('homePageBuilder.closedSoItIs') }))
    case 'newRecord': return objects.value.map((x) => ({ id: x.apiName, label: x.label }))
  }
}
const same = (a: string, b: string) => a.toUpperCase() === b.toUpperCase()
const itemFor = (item: HomeItem) => choices(item.type).find((c) => same(c.id, item.ref))
const typeLabel = (t: HomeItemType) => homeItemTypes.find((x) => x.id === t)?.label ?? t

// ----- adding, moving, removing -----
const adding = ref<{ column: number; type: HomeItemType; ref: string } | null>(null)
function startAdd(column: number) { adding.value = { column, type: 'view', ref: '' } }
function add() {
  const a = adding.value
  if (!a || !a.ref) return
  regions.value[a.column].push(a.type === 'view' ? { type: a.type, ref: a.ref, rows: 10 } : { type: a.type, ref: a.ref })
  adding.value = null
}
function move(column: number, index: number, dc: number, di: number) {
  const item = regions.value[column].splice(index, 1)[0]
  const to = column + dc
  regions.value[to].splice(dc ? regions.value[to].length : index + di, 0, item)
}
const remove = (column: number, index: number) => regions.value[column].splice(index, 1)

// ----- who sees it -----
const holder = (profile: string) => others.value.find((p) => p.profiles.some((x) => same(x, profile)))
function toggleProfile(profile: string, on: boolean) {
  const p = profile.toUpperCase()
  chosenProfiles.value = on ? [...chosenProfiles.value, p] : chosenProfiles.value.filter((x) => x !== p)
}
const otherDefault = computed(() => others.value.find((p) => p.isDefault))

async function save() {
  busy.value = true
  error.value = ''
  const body = { name: name.value, layout: layout.value, regions: regions.value, isDefault: isDefault.value, profiles: chosenProfiles.value }
  try {
    const saved = id.value
      ? await api.patch<HomePageDef>(`/admin/home-pages/${id.value}`, body)
      : await api.post<HomePageDef>('/admin/home-pages', body)
    markSaved()
    if (!id.value) router.replace(`/admin/home-pages/${saved.id}`)
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

async function destroy() {
  if (!confirm(t('homePageBuilder.deleteTheHomePage', { name: name.value }))) return
  try {
    await api.del(`/admin/home-pages/${id.value}`)
    markSaved()
    router.push('/admin/home-pages')
  } catch (e) {
    error.value = (e as Error).message
  }
}

onMounted(load)
watch(id, (now, before) => { if (before && now !== before) load() })
</script>

<template>
  <div class="page-header">
    <h1>{{ id ? t('homePageBuilder.editHomePage') : t('homePageBuilder.newHomePage') }}</h1>
    <div class="btn-row">
      <router-link v-if="id" class="btn btn-outline-secondary" :to="`/?page=${id}`">{{ t('homePageBuilder.preview') }}</router-link>
      <button v-if="id" class="btn btn-outline-danger" @click="destroy">{{ t('homePageBuilder.delete') }}</button>
      <button class="btn btn-primary" :disabled="busy" @click="save">{{ busy ? t('homePageBuilder.saving') : t('homePageBuilder.save') }}</button>
    </div>
  </div>
  <div v-if="error" class="alert alert-danger" role="alert">{{ error }}</div>

  <div class="card"><div class="card-body">
    <div class="grid cols-2">
      <div class="field">
        <label for="home-name">{{ t('homePageBuilder.name') }}</label>
        <input id="home-name" v-model="name" class="form-control" :placeholder="t('homePageBuilder.staffHome')" />
      </div>
    </div>

    <div class="field">
      <label>{{ t('homePageBuilder.layout') }}</label>
      <div class="layout-picks" role="radiogroup" :aria-label="t('homePageBuilder.layout')">
        <button
          v-for="l in homeLayouts" :key="l.id" type="button" role="radio" :aria-checked="layout === l.id"
          :class="['layout-pick', { on: layout === l.id }]" @click="layout = l.id"
        >
          <span class="layout-thumb"><span v-for="(w, i) in layoutWidths(l.id)" :key="i" :style="{ flexGrow: w }" /></span>
          <span>{{ l.label }}</span>
        </button>
      </div>
    </div>

    <div class="field">
      <label>
        {{ t('homePageBuilder.whoSeesIt') }}
        <HelpTip :text="t('homePageBuilder.eachProfileSeesOne')" :label="t('homePageBuilder.helpForWhoSees')" />
      </label>
      <div class="form-check">
        <input id="home-default" v-model="isDefault" class="form-check-input" type="checkbox" />
        <label class="form-check-label" for="home-default">
          {{ t('homePageBuilder.theDefaultForEveryone') }}
          <span v-if="isDefault && otherDefault" class="muted">{{ t('homePageBuilder.insteadOf', { name: otherDefault.name }) }}</span>
        </label>
      </div>
      <div v-for="p in profiles" :key="p.id" class="form-check">
        <input
          :id="`home-profile-${p.id}`" class="form-check-input" type="checkbox"
          :checked="chosenProfiles.includes(p.id.toUpperCase())" @change="toggleProfile(p.id, ($event.target as HTMLInputElement).checked)"
        />
        <label class="form-check-label" :for="`home-profile-${p.id}`">
          {{ p.name }}
          <span v-if="holder(p.id)" class="muted">
            ({{ chosenProfiles.includes(p.id.toUpperCase()) ? t('homePageBuilder.movesHereFrom') : 'sees' }} {{ holder(p.id)!.name }})
          </span>
        </label>
      </div>
    </div>
  </div></div>

  <div class="section-title">{{ t('homePageBuilder.columns') }}</div>
  <div class="home-grid builder" :style="{ gridTemplateColumns: layoutColumns(layout) }">
    <div v-for="(region, c) in regions" :key="c" class="home-column">
      <div v-for="(item, i) in region" :key="`${c}-${i}-${item.type}-${item.ref}`" class="home-item">
        <div class="home-item-top">
          <span class="muted">{{ typeLabel(item.type) }}</span>
          <span class="spacer" />
          <button class="btn btn-sm icon-button" type="button" :disabled="i === 0" :title="t('homePageBuilder.moveUp')" :aria-label="t('homePageBuilder.moveUp')" @click="move(c, i, 0, -1)">↑</button>
          <button class="btn btn-sm icon-button" type="button" :disabled="i === region.length - 1" :title="t('homePageBuilder.moveDown')" :aria-label="t('homePageBuilder.moveDown')" @click="move(c, i, 0, 1)">↓</button>
          <button class="btn btn-sm icon-button" type="button" :disabled="c === 0" :title="t('homePageBuilder.moveToTheColumn')" :aria-label="t('homePageBuilder.moveLeft')" @click="move(c, i, -1, 0)">←</button>
          <button class="btn btn-sm icon-button" type="button" :disabled="c === regions.length - 1" :title="t('homePageBuilder.moveToTheColumnOn')" :aria-label="t('homePageBuilder.moveRight')" @click="move(c, i, 1, 0)">→</button>
          <button class="btn btn-sm icon-button" type="button" :title="t('homePageBuilder.remove')" :aria-label="t('homePageBuilder.remove')" @click="remove(c, i)">✕</button>
        </div>
        <strong>{{ itemFor(item)?.label ?? t('homePageBuilder.missingItWasDeleted') }}</strong>
        <div v-if="itemFor(item)?.note" class="home-note">{{ itemFor(item)!.note }}</div>
        <input v-model="item.title" class="form-control form-control-sm" :placeholder="item.type === 'form' ? t('homePageBuilder.usesTheFormsOwn') : t('homePageBuilder.titleOptional')" :disabled="item.type === 'form'" :aria-label="t('homePageBuilder.titleFor', { label: itemFor(item)?.label ?? 'item' })" />
        <label v-if="item.type === 'view'" class="home-rows">
          {{ t('homePageBuilder.rowsShown') }}
          <input v-model.number="item.rows" type="number" min="1" max="50" class="form-control form-control-sm" />
        </label>
      </div>

      <div v-if="adding?.column === c" class="home-item adding">
        <select v-model="adding.type" class="form-select form-select-sm" :aria-label="t('homePageBuilder.whatToAdd')" @change="adding!.ref = ''">
          <option v-for="t in homeItemTypes" :key="t.id" :value="t.id">{{ t.label }}</option>
        </select>
        <select v-model="adding.ref" class="form-select form-select-sm" :aria-label="t('homePageBuilder.which', { toLowerCase: typeLabel(adding.type).toLowerCase() })">
          <option value="" disabled>{{ t('homePageBuilder.choose') }}</option>
          <option v-for="o in choices(adding.type)" :key="o.id" :value="o.id">{{ o.label }}{{ o.note ? ` (${o.note})` : '' }}</option>
        </select>
        <div class="btn-row">
          <button class="btn btn-sm btn-primary" type="button" :disabled="!adding.ref" @click="add">{{ t('homePageBuilder.add') }}</button>
          <button class="btn btn-sm btn-outline-secondary" type="button" @click="adding = null">{{ t('homePageBuilder.cancel') }}</button>
        </div>
      </div>
      <button v-else class="btn btn-sm btn-outline-secondary home-add" type="button" @click="startAdd(c)">{{ t('homePageBuilder.addToThisColumn') }}</button>
    </div>
  </div>
</template>

<style scoped>
.layout-picks { display: grid; grid-template-columns: repeat(auto-fill, minmax(118px, 1fr)); gap: 8px; }
.layout-pick { display: flex; flex-direction: column; gap: 6px; align-items: stretch; padding: 8px; border: 1px solid var(--border); border-radius: 6px; background: var(--surface); color: inherit; font-size: 13px; text-align: left; }
.layout-pick.on { border-color: var(--brand); box-shadow: inset 0 0 0 1px var(--brand); }
.layout-thumb { display: flex; gap: 3px; height: 30px; }
.layout-thumb span { flex-basis: 0; background: var(--muted); opacity: 0.35; border-radius: 2px; }
.layout-pick.on .layout-thumb span { background: var(--brand); opacity: 0.7; }
.builder { margin-bottom: 40px; }
.home-column { display: flex; flex-direction: column; gap: 10px; min-width: 0; padding: 10px; border: 1px dashed var(--border); border-radius: 8px; min-height: 120px; }
.home-item { display: flex; flex-direction: column; gap: 6px; padding: 10px; background: var(--surface); border: 1px solid var(--border); border-radius: 6px; }
.home-item-top { display: flex; flex-wrap: wrap; align-items: center; gap: 2px; font-size: 13px; }
.home-item-top > .muted { white-space: nowrap; }
.home-item-top .btn { border-color: transparent; }
.home-item-top .btn:disabled { opacity: 0.3; }
.home-item strong { overflow-wrap: anywhere; }
.home-note { font-size: 13px; color: var(--bs-warning-text-emphasis); }
.home-rows { display: flex; align-items: center; gap: 8px; font-size: 13px; }
.home-rows input { width: 72px; }
.home-add { align-self: flex-start; }
</style>
