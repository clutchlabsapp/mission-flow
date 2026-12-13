<script setup lang="ts">
// Arranges one profile's sidebar: its groups, their order, and which links
// are in it. Anything left out is hidden from the profile's people. Only
// what the profile can open is offered, so an object it can't read never is.
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { moved, navTypeLabels, sameItem, type NavGroup, type NavItem, type NavItemType, type NavLink } from '../../nav'
import { refreshNav } from '../../session'
import { useUnsavedGuard } from '../../unsaved'

const route = useRoute()
const id = computed(() => route.params.id as string)

const profileName = ref('')
const custom = ref(false)
const groups = ref<NavGroup[]>([])
const options = ref<NavLink[]>([])
const error = ref('')
const saved = ref('')
const busy = ref(false)
const { markSaved } = useUnsavedGuard(() => groups.value)

interface ProfileNav { custom: boolean; groups: NavGroup[]; options: NavLink[] }

function show(nav: ProfileNav) {
  custom.value = nav.custom
  options.value = nav.options
  groups.value = nav.groups.map((g) => ({ title: g.title, items: g.items.map((i) => ({ ...i })) }))
  markSaved()
}

async function load() {
  error.value = ''
  try {
    const [profile, nav] = await Promise.all([
      api.get<{ name: string }>(`/admin/profiles/${id.value}`),
      api.get<ProfileNav>(`/admin/profiles/${id.value}/nav`),
    ])
    profileName.value = profile.name
    show(nav)
  } catch (e) {
    error.value = (e as Error).message
  }
}

// ----- what each link names -----
const optionFor = (item: NavItem) => options.value.find((o) => sameItem(o, item))
const labelOf = (item: NavItem) => (item.type === 'link' ? item.title ?? item.ref : optionFor(item)?.title)
const placed = (o: { type: string; ref: string }) => groups.value.some((g) => g.items.some((i) => sameItem(i, o)))
// What the profile could have but doesn't: hidden from its people.
const hidden = computed(() => options.value.filter((o) => !placed(o)))
const addableTypes: NavItemType[] = ['object', 'view', 'dashboard', 'form', 'help', 'screen', 'page', 'link']
const typesOffered = computed(() => addableTypes.filter((t) => t === 'link' || options.value.some((o) => o.type === t)))

// ----- editing -----
function moveGroup(g: number, by: number) { groups.value = moved(groups.value, g, g + by) }
function removeGroup(g: number) { groups.value.splice(g, 1) }
function addGroup() { groups.value.push({ title: 'New group', items: [] }) }
function moveItem(g: number, i: number, by: number) { groups.value[g].items = moved(groups.value[g].items, i, i + by) }
function moveToGroup(g: number, i: number, to: number) {
  const [item] = groups.value[g].items.splice(i, 1)
  groups.value[to].items.push(item)
}
function removeItem(g: number, i: number) { groups.value[g].items.splice(i, 1) }

const adding = ref<{ group: number; type: NavItemType; ref: string; title: string; url: string } | null>(null)
function startAdd(group: number) { adding.value = { group, type: typesOffered.value[0] ?? 'link', ref: '', title: '', url: '' } }
const addChoices = computed(() => (adding.value ? hidden.value.filter((o) => o.type === adding.value!.type) : []))
const linkOK = computed(() => !!adding.value && /^https?:\/\/[^\s/]+/i.test(adding.value.url.trim()) && !!adding.value.title.trim())
function add() {
  const a = adding.value
  if (!a) return
  if (a.type === 'link') {
    if (!linkOK.value) return
    groups.value[a.group].items.push({ type: 'link', ref: a.url.trim(), title: a.title.trim() })
  } else if (a.ref) {
    groups.value[a.group].items.push({ type: a.type, ref: a.ref })
  }
  adding.value = null
}
function addHidden(o: NavLink) {
  if (!groups.value.length) groups.value.push({ title: '', items: [] })
  groups.value[groups.value.length - 1].items.push({ type: o.type, ref: o.ref })
}

function body() {
  return {
    groups: groups.value.map((g) => ({
      title: g.title.trim(),
      items: g.items.map((i) => ({ type: i.type, ref: i.ref, ...(i.title?.trim() ? { title: i.title.trim() } : {}) })),
    })),
  }
}

async function save() {
  busy.value = true
  error.value = ''
  saved.value = ''
  try {
    show(await api.put<ProfileNav>(`/admin/profiles/${id.value}/nav`, body()))
    saved.value = `Saved. ${profileName.value} sees this sidebar from their next page.`
    refreshNav()
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

async function reset() {
  if (!confirm(`Give ${profileName.value} the standard sidebar again? This arrangement is lost.`)) return
  busy.value = true
  error.value = ''
  try {
    show(await api.del<ProfileNav>(`/admin/profiles/${id.value}/nav`))
    saved.value = `${profileName.value} has the standard sidebar again.`
    refreshNav()
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page-header">
    <h1>Sidebar for {{ profileName || 'profile' }}</h1>
    <div class="btn-row">
      <router-link class="btn btn-outline-secondary" to="/admin/profiles">Profiles</router-link>
      <button v-if="custom" class="btn btn-outline-secondary" :disabled="busy" @click="reset">Use the standard sidebar</button>
      <button class="btn btn-primary" :disabled="busy" @click="save">{{ busy ? 'Saving…' : 'Save' }}</button>
    </div>
  </div>
  <div v-if="error" class="alert alert-danger" role="alert">{{ error }}</div>
  <div v-if="saved" class="alert alert-success" role="status">{{ saved }}</div>
  <p v-if="!custom" class="muted">
    {{ profileName }} uses the standard sidebar, shown below. Change it and save to give {{ profileName }} its own.
  </p>

  <div class="nav-builder">
    <div class="nav-groups">
      <div v-for="(group, g) in groups" :key="g" class="card nav-group"><div class="card-body">
        <div class="nav-group-head">
          <input v-model="group.title" class="form-control" placeholder="No heading" :aria-label="`Heading for group ${g + 1}`" />
          <button class="btn btn-sm icon-button" type="button" :disabled="g === 0" title="Move group up" aria-label="Move group up" @click="moveGroup(g, -1)">↑</button>
          <button class="btn btn-sm icon-button" type="button" :disabled="g === groups.length - 1" title="Move group down" aria-label="Move group down" @click="moveGroup(g, 1)">↓</button>
          <button class="btn btn-sm icon-button" type="button" title="Remove group" aria-label="Remove group" @click="removeGroup(g)">✕</button>
        </div>

        <div v-for="(item, i) in group.items" :key="`${item.type}:${item.ref}`" class="nav-row">
          <div class="nav-row-name">
            <strong>{{ labelOf(item) ?? 'Can’t be opened by this profile' }}</strong>
            <span class="muted">{{ navTypeLabels[item.type] }}</span>
          </div>
          <input
            v-if="item.type !== 'link'" v-model="item.title" class="form-control form-control-sm nav-row-title"
            placeholder="Title (optional)" :aria-label="`Title for ${labelOf(item) ?? 'link'}`"
          />
          <input v-else v-model="item.ref" class="form-control form-control-sm nav-row-title" aria-label="Web address" />
          <div class="nav-row-tools">
            <button class="btn btn-sm icon-button" type="button" :disabled="i === 0" title="Move up" aria-label="Move up" @click="moveItem(g, i, -1)">↑</button>
            <button class="btn btn-sm icon-button" type="button" :disabled="i === group.items.length - 1" title="Move down" aria-label="Move down" @click="moveItem(g, i, 1)">↓</button>
            <select
              v-if="groups.length > 1" class="form-select form-select-sm" aria-label="Move to another group" :value="''"
              @change="moveToGroup(g, i, Number(($event.target as HTMLSelectElement).value))"
            >
              <option value="" disabled>Move to…</option>
              <option v-for="(other, o) in groups" v-show="o !== g" :key="o" :value="o">{{ other.title || `Group ${o + 1}` }}</option>
            </select>
            <button class="btn btn-sm icon-button" type="button" title="Hide it" aria-label="Remove" @click="removeItem(g, i)">✕</button>
          </div>
        </div>
        <p v-if="!group.items.length" class="muted small">Empty groups don’t show.</p>

        <div v-if="adding?.group === g" class="nav-adding">
          <select v-model="adding.type" class="form-select form-select-sm" aria-label="What to add" @change="adding!.ref = ''">
            <option v-for="t in typesOffered" :key="t" :value="t">{{ navTypeLabels[t] }}</option>
          </select>
          <template v-if="adding.type === 'link'">
            <input v-model="adding.title" class="form-control form-control-sm" placeholder="Title, such as Staff handbook" aria-label="Link title" />
            <input v-model="adding.url" class="form-control form-control-sm" placeholder="https://" aria-label="Web address" />
          </template>
          <select v-else v-model="adding.ref" class="form-select form-select-sm" :aria-label="`Which ${navTypeLabels[adding.type].toLowerCase()}`">
            <option value="" disabled>{{ addChoices.length ? 'Choose…' : 'All of them are in the sidebar' }}</option>
            <option v-for="o in addChoices" :key="o.ref" :value="o.ref">{{ o.title }}</option>
          </select>
          <div class="btn-row">
            <button class="btn btn-sm btn-primary" type="button" :disabled="adding.type === 'link' ? !linkOK : !adding.ref" @click="add">Add</button>
            <button class="btn btn-sm btn-outline-secondary" type="button" @click="adding = null">Cancel</button>
          </div>
        </div>
        <button v-else class="btn btn-sm btn-outline-secondary" type="button" @click="startAdd(g)">Add a link</button>
      </div></div>
      <button class="btn btn-outline-secondary" type="button" @click="addGroup">Add a group</button>
    </div>

    <div class="nav-side">
      <div class="card"><div class="card-body">
        <div class="section-title">
          Not in the sidebar
          <HelpTip
            text="Everything this profile can open that isn't in its sidebar. Its people can still reach these from other pages and lists. Objects the profile can't read are never offered."
            label="Help for what is not in the sidebar"
          />
        </div>
        <p v-if="!hidden.length" class="muted small">Everything this profile can open is in its sidebar.</p>
        <ul class="nav-hidden-list">
          <li v-for="o in hidden" :key="`${o.type}:${o.ref}`">
            <span>{{ o.title }} <span class="muted">· {{ navTypeLabels[o.type] }}</span></span>
            <button class="btn btn-sm btn-outline-secondary" type="button" :aria-label="`Add ${o.title}`" @click="addHidden(o)">Add</button>
          </li>
        </ul>
      </div></div>
    </div>
  </div>
</template>

<style scoped>
.nav-builder { display: grid; grid-template-columns: minmax(0, 2fr) minmax(0, 1fr); gap: 24px; align-items: start; }
.nav-groups { display: flex; flex-direction: column; gap: 16px; align-items: flex-start; }
.nav-group { width: 100%; margin-bottom: 0; }
.nav-group .card-body { display: flex; flex-direction: column; gap: 8px; align-items: flex-start; }
.nav-group-head { display: flex; gap: 4px; align-items: center; width: 100%; }
.nav-group-head input { font-weight: 600; max-width: 320px; margin-right: auto; }
.nav-row { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; width: 100%; padding: 6px 0; border-top: 1px solid var(--border); }
.nav-row-name { display: flex; flex-direction: column; min-width: 160px; flex: 1; }
.nav-row-name .muted { font-size: 12px; }
.nav-row-title { max-width: 220px; }
.nav-row-tools { display: flex; gap: 2px; align-items: center; }
.nav-row-tools select { width: auto; margin: 0 4px; }
.nav-row-tools .btn, .nav-group-head .btn { border-color: transparent; }
.nav-row-tools .btn:disabled, .nav-group-head .btn:disabled { opacity: 0.3; }
.nav-adding { display: flex; flex-direction: column; gap: 6px; width: 100%; max-width: 360px; }
.nav-hidden-list { list-style: none; padding: 0; margin: 0; }
.nav-hidden-list li { display: flex; justify-content: space-between; align-items: center; gap: 8px; padding: 6px 0; border-top: 1px solid var(--border); }
.small { font-size: 13px; margin: 0; }
@media (max-width: 900px) { .nav-builder { grid-template-columns: minmax(0, 1fr); } }
</style>
